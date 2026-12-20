importScripts('./wasm_exec.js');

// Go evaluates sequentially and waits for each lookup before requesting
// the next one. This worker handles a single expression.
self.lookupImage = (id, done) => {
    self.onmessage = ({data}) => done(data);
    postMessage({lookup: id});
};

self.onmessage = async ({data: {module, ids, query}}) => {
    try {
        const go = new Go();
        go.argv = ['twemod', query, JSON.stringify(ids)];
        go.exit = code => {
            if (code) postMessage({error: 'The WebAssembly renderer stopped unexpectedly.'});
        };
        const instance = await WebAssembly.instantiate(module, go.importObject);
        await go.run(instance);
    } catch (error) {
        postMessage({error: error.message});
    }
};
