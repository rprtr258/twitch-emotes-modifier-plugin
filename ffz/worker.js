importScripts('./wasm_exec.js');

// Each worker owns a single Go run, including its in-memory WebP cache.
self.onmessage = async ({data: {module, room, query}}) => {
    try {
        const go = new Go();
        go.argv = ['twemod', room, query];
        go.exit = code => {
            if (code) postMessage({error: 'The WebAssembly renderer stopped unexpectedly.'});
        };
        const instance = await WebAssembly.instantiate(module, go.importObject);
        await go.run(instance);
    } catch (error) {
        postMessage({error: error.message});
    }
};
