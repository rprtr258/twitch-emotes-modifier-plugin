if (location.origin === 'https://localhost:8001') {
    document.querySelector('#dev').hidden = false;
    const connection = document.querySelector('#connection');
    async function checkConnection() {
        try {
            const response = await fetch('/status');
            const {manifest, script} = await response.json();
            const time = ms => new Date(ms).toLocaleTimeString();
            connection.textContent = !manifest
                ? 'No cross-origin manifest request since the server started. Reload Twitch and check its localhost permission.'
                : 'Last cross-origin manifest request at ' + time(manifest) + '. ' +
                  (script ? 'Last add-on script request at ' + time(script) + '.'
                          : 'Waiting for the script request. Search FFZ Add-Ons for twemod and click Enable.');
        } catch {
            connection.textContent = 'Cannot reach the local server. Start it with make dev.';
        }
    }
    checkConnection();
    setInterval(() => { if (!document.hidden) checkConnection(); }, 3000);
    document.addEventListener('visibilitychange', () => { if (!document.hidden) checkConnection(); });
}

const form = document.querySelector('form');
const output = document.querySelector('output');
let pending;
let modulePromise;
const rooms = new Map();

// The page outlives individual Go workers. Keep recently used encoded images
// in memory, and share sources and operation results across reloads.
const hotImages = new Map();
const recentTrees = new Map();
let hotBytes = 0;
const channelSets = new Map();
const channelTTL = 10 * 60 * 1000;
const disk = (async () => {
    try {
        return await caches.open('twemod-preview-v1');
    } catch {
        return null;
    }
})();

function keepImage(id, blob) {
    hotBytes -= hotImages.get(id)?.size ?? 0;
    hotImages.delete(id);
    hotImages.set(id, blob);
    hotBytes += blob.size;
    while (hotBytes > 48 * 1024 * 1024 || hotImages.size > 128) {
        const oldest = hotImages.keys().next().value;
        hotBytes -= hotImages.get(oldest).size;
        hotImages.delete(oldest);
    }
}

async function saveObjects(entries) {
    const cache = await disk;
    if (!cache || !entries.length) return;
    try {
        await Promise.all(entries.map(([key, blob]) => cache.put(key, new Response(blob))));
        const keys = await cache.keys();
        await Promise.all(keys.slice(0, -160).map(key => cache.delete(key)));
    } catch {
        // Storage limits must not prevent a successful preview.
    }
}

async function cachedImage(id) {
    let blob = hotImages.get(id);
    if (!blob) {
        try {
            const response = await (await disk)?.match('./images/' + id);
            if (!response) return null;
            blob = await response.blob();
        } catch {
            return null;
        }
    }
    keepImage(id, blob);
    return blob;
}

async function resolveRoom(login, signal) {
    if (rooms.has(login)) return rooms.get(login);

    const response = await fetch('https://decapi.me/twitch/id/' + login, {signal});
    if (response.status === 400 || response.status === 404)
        throw new Error(`Twitch username “${login}” was not found.`);
    if (!response.ok) throw new Error(`Twitch username lookup failed (HTTP ${response.status}).`);
    const id = (await response.text()).trim();
    if (!/^[1-9][0-9]{0,19}$/.test(id)) throw new Error(`Could not resolve Twitch username “${login}”.`);
    rooms.set(login, id);
    return id;
}

const {username, query: input} = form.elements;
const hint = document.querySelector('#hint');
const list = document.querySelector('#suggestions');
const operations = {
    revx: 'Flip horizontally', revy: 'Flip vertically', revt: 'Reverse playback',
    dup: 'Duplicate', stackx: 'Side by side', stacky: 'Stack vertically', stackt: 'Play in sequence',
    over: 'Overlay', swap: 'Swap order', gray: 'Grayscale', shake: 'Shake',
    slide_in: 'Slide in', rave: 'Cycle colors', scalex: 'Scale width', scaley: 'Scale height',
    scalet: 'Scale duration', iscalex: 'Double width', iscaley: 'Double height',
    iscalet: 'Double duration', dscalex: 'Half width', dscaley: 'Half height', dscalet: 'Half duration'
};
const modifiers = Object.keys(operations);
let channel;
let debounce;
let emotes = new Map();
let active = -1;

