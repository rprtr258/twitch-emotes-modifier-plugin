const assert = require('node:assert/strict');
const {readFileSync} = require('node:fs');
const {test} = require('node:test');
const vm = require('node:vm');

function editor(fetch, localStorage) {
    const username = {};
    const query = {
        setAttribute() {}, removeAttribute() {},
        setRangeText(text, start, end) {
            this.value = this.value.slice(0, start) + text + this.value.slice(end);
        }
    };
    const list = {
        replaceChildren() { this.children = []; },
        append(option) { this.children.push(option); }
    };
    const form = {elements: {username, query}, requestSubmit() {}};
    const history = {
        querySelector() {}, replaceChildren() { this.children = []; },
        append(item) { this.children.push(item); }
    };
    const nodes = {
        form, '#hint': {}, '#suggestions': list, '#history': history,
        output: {replaceChildren(child) { this.child = child; }, scrollIntoView() {}},
        '#clear': {}, '#local': {}, '#tree': {querySelector() {}},
        '#direction': {}, '#dimensions': {}, '#step': {}, '#final': {}
    };
    let timer;
    const context = {
        location: {}, fetch, Blob, AbortController, Image: class {}, localStorage, confirm: () => true,
        setTimeout(fn) { timer = fn; }, clearTimeout() {},
        document: {
            querySelector: key => nodes[key],
            querySelectorAll: () => [],
            createElement: () => ({
                children: [], setAttribute() {}, prepend() {}, scrollIntoView() {}, focus() {},
                append(...items) { this.children.push(...items); },
                click() { this.onclick(); },
                getContext: () => ({drawImage() {}}),
                toDataURL: () => 'data:image/webp;base64,abc'
            })
        }
    };
    vm.runInNewContext(readFileSync(__dirname + '/preview.js', 'utf8'), context);

    return {
        history, nodes, context, clear: nodes['#clear'],
        remember(name) {
            context.remember('channel', name, {naturalWidth: 128, naturalHeight: 128});
        },
        load(login) {
            username.value = login;
            username.oninput();
            return timer();
        },
        type(value, caret = value.length) {
            Object.assign(query, {value, selectionStart: caret, selectionEnd: caret});
            query.oninput();
            return list.hidden ? [] : list.children.map(option => option.textContent);
        },
        query, list
    };
}

test('completes one word using all preloaded aliases, preserving case and surrounding words', async () => {
    const names = Array.from({length: 500}, (_, i) => ({name: 'Cat' + i, id: String(i)}));
    names.push({name: 'забыл', id: 'abc'}, {name: 'заброс', id: '../invalid'});
    const urls = [];
    const {load, type, query, list} = editor(async url => {
        urls.push(url);
        return url.endsWith('/refferency') ? new Response('42') : Response.json({emote_set: {emotes: names}});
    });
    await load('@Refferency');
    assert.deepEqual(type('Cat0  ЗАБ stackx', 9), ['забыл']);
    query.onkeydown({key: 'ArrowDown', preventDefault() {}});
    query.onkeydown({key: 'Enter', preventDefault() {}});
    assert.equal(query.value, 'Cat0  забыл stackx');
    assert.ok(list.hidden);
    assert.deepEqual(type('забыл rev'), ['revx', 'revy', 'revt']);
    list.children[0].click();
    assert.equal(query.value, 'забыл revx ');
    assert.deepEqual(urls, ['https://decapi.me/twitch/id/refferency', 'https://7tv.io/v3/users/twitch/42']);
});

test('a late response from the previous channel cannot replace current suggestions', async () => {
    const old = Promise.withResolvers();
    const {load, type} = editor(async url => {
        if (url.endsWith('/first')) return old.promise;
        if (url.endsWith('/second')) return new Response('2');
        const name = url.endsWith('/2') ? 'New' : 'Old';
        return Response.json({emote_set: {emotes: [{name, id: 'abc'}]}});
    });
    const first = load('first');
    await load('second');
    old.resolve(new Response('1'));
    await first;
    assert.deepEqual(type(''), ['New']);
});

test('preview history is bounded, newest first, persistent and clearable', () => {
    let saved;
    const storage = {
        getItem: () => saved,
        setItem(key, value) { saved = value; }
    };
    const first = editor(null, storage);
    for (let i = 0; i < 32; i++) first.remember('Cat' + i);
    first.remember('Cat10');
    const next = editor(null, storage);
    assert.equal(next.history.children.length, 30);
    assert.equal(next.history.children[0].title, 'Cat10');
    assert.equal(next.history.children[1].title, 'Cat31');
    assert.equal(next.history.children.at(-1).title, 'Cat2');
    assert.equal(next.query.value, 'Cat10');
    next.clear.onclick();
    assert.deepEqual(JSON.parse(saved), []);
});

test('unavailable local storage still allows in-tab history', () => {
    const {remember, history} = editor(null);
    remember('забыл');
    assert.equal(history.children[0].title, 'забыл');
});

test('selecting a tree step and returning to the result leaves history untouched', () => {
    const {context, nodes, history} = editor(null);
    const previous = history.children;
    const source = {name: 'Cat', image: 'cat', inputs: []};
    const root = context.branch({name: 'revx', image: 'flipped', inputs: [source]}, true);
    const sourceButton = root.children[0].children[0].children.at(-1);
    sourceButton.click();
    assert.equal(nodes.output.child.alt, 'Cat');
    assert.equal(nodes['#final'].hidden, false);
    nodes['#final'].onclick();
    assert.equal(nodes.output.child.alt, 'revx');
    assert.equal(nodes['#final'].hidden, true);
    assert.equal(history.children, previous);
});

test('exact repeats skip the worker, but a different channel alias ID invalidates the result', async () => {
    const {context} = editor(null);
    let renders = 0;
    context.Worker = class {
        terminate() {}
        postMessage({ids}) {
            renders++;
            this.onmessage({data: {tree: {image: ids.Cat}, images: {[ids.Cat]: new Uint8Array([1])}}});
        }
    };
    const preview = id => context.render(null, {Cat: id}, 'Cat', new AbortController().signal);
    assert.equal((await preview('one')).tree.image, 'one');
    assert.equal((await preview('one')).tree.image, 'one');
    assert.equal((await preview('two')).tree.image, 'two');
    assert.equal(renders, 2);
});
