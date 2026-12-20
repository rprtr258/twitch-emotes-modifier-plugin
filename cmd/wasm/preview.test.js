// Exercise the built worker without depending on live 7TV data or a local API.
const assert = require('node:assert/strict');
const {readFileSync} = require('node:fs');
const {test} = require('node:test');
const vm = require('node:vm');

const site = file => readFileSync(`_site/${file}`);
const modulePromise = WebAssembly.compile(site('twemod.wasm'));

async function render(query, cache = new Map(), downloads = []) {
    const messages = [];
    const timers = new Set();
    const worker = vm.createContext({
        crypto, performance, TextDecoder, TextEncoder, WebAssembly, Uint8Array,
        Headers, AbortController, clearTimeout, console,
        setTimeout(...args) {
            const timer = setTimeout(...args);
            timers.add(timer);
            return timer;
        },
        importScripts: path => vm.runInContext(site(path), worker),
        postMessage(message) {
            if (message.lookup) {
                const data = cache.get(message.lookup) ?? null;
                queueMicrotask(() => worker.onmessage({data}));
            } else {
                messages.push(message);
            }
        },
        async fetch(url) {
            downloads.push(url);
            switch (url) {
                case 'https://cdn.7tv.app/emote/abc/4x':
                    return new Response(readFileSync('examples/01EZPGMA6G00047EF100A1SBTF.webp'),
                        {headers: {'Content-Type': 'image/webp'}});
                default:
                    throw new Error('Unexpected request ' + url);
            }
        }
    });
    worker.self = worker;
    vm.runInContext(site('worker.js'), worker);
    try {
        await worker.onmessage({data: {module: await modulePromise, ids: {'забыл': 'abc', '1984': 'abc', 'gray': 'abc'}, query}});
        const result = messages.at(-1);
        for (const [id, bytes] of Object.entries(result.images ?? {})) cache.set(id, bytes);
        if (result.error) return result;
        return {...result, webp: cache.get(result.tree.image)};
    } finally {
        // The browser terminates the worker after receiving a result.
        for (const timer of timers) clearTimeout(timer);
    }
}

test('the Pages worker renders a stacked WebP in memory', async () => {
    const {webp, error, tree, images} = await render('забыл dup revx stackx');
    assert.ifError(error);
    assert.equal(tree.name, 'stackx');
    const [original, flipped] = tree.inputs;
    assert.equal(original.name, 'забыл');
    assert.equal(flipped.name, 'revx');
    assert.equal(flipped.inputs[0].copyOf, 'забыл');
    assert.equal(flipped.inputs[0].image, original.image);
    assert.equal(Object.keys(images).length, 3);
    assert.equal(images[tree.image], webp);
    const bytes = Buffer.from(webp);
    assert.equal(bytes.toString('ascii', 8, 12), 'WEBP');
    // The opaque, single-frame fixture produces a VP8 keyframe.
    assert.equal(bytes.toString('ascii', 12, 16), 'VP8 ');
    assert.equal(bytes.readUInt16LE(26) & 0x3fff, 256);
    assert.equal(bytes.readUInt16LE(28) & 0x3fff, 128);
});

test('the Pages worker returns the renderer error to the preview', async () => {
    assert.equal((await render('Missing revx')).error, 'unknown channel emote: Missing');
});

test('bare aliases return the original file and a single source node', async () => {
    for (const name of ['забыл', '1984', 'gray']) {
        const {webp, error, tree} = await render(name);
        assert.ifError(error);
        assert.equal(tree.name, name);
        assert.equal(tree.inputs.length, 0);
        assert.deepEqual(Buffer.from(webp), readFileSync('examples/01EZPGMA6G00047EF100A1SBTF.webp'));
    }
    assert.equal((await render('Unknown')).error, 'unknown channel emote: Unknown');
    assert.match((await render('забыл забыл')).error, /combine multiple emotes/);
});

test('the tree reflects reordered operands, scale factors and cache hits', async () => {
    const {tree, images, error} = await render('0.5 забыл scalex 0.5 1984 scalex swap stackx');
    assert.ifError(error);
    const [left, right] = tree.inputs;
    assert.equal(left.name, 'swap');
    assert.equal(left.inputs[0].name, 'scalex');
    assert.equal(left.inputs[0].inputs[0].name, '0.5');
    assert.equal(left.inputs[0].inputs[1].name, '1984');
    assert.equal(right.inputs[0].inputs[1].name, 'забыл');
    assert.equal(left.image, right.image);
    assert.equal(Object.keys(images).length, 3);
});

test('fresh workers reuse unchanged subexpressions even when another branch changes', async () => {
    const cache = new Map();
    const downloads = [];
    const query = 'забыл revx 1984 gray stackx';
    const first = await render(query, cache, downloads);
    assert.ifError(first.error);
    assert.equal(Object.keys(first.images).length, 4);
    const changed = await render('забыл revx 1984 revy stackx', cache, downloads);
    assert.ifError(changed.error);
    assert.equal(changed.tree.inputs[0].image, first.tree.inputs[0].image);
    assert.deepEqual(Object.keys(changed.images).sort(), [changed.tree.inputs[1].image, changed.tree.image].sort());
    const repeated = await render(query, cache, downloads);
    assert.ifError(repeated.error);
    assert.equal(Object.keys(repeated.images).length, 0);
    assert.equal(repeated.webp, first.webp);
    assert.deepEqual(downloads, ['https://cdn.7tv.app/emote/abc/4x']);
});

test('correcting a failed last step reuses the already rendered inputs', async () => {
    const cache = new Map();
    const downloads = [];
    const failed = await render('забыл revx stackx', cache, downloads);
    assert.match(failed.error, /expected emote/);
    const fixed = await render('забыл revx dup stackx', cache, downloads);
    assert.ifError(fixed.error);
    assert.deepEqual(Object.keys(fixed.images), [fixed.tree.image]);
    assert.equal(downloads.length, 1);
});
