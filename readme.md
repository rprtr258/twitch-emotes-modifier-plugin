# twitch emotes modifier

Modify and combine twitch emotes to create new ones.

## How to use

This project defines stack language used like this:
```
vahui>dup>stacky,Widevahui>iscaley>iscalex>stackx
```
This program does following:
1. pushes [vahui](https://7tv.app/emotes/62c5c34724fb1819d9f08b4d) emote on stack
1. `dup`licates emote on stack
1. `stack`s two emotes on stack by `y` axis, then pushes result back to stack
1. pushes [Widevahui](https://7tv.app/emotes/63053d5701b7faa7ef5f2a78) emote on stack
1. `i`ncreases `scale` of top stack emote by `y` axis, then pushes result back to stack
1. `i`ncreases `scale` of top stack emote by `x` axis, then pushes result back to stack
1. `stack`s two emotes on stack by `x` axis, then pushes result back to stack

(someday i will make more graphicals explanations)

### Examples
Some examples to begin with, each with its result attached below the query.
Run `go run ./cmd/update-readme` to regenerate the section; queries without an image failed to run.

<!-- examples:start -->
`TrollDespair,SnowTime>over`

![TrollDespair,SnowTime>over](examples/0bec73feca45003e5c84ec79654f6bdd8afda75d.webp)

`Susge>dup>revx>stackx>dup>revy>stacky>revx`

![Susge>dup>revx>stackx>dup>revy>stacky>revx](examples/50b85f8285659365c1a558ebb420dba2826c7aaf.webp)

`DIESOFCRINGE>dscalex`

![DIESOFCRINGE>dscalex](examples/24d5f66ab01518b5c6af73e8828dbf2d76179997.webp)

`DIESOFCRINGE>dscaley`

![DIESOFCRINGE>dscaley](examples/e580e7be47f60ae6ac9af9e302eea9f366d47bf0.webp)

`DIESOFCRINGE>iscalex>iscalex>iscalex>dscalet>dscalet`

![DIESOFCRINGE>iscalex>iscalex>iscalex>dscalet>dscalet](examples/4b7ca926cb0849ca5ed0c13fece359175b6be7bd.webp)

`vahui>dup>stacky,Widevahui>iscaley>iscalex>stackx`

![vahui>dup>stacky,Widevahui>iscaley>iscalex>stackx](examples/940b7e073173566c939f4054ed5857046d486534.webp)

`vahui,Widevahui,vahui>stackx>stackx`

![vahui,Widevahui,vahui>stackx>stackx](examples/801898df473cc703f00b7644be1e856c6a44e667.webp)

`Widevahui,vahui>stackx`

![Widevahui,vahui>stackx](examples/060cdf6a3205f34a6e57c1db520a02547d374d35.webp)

`Widevahui>iscaley>iscalex`

![Widevahui>iscaley>iscalex](examples/9ccc6a1f5a038eb1e9c54b5bfa4ba703949a94b6.webp)

`TrollDespair,JailTime>over`

![TrollDespair,JailTime>over](examples/40bdb2a880a063a0318c0c18bf23f645fc228623.webp)

`TrollDespair,SnowTime>over`

![TrollDespair,SnowTime>over](examples/0bec73feca45003e5c84ec79654f6bdd8afda75d.webp)

`peepoClap,SnowTime>over`

![peepoClap,SnowTime>over](examples/0e0068e0ffa10eab9e3481681c2c33ae6754182c.webp)

`DIESOFCRINGE>revt`

![DIESOFCRINGE>revt](examples/4b16d8d9b0cefe207c06cfbe4b109faa08e27961.webp)

`DIESOFCRINGE>revx`

![DIESOFCRINGE>revx](examples/ebce0928e231aa774868871536fa186f7ef89d0e.webp)

`DIESOFCRINGE>revy`

![DIESOFCRINGE>revy](examples/c804f757ead65491c004f18a565877e54b31faa1.webp)

`DIESOFCRINGE,DIESOFCRINGE>revt>stackt`

![DIESOFCRINGE,DIESOFCRINGE>revt>stackt](examples/1dd84209d53144ffa10d867b553e9f6e6c150477.webp)

`DIESOFCRINGE,DIESOFCRINGE>revt>stackx`

![DIESOFCRINGE,DIESOFCRINGE>revt>stackx](examples/65916bf81760793423a7f21765a425b8bc18ba32.webp)

`DIESOFCRINGE,DIESOFCRINGE>revt>stacky`

![DIESOFCRINGE,DIESOFCRINGE>revt>stacky](examples/a6ca6cae842b53ec76efa11037e21c94bb79c67b.webp)

`Watching>dup>stackx,Ceiling>stackx,Resting,vahui,Ceiling>stackx>stackx,Resting,WatchingR>dup>stackx>stackx>stacky>stacky`

![Watching>dup>stackx,Ceiling>stackx,Resting,vahui,Ceiling>stackx>stackx,Resting,WatchingR>dup>stackx>stackx>stacky>stacky](examples/59ff4bda63a24e41f10e2fc2730a8ce9e11583c1.webp)
<!-- examples:end -->

## Available modifiers

### Meta modifiers
Meta modifiers just manipulates stack.
- `>dup` - `dup`licates last item on stack
- `>swap` - `swap`s two last items on stack

<!-- operators:nilary:start -->
| command | stack before | stack after |
|---|---|---|
| `vahui>dup` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) |
| `vahui,peepoClap>swap` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) |
<!-- operators:nilary:end -->

