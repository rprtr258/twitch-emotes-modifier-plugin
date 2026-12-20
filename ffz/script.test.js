const assert = require('node:assert/strict');
const {test} = require('node:test');
const [manifest] = require('./addons.json');

let addon;
class Addon {
    static register(id, info, version) {
        assert.equal(id, manifest.id);
        assert.equal(version, manifest.version);
        addon = new this();
    }
    inject(name) {
        assert.equal(name, 'chat');
        this.chat = {
            addTokenizer: tokenizer => { this.active = tokenizer; },
            removeTokenizer: tokenizer => {
                assert.equal(this.active, tokenizer);
                this.active = null;
            }
        };
    }
    emit(event) { assert.equal(event, 'chat:update-lines'); }
}
global.FrankerFaceZ = {utilities: {addon: {Addon}}};
require('./script.js');
const {process: tokenize, render} = addon.tokenizer;
const text = text => ({type: 'text', text});

test('enabling and disabling replaces the tokenizer cleanly', () => {
    addon.onEnable();
    assert.equal(addon.active, addon.tokenizer);
    addon.onDisable();
    assert.equal(addon.active, null);
});

test('preserves surrounding text, punctuation, and other FFZ tokens', () => {
    const link = {type: 'link', text: 'vahui>gray'};
    const input = [text('hey  TrollDespair,SnowTime>over! vahui>dup>revx>stackx 🚀'), link];
    const channel = '70930005';
    assert.deepEqual(tokenize(input, {roomID: channel}), [
        text('hey  '), {type: 'twemod', text: 'TrollDespair,SnowTime>over', channel},
        text('! '), {type: 'twemod', text: 'vahui>dup>revx>stackx', channel}, text(' 🚀'), link
    ]);
    assert.deepEqual(tokenize(input, {}), input);
});

test('ignores ordinary text and unknown suffixes', () => {
    const tokens = [text('vahui hi,there hello>there 1>0 nope>revxx https://a.com/vahui>gray')];
    assert.deepEqual(tokenize(tokens, {roomId: 1}), tokens);
});

test('uses the source room and keeps text on image failure', () => {
    const [token] = tokenize([text('vahui>gray')], {roomId: 3, sourceRoomID: '42'});
    const el = render(token, (tag, props, ...children) => ({tag, props, children}));
    const [fallback, img] = el.children;
    assert.equal(img.props.src, 'https://localhost:8001/render/42?q=vahui%3Egray');
    assert.equal(fallback.children[0], token.text);
    const currentTarget = {previousElementSibling: fallback, style: {}};
    img.props.onLoad({currentTarget});
    assert.equal(fallback.hidden, true);
    img.props.onError({currentTarget});
    assert.equal(fallback.hidden, false);
    assert.equal(currentTarget.style.display, 'none');
});