async function loadEmotes(login, signal) {
    if (!/^[a-z0-9_]{1,25}$/.test(login)) throw new Error('Enter a Twitch username.');
    const key = './channels/' + login;
    let saved = channelSets.get(login);
    if (!saved) {
        try {
            const response = await (await disk)?.match(key);
            saved = await response?.json();
        } catch {
            // Fall back to the live channel lookup.
        }
    }
    signal.throwIfAborted();
    if (saved?.expires > Date.now()) {
        channelSets.set(login, saved);
        return new Map(saved.entries);
    }
    const room = await resolveRoom(login, signal);
    const response = await fetch('https://7tv.io/v3/users/twitch/' + room, {signal});
    if (!response.ok) throw new Error(`7TV channel lookup failed (HTTP ${response.status}).`);
    const {emote_set: set} = await response.json();
    const ids = new Map();
    for (const {name, id} of set?.emotes ?? []) {
        if (typeof name === 'string' && typeof id === 'string' && /^[a-zA-Z0-9]{1,32}$/.test(id))
            ids.set(name, id);
    }
    signal.throwIfAborted();
    const entry = {entries: [...ids], expires: Date.now() + channelTTL};
    channelSets.set(login, entry);
    if (channelSets.size > 12) channelSets.delete(channelSets.keys().next().value);
    void saveObjects([[key, JSON.stringify(entry)]]);
    return ids;
}

// Editing and previewing share the same in-flight lookup and channel aliases.
function preload() {
    clearTimeout(debounce);
    const login = username.value.trim().replace(/^@/, '').toLowerCase();
    if (channel?.login === login && Date.now() < channel.expires) return channel.promise;

    channel?.controller.abort();
    emotes.clear();
    const controller = new AbortController();
    const {signal} = controller;
    hint.className = '';
    hint.textContent = 'Loading emotes…';
    const promise = loadEmotes(login, signal).then(ids => {
        signal.throwIfAborted();
        channel.expires = channelSets.get(login).expires;
        emotes = ids;
        hint.textContent = `${ids.size} emotes loaded`;
        if (document.activeElement === input) suggest();
        return ids;
    }).catch(error => {
        if (!signal.aborted) {
            channel = null;
            hint.className = 'error';
            hint.textContent = error.message;
        }
        throw error;
    });
    channel = {login, controller, promise, expires: Infinity};
    return promise;
}

username.oninput = () => {
    clearTimeout(debounce);
    pending?.abort();
    channel?.controller.abort();
    channel = null;
    emotes.clear();
    closeList();
    resetPreview('Enter an emote or combination and select Preview.');
    hint.textContent = '';
    if (username.value.trim()) {
        // Lookup errors are already displayed in the hint.
        debounce = setTimeout(() => preload().catch(() => {}), 300);
    }
};

function closeList() {
    active = -1;
    list.hidden = true;
    input.setAttribute('aria-expanded', 'false');
    input.removeAttribute('aria-activedescendant');
}