### Unary modifiers
Unary modifiers take emote from stack, modifies it, then pushes result back to stack.
- `>revx` - `rev`erses emote by `x` axis
- `>revy` - `rev`erses emote by `y` axis
- `>revt` - `rev`erses emote by `t`ime axis
- `>iscalex` - `i`ncreases `scale` of emote by `x` axis
- `>iscaley` - `i`ncreases `scale` of emote by `y` axis
- `>iscalet` - `i`ncreases `scale` of emote by `t`ime axis, slowing it down
- `>dscalex` - `d`ecreases `scale` of emote by `x` axis
- `>dscaley` - `d`ecreases `scale` of emote by `y` axis
- `>dscalet` - `d`ecreases `scale` of emote by `t`ime axis, speeding it up

<!-- operators:unary:start -->
| command | stack before | stack after |
|---|---|---|
| `DIESOFCRINGE>revx` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>revx](examples/ebce0928e231aa774868871536fa186f7ef89d0e.webp) |
| `DIESOFCRINGE>revy` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>revy](examples/c804f757ead65491c004f18a565877e54b31faa1.webp) |
| `DIESOFCRINGE>revt` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>revt](examples/4b16d8d9b0cefe207c06cfbe4b109faa08e27961.webp) |
| `DIESOFCRINGE>iscalex` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>iscalex](examples/e2c4f64efc858154d5816e35ab61e161ee7cffea.webp) |
| `DIESOFCRINGE>iscaley` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>iscaley](examples/3a6502e863a9c5d47f05fbd92cd0c8435434eb89.webp) |
| `DIESOFCRINGE>iscalet` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>iscalet](examples/cf1a0106ec861947d1f2e9f3743f73e5de4b327d.webp) |
| `DIESOFCRINGE>dscalex` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>dscalex](examples/24d5f66ab01518b5c6af73e8828dbf2d76179997.webp) |
| `DIESOFCRINGE>dscaley` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>dscaley](examples/e580e7be47f60ae6ac9af9e302eea9f366d47bf0.webp) |
| `DIESOFCRINGE>dscalet` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE>dscalet](examples/995cd8995ea9269944d5395d3796b03b0dbe5284.webp) |
<!-- operators:unary:end -->

### Binary modifiers
Binary modifiers take two emotes from stack, modifies them into single emote, then pushes result back to stack.
- `>over` - puts one emote `over` another
- `>stackx` - `stack`s emotes by `x` axis
- `>stacky` - `stack`s emotes by `y` axis
- `>stackt` - `stack`s emotes by `t`ime axis, so one emote is showed first, then other

<!-- operators:binary:start -->
| command | stack before | stack after |
|---|---|---|
| `TrollDespair,SnowTime>over` | ![TrollDespair](examples/01EZPGMA6G00047EF100A1SBTF.webp) ![SnowTime](examples/01FE5VRARG000FV5W0DYEQ6JKP.webp) | ![TrollDespair,SnowTime>over](examples/0bec73feca45003e5c84ec79654f6bdd8afda75d.webp) |
| `vahui,DIESOFCRINGE>stackx` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![vahui,DIESOFCRINGE>stackx](examples/9a2d4a90d095f8635786c590e320abe4311ef801.webp) |
| `vahui,peepoClap>stacky` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![vahui,peepoClap>stacky](examples/923fcb67d38ebea57c04a80a888c1f0d56918e15.webp) |
| `vahui,peepoClap>stackt` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![vahui,peepoClap>stackt](examples/12a2c42c866319e897c4a1547450451df52f7966.webp) |
<!-- operators:binary:end -->

## Known limitations
- images must match exactly by size, e.g. when `over` - they must be exactly of same size, when `stackx` - must be same height, etc.
- merged animated emotes may produce somehow laggy animations with frames longer than they must be. Not sure why, because of go bindings for `libwebp`, because of `libwebp`, because of format limitations or what
- very early version, random errors may occur
- not optimised in any way, larger emotes or emotes with high number of frames takes proportionally longer time to process
