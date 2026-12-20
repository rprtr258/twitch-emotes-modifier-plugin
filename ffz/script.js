(() => {
    const type = 'twemod';
    const unary = /^(?:gray|rave|shake|slide_in|rev[xyt]|[id]scale[xyt])$/;
    const binary = /^(?:over|stack[xyt]|scale[xyt])$/;

    // As in logic.ParseMessage, only take a span ending in a modifier
    // that leaves one result. Preserve the original spacing for fallback.
    function combinationEnd(words, start) {
        let depth = 0, end = -1;
        for (let i = start; i < words.length && i < start + 40; i++) {
            const word = words[i][0];
            const op = word.replace(/[!?.]+$/, '');
            if (op === 'dup') {
                if (!depth) break;
                depth++;
            } else if (op === 'swap') {
                if (depth < 2) break;
            } else if (binary.test(op)) {
                if (depth < 2) break;
                depth--;
            } else if (unary.test(op)) {
                if (!depth) break;
            } else {
                if (/[,>]/.test(word) || word.includes('://')) break;
                depth++;
                continue;
            }
            if (depth === 1) end = i;
            if (op !== word) break;
        }
        return end;
    }

    function process(tokens, msg) {
        const channel = msg?.sourceRoomID || msg?.roomID || msg?.roomId;
        if (!/^[1-9]\d{0,19}$/.test(channel)) return tokens;

        const out = [];
        for (const token of tokens) {
            if (token.type !== 'text') {
                out.push(token);
                continue;
            }

            const words = [...token.text.matchAll(/\S+/g)];
            let start = 0;
            for (let i = 0; i < words.length; i++) {
                const end = combinationEnd(words, i);
                if (end < 0) continue;
                const index = words[i].index;
                const text = token.text.slice(index, words[end].index + words[end][0].length).replace(/[!?.]+$/, '');
                if ([...text].length > 256) continue;

                if (start < index)
                    out.push({...token, text: token.text.slice(start, index)});
                out.push({type, text, channel});
                start = index + text.length;
                i = end;
            }
            if (start < token.text.length)
                out.push({...token, text: token.text.slice(start)});
        }
        return out;
    }

    // Keep the original text visible until the WebP has actually loaded.
    function render({channel, text}, h) {
        return h('span', {title: text},
            h('span', null, text),
            h('img', {
                key: channel + ':' + text,
                src: `https://localhost:8001/render/${channel}?q=${encodeURIComponent(text)}`,
                referrerPolicy: 'no-referrer',
                crossOrigin: 'anonymous',
                alt: text,
                style: {display: 'none', height: '28px', maxWidth: '168px', objectFit: 'contain', verticalAlign: 'middle'},
                onLoad({currentTarget: img}) {
                    if (img.previousElementSibling) img.previousElementSibling.hidden = true;
                    img.style.display = 'inline-block';
                },
                onError({currentTarget: img}) {
                    if (img.previousElementSibling) img.previousElementSibling.hidden = false;
                    img.style.display = 'none';
                }
            })
        );
    }

    class EmoteCombinations extends FrankerFaceZ.utilities.addon.Addon {
        constructor(...args) {
            super(...args);
            this.inject('chat');
            // After links and Twitch emotes, before third-party emotes.
            this.tokenizer = {type, priority: 12, process, render};
        }

        onEnable() {
            this.chat.addTokenizer(this.tokenizer);
            this.emit('chat:update-lines');
        }

        onDisable() {
            this.chat.removeTokenizer(this.tokenizer);
            this.emit('chat:update-lines');
        }
    }

    EmoteCombinations.register(type, null, '0.1.0');
})();