function suggest() {
    closeList();
    const {value, selectionStart: caret, selectionEnd} = input;
    if (caret !== selectionEnd) return;
    const start = value.slice(0, caret).search(/\S*$/);
    const end = caret + value.slice(caret).match(/^\S*/)[0].length;
    const prefix = value.slice(start, caret).toLowerCase();
    const names = [...emotes.keys()];
    if (value.slice(0, start).trim()) names.unshift(...(prefix ? modifiers : modifiers.slice(0, 4)));
    const matches = names.filter(name => name.toLowerCase().startsWith(prefix) &&
        value.length - (end - start) + name.length <= 256).slice(0, 12);
    if (!matches.length || (matches.length === 1 && matches[0] === value.slice(start, end))) return;

    list.replaceChildren();
    for (const [i, name] of matches.entries()) {
        const option = document.createElement('div');
        option.id = 'suggestion-' + i;
        option.setAttribute('role', 'option');
        option.setAttribute('aria-selected', 'false');
        option.textContent = name;
        if (emotes.has(name)) {
            const img = new Image(28, 28);
            img.alt = '';
            const id = emotes.get(name);
            img.src = imageURLs.get(id) ?? 'https://cdn.7tv.app/emote/' + id + '/1x';
            option.prepend(img);
        } else {
            const label = document.createElement('span');
            label.textContent = 'modifier';
            option.append(label);
        }
        option.onmousedown = event => event.preventDefault();
        option.onclick = () => {
            const replacement = name + (end === value.length && start + name.length < 256 ? ' ' : '');
            input.setRangeText(replacement, start, end, 'end');
            closeList();
        };
        list.append(option);
    }
    list.hidden = false;
    list.scrollTop = 0;
    input.setAttribute('aria-expanded', 'true');
}

