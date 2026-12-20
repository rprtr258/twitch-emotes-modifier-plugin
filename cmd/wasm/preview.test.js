// Exercise the built worker without depending on live 7TV data or a local API.
const assert = require('node:assert/strict');
const {readFileSync} = require('node:fs');
const {test} = require('node:test');
const vm = require('node:vm');

const site = file => readFileSync(`_site/${file}`);
const modulePromise = WebAssembly.compile(site('twemod.wasm'));

async function render(query) {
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
        postMessage: message => messages.push(message),
        async fetch(url) {
            switch (url) {
                case 'https://7tv.io/v3/users/twitch/42':
                    return Response.json({emote_set: {emotes: [{name: 'Cat', id: 'abc'}]}});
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
        await worker.onmessage({data: {module: await modulePromise, room: '42', query}});
        return messages.at(-1);
    } finally {
        // The browser terminates the worker after receiving a result.
        for (const timer of timers) clearTimeout(timer);
    }
}

test('the Pages worker renders a stacked WebP in memory', async () => {
    const {webp, error} = await render('Cat>dup>revx>stackx');
    assert.ifError(error);
    const bytes = Buffer.from(webp);
    assert.equal(bytes.toString('ascii', 8, 12), 'WEBP');
    // The opaque, single-frame fixture produces a VP8 keyframe.
    assert.equal(bytes.toString('ascii', 12, 16), 'VP8 ');
    assert.equal(bytes.readUInt16LE(26) & 0x3fff, 256);
    assert.equal(bytes.readUInt16LE(28) & 0x3fff, 128);
});

test('the Pages worker returns the renderer error to the preview', async () => {
    assert.equal((await render('Missing>revx')).error, 'unknown channel emote: Missing');
});
