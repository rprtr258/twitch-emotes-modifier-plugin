(() => {
    const type = 'twemod';
    const operand = /(?:[0-9]+\.)?[-A-Za-z0-9_():]{1,99}/;
    const operator = />(?:dup|swap|over|gray|rave|shake|slide_in|rev[xyt]|stack[xyt]|[id]?scale[xyt])/;
    const query = new RegExp(`^${operand.source}(?:,${operand.source}|${operator.source})+$`);

    function process(tokens, msg) {
        const channel = msg?.sourceRoomID || msg?.roomID || msg?.roomId;
        if (!/^[1-9]\d{0,19}$/.test(channel)) return tokens;

        const out = [];
        for (const token of tokens) {
            if (token.type !== 'text' || !token.text.includes('>')) {
                out.push(token);
                continue;
            }

            let start = 0;
            for (const match of token.text.matchAll(/\S+/g)) {
                const text = match[0].replace(/[!?.]$/, '');
                if (text.length > 256 || !text.includes('>') || !query.test(text)) continue;

                if (start < match.index)
                    out.push({...token, text: token.text.slice(start, match.index)});
                out.push({type, text, channel});
                start = match.index + text.length;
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