input.oninput = input.onclick = input.onfocus = suggest;
input.onblur = closeList;
input.onkeyup = event => {
    if (['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) suggest();
};
input.onkeydown = event => {
    if (event.isComposing) return;
    const {key} = event;
    if (key === 'ArrowDown' || key === 'ArrowUp') {
        if (list.hidden) suggest();
        if (list.hidden) return;
        event.preventDefault();
        const options = list.children;
        options[active]?.setAttribute('aria-selected', 'false');
        active = key === 'ArrowDown' ? (active + 1) % options.length : (active <= 0 ? options.length : active) - 1;
        options[active].setAttribute('aria-selected', 'true');
        input.setAttribute('aria-activedescendant', options[active].id);
        options[active].scrollIntoView({block: 'nearest'});
    } else if (key === 'Escape') {
        closeList();
    } else if (active >= 0 && (key === 'Enter' || key === 'Tab')) {
        event.preventDefault();
        list.children[active].click();
    }
};

async function loadRenderer() {
    try {
        const response = await fetch('./twemod.wasm');
        if (!response.ok) throw new Error(`HTTP ${response.status}`);
        return await WebAssembly.compileStreaming(response);
    } catch (error) {
        modulePromise = null;
        throw new Error(`Could not load the WebAssembly renderer. ${error.message}`);
    }
}

function render(module, ids, query, signal) {
    // Exact repeats can skip the worker. Include resolved IDs because the
    // same expression can refer to different images in different rooms.
    const key = JSON.stringify([query, ids]);
    const previous = recentTrees.get(key);
    if (previous?.keys.every(id => hotImages.has(id))) {
        return {tree: previous.tree, images: new Map(previous.keys.map(id => [id, hotImages.get(id)]))};
    }
    return new Promise((resolve, reject) => {
        const worker = new Worker('./worker.js');
        signal.onabort = () => {
            worker.terminate();
            reject(signal.reason);
        };
        worker.onerror = event => {
            worker.terminate();
            reject(new Error(event.message || 'The renderer could not start.'));
        };
        const images = new Map();
        worker.onmessage = async ({data}) => {
            if (data.lookup) {
                const blob = await cachedImage(data.lookup);
                const buffer = blob && await blob.arrayBuffer().catch(() => null);
                if (signal.aborted) return;
                if (buffer) images.set(data.lookup, blob);
                worker.postMessage(buffer ? new Uint8Array(buffer) : null, buffer ? [buffer] : []);
                return;
            }
            worker.terminate();
            const additions = [];
            for (const [id, bytes] of Object.entries(data.images ?? {})) {
                const blob = new Blob([bytes], {type: 'image/webp'});
                images.set(id, blob);
                keepImage(id, blob);
                additions.push(['./images/' + id, blob]);
            }
            void saveObjects(additions);
            if (data.error) {
                reject(new Error(data.error));
                return;
            }
            recentTrees.set(key, {tree: data.tree, keys: [...images.keys()]});
            if (recentTrees.size > historyLimit) recentTrees.delete(recentTrees.keys().next().value);
            resolve({tree: data.tree, images});
        };
        worker.postMessage({module, ids, query});
    });
}

const tree = document.querySelector('#tree');
const direction = document.querySelector('#direction');
const dimensions = document.querySelector('#dimensions');
const stepName = document.querySelector('#step');
const finalButton = document.querySelector('#final');
const historyList = document.querySelector('#history');
const clearHistory = document.querySelector('#clear');
const historyKey = 'twemod.history.v1';
const historyLimit = 30;
const imageURLs = new Map();
let recent = [];
let current;

function resetPreview(message, state = '') {
    for (const url of imageURLs.values()) URL.revokeObjectURL(url);
    imageURLs.clear();
    output.className = state;
    output.textContent = message;
    dimensions.textContent = '';
    stepName.textContent = '';
    finalButton.hidden = true;
    finalButton.onclick = null;
    direction.hidden = true;
    tree.textContent = state === 'loading' ? 'Building tree…' : 'Preview an emote to see its inputs here.';
    current = null;
    historyList.querySelector('[aria-current]')?.removeAttribute('aria-current');
}

// Inspecting a step only switches the displayed image. It doesn't submit
// the form, change the expression, or create a history entry.
function inspectStep(step, node, root) {
    tree.querySelector('[aria-pressed="true"]')?.setAttribute('aria-pressed', 'false');
    node.setAttribute('aria-pressed', 'true');
    stepName.textContent = root ? '' : step.name;
    finalButton.hidden = root;
    dimensions.textContent = '';
    if (step.image) {
        const img = new Image();
        img.alt = step.name;
        img.onload = () => {
            if (img.parentNode === output)
                dimensions.textContent = `${img.naturalWidth} × ${img.naturalHeight} px`;
        };
        img.src = imageURLs.get(step.image);
        output.replaceChildren(img);
    } else {
        const factor = document.createElement('b');
        factor.textContent = step.name + '×';
        output.replaceChildren(factor);
    }
    output.scrollIntoView({block: 'nearest'});
}

function branch(step, root = false) {
    const group = document.createElement('div');
    group.className = 'branch';
    if (step.inputs.length) {
        const children = document.createElement('div');
        children.className = 'children';
        for (const child of step.inputs) children.append(branch(child));
        group.append(children);
    }
    const node = document.createElement('button');
    node.type = 'button';
    node.className = 'node';
    node.setAttribute('aria-pressed', String(root));
    node.onclick = () => inspectStep(step, node, root);
    if (root) finalButton.onclick = () => {
        node.click();
        node.focus({preventScroll: true});
    };
    if (step.image) {
        const img = new Image();
        img.src = imageURLs.get(step.image);
        img.alt = '';
        node.append(img);
    }
    const caption = document.createElement('span');
    const name = document.createElement('strong');
    name.textContent = step.name;
    const label = document.createElement('small');
    if (step.copyOf) label.textContent = 'Copy of ' + step.copyOf;
    else if (step.inputs.length) label.textContent = operations[step.name];
    else label.textContent = step.image ? '7TV emote' : 'Scale factor';
    caption.append(name, label);
    node.append(caption);
    group.append(node);
    return group;
}

function openPreview(login, query) {
    username.value = login;
    input.value = query;
    form.requestSubmit();
}

function showHistory() {
    clearHistory.hidden = !recent.length;
    historyList.replaceChildren();
    if (!recent.length) {
        const note = document.createElement('p');
        note.textContent = 'Your previews will appear here, newest first.';
        historyList.append(note);
    }
    for (const entry of recent) {
        const button = document.createElement('button');
        button.type = 'button';
        button.title = entry.query;
        if (entry === current) button.setAttribute('aria-current', 'true');
        const img = new Image();
        img.alt = '';
        img.src = entry.thumbnail;
        const caption = document.createElement('span');
        const query = document.createElement('strong');
        query.textContent = entry.query;
        caption.append(query, '@' + entry.login);
        button.append(img, caption);
        button.onclick = () => {
            openPreview(entry.login, entry.query);
            form.scrollIntoView({block: 'nearest'});
        };
        historyList.append(button);
    }
}

function saveHistory() {
    showHistory();
    try {
        localStorage.setItem(historyKey, JSON.stringify(recent));
    } catch {
        document.querySelector('#local').textContent = 'History is available in this tab only';
    }
}

function remember(login, query, img) {
    // A small still keeps local storage bounded even for long animations.
    const canvas = document.createElement('canvas');
    const scale = Math.min(96 / img.naturalWidth, 96 / img.naturalHeight, 1);
    canvas.width = Math.max(1, Math.round(img.naturalWidth * scale));
    canvas.height = Math.max(1, Math.round(img.naturalHeight * scale));
    canvas.getContext('2d').drawImage(img, 0, 0, canvas.width, canvas.height);
    current = {login, query, thumbnail: canvas.toDataURL('image/webp', 0.85)};
    recent = recent.filter(item => item.login !== login || item.query !== query);
    recent.unshift(current);
    recent = recent.slice(0, historyLimit);
    saveHistory();
}

clearHistory.onclick = () => {
    if (!confirm('Clear preview history in this browser?')) return;
    recent = [];
    saveHistory();
};

form.onsubmit = async event => {
    event.preventDefault();
    pending?.abort();
    pending = new AbortController();
    const {signal} = pending;
    const initial = restoring;
    closeList();
    const query = input.value.trim().replace(/\s+/g, ' ');
    const login = username.value.trim().replace(/^@/, '').toLowerCase();
    resetPreview('Loading preview…', 'loading');
    try {
        const [aliases, module] = await Promise.all([
            preload(),
            modulePromise ??= loadRenderer()
        ]);
        signal.throwIfAborted();
        output.textContent = 'Rendering…';
        // Keep the worker's Go argument block small even in large channels.
        const ids = Object.fromEntries(query.split(' ')
            .filter(name => aliases.has(name))
            .map(name => [name, aliases.get(name)]));
        const result = await render(module, ids, query, signal);
        signal.throwIfAborted();
        for (const [id, blob] of result.images) imageURLs.set(id, URL.createObjectURL(blob));
        const img = new Image();
        img.alt = query;
        img.src = imageURLs.get(result.tree.image);
        await img.decode();
        signal.throwIfAborted();
        output.className = '';
        output.replaceChildren(img);
        dimensions.textContent = `${img.naturalWidth} × ${img.naturalHeight} px`;
        tree.replaceChildren(branch(result.tree, true));
        direction.hidden = !result.tree.inputs.length;
        if (initial) {
            current = recent[0];
            showHistory();
        } else {
            remember(login, query, img);
        }
    } catch (error) {
        if (signal.aborted) return;
        const message = error instanceof TypeError ? 'Cannot reach the channel lookup service.' : error.message;
        resetPreview(message, 'error');
    }
};

for (const button of document.querySelectorAll('[data-query]')) {
    button.onclick = () => openPreview(button.dataset.channel, button.dataset.query);
}

let restoring = false;
try {
    const saved = localStorage.getItem(historyKey);
    if (saved) {
        recent = JSON.parse(saved).filter(item =>
            typeof item?.query === 'string' && typeof item.login === 'string' &&
            typeof item.thumbnail === 'string' && /^data:image\/(webp|png);base64,/.test(item.thumbnail)
        ).slice(0, historyLimit);
        restoring = true;
    }
} catch {
    // Private browsing or a malformed entry must not block rendering.
}
showHistory();
if (recent.length) openPreview(recent[0].login, recent[0].query);
else form.requestSubmit();
restoring = false;
