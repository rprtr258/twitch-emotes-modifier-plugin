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

async function resolveRoom(login, signal) {
    if (!/^[a-z0-9_]{1,25}$/.test(login)) throw new Error('Enter a Twitch username.');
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

function render(module, room, query, signal) {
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
        worker.onmessage = ({data}) => {
            if (data.status) {
                output.textContent = data.status;
                return;
            }
            worker.terminate();
            if (data.error) reject(new Error(data.error));
            else resolve(new Blob([data.webp], {type: 'image/webp'}));
        };
        worker.postMessage({module, room, query});
    });
}

form.onsubmit = async event => {
    event.preventDefault();
    pending?.abort();
    pending = new AbortController();
    const {signal} = pending;
    const query = form.elements.query.value.trim();
    const login = form.elements.username.value.trim().replace(/^@/, '').toLowerCase();
    output.className = 'loading';
    output.textContent = 'Loading renderer and looking up the channel…';
    let url;
    try {
        const [room, module] = await Promise.all([
            resolveRoom(login, signal),
            modulePromise ??= loadRenderer()
        ]);
        signal.throwIfAborted();
        output.textContent = 'Loading 7TV emotes…';
        const blob = await render(module, room, query, signal);
        signal.throwIfAborted();
        url = URL.createObjectURL(blob);
        const img = new Image();
        img.alt = query;
        img.src = url;
        await img.decode();
        signal.throwIfAborted();
        output.className = '';
        output.replaceChildren(img);
    } catch (error) {
        if (signal.aborted) return;
        output.className = 'error';
        if (url) output.textContent = 'The browser could not decode the rendered WebP.';
        else if (error instanceof TypeError) output.textContent = 'Cannot reach the Twitch username lookup service.';
        else output.textContent = error.message;
    } finally {
        if (url) URL.revokeObjectURL(url);
    }
};

for (const button of document.querySelectorAll('[data-query]')) {
    button.onclick = () => {
        form.elements.username.value = 'rprtr258';
        form.elements.query.value = button.dataset.query;
        form.requestSubmit();
    };
}
form.requestSubmit();
