# twitch emotes modifier

Modify and combine a Twitch channel’s 7TV emotes.

## Preview in the browser

The [GitHub Pages preview](https://rprtr258.github.io/twitch-emotes-modifier-plugin/)
runs the Go renderer in a WebAssembly worker. Enter a Twitch username such as
`rprtr258` and a combination such as `vahui DIESOFCRINGE stackx`. The browser
looks up the username with [DecAPI](https://decapi.me/), then requests the
channel’s emote set from 7TV. Type part of a name in the combination field
and select a suggestion with the mouse or the arrow keys and Enter.
Try **забыл** to preview a single emote in `refferency`. Add `revx` to flip it
horizontally. Select any step in the **Combination tree** to inspect its image
or scale factor. **Show result** returns to the final image without changing
the expression or history.

The browser caches channel aliases for ten minutes and reuses source images
and rendered steps when you edit a combination. With browser storage enabled,
the cache survives reloads. Changing a modifier only requires rendering the
steps that depend on the change.

**History** keeps thumbnails, channel names and expressions for the last 30
distinct successful previews in this browser, newest first. Select an entry to
render it again with the current channel aliases. Use **Clear** to remove the
saved entries.

The browser downloads full-size images only for the preview. The expression
and generated images stay in the browser. The preview needs internet access
and works without a rendering server, Twitch credentials or an FFZ installation.

### Build and deploy

Run `make site` with Go 1.26 and Make. The static files in `_site/` include
the matching Go WebAssembly runtime. To test them locally, run
`python3 -m http.server 8080 --bind 127.0.0.1 --directory _site` and open
[localhost:8080](http://localhost:8080/). Use `node --test cmd/wasm/preview.test.js`
after building to test the worker with a local WebP fixture.

In [Settings → Pages](https://github.com/rprtr258/twitch-emotes-modifier-plugin/settings/pages),
set **Build and deployment → Source** to **GitHub Actions** once.
The [Pages workflow](.github/workflows/pages.yml) builds, tests and publishes
the static site on pushes to `master`. You can also run it from **Actions →
Deploy preview to GitHub Pages → Run workflow**.

### Continuous integration

Run `make ci` to reproduce the [CI checks](.github/workflows/ci.yml) locally.
Use the latest Go 1.26 patch, a C compiler for race detection, libwebp, Node.js 22
with npm, golangci-lint v2.16.0 and govulncheck v1.11.0. Make downloads
actionlint, Oxlint and HTML Validate on demand.

- `make lint lint-workflows lint-web` checks Go formatting, Go and JavaScript
  lint rules, the workflows and the preview HTML.
- `make check-go` verifies modules, builds the native commands, runs vet for
  native and WebAssembly targets, and runs tests with race detection and
  coverage. It reruns the tests with the pure Go WebP backend.
- `make check-vulns` scans both targets for known vulnerabilities.
- `make check-web` builds the static site and tests the add-on and compiled worker.

Pull requests and branch pushes run these checks. On `master`, Pages runs
the same suite and deploys the tested site only after all checks pass.

## Use in Twitch chat with FrankerFaceZ

**Emote Combinations** renders expressions in the messages you see, using the
7TV emote set of the Twitch channel that sent each message. Twitch still sends
the original text. Other viewers need the add-on and their own running server
to see the images. No Twitch login or API key is needed by the server.

### Local installation

1. Install the [FrankerFaceZ User Script](https://www.frankerfacez.com/)
   using a userscript manager such as Tampermonkey. Disable any duplicate
   FFZ browser extension. The [FFZ development instructions](https://github.com/FrankerFaceZ/Add-Ons#getting-started)
   require the userscript for local add-ons.
2. With Go 1.26, Make and OpenSSL installed, run `make dev` from the repository
   root. Leave it running while using Twitch. This starts both the add-on server
   and renderer on the loopback interface. No separate API or Node build is needed.
3. Open [the local preview](https://localhost:8001/) in the same browser profile
   you use for Twitch. Accept the self-signed certificate for this localhost
   server if prompted. You should see two mirrored emotes. You can try other
   combinations here without posting to chat.
4. On Twitch, open **FFZ Control Center → Add-Ons → Development** and enable
   **Use Local Development Server**. Reload Twitch and allow local network
   access if the browser asks.
5. Return to **Add-Ons**, select **All** and clear the Control Center search.
   Search for `twemod` and click **Enable** on **Emote Combinations (twemod)**.

### Try it

Separate emote names, numbers and modifiers with spaces. Try these in
`rprtr258` (Twitch ID `70930005`).

- `vahui dup revx stackx` puts a mirrored copy next to the original.
- `TrollDespair SnowTime over` layers snow over the first emote.
- `hello vahui gray!` changes only the emote and keeps the punctuation.

Use the channel’s exact 7TV aliases. For example, `забыл revx` flips
`забыл` horizontally in `refferency`.
Native Twitch, BTTV and FFZ emotes are outside the renderer's current scope.
Hover over a result to see its expression. If a name is missing, a combination
is invalid or too large, or the server is offline, the text stays visible.
To see why a combination failed, enter it and the same Twitch username in
the [local preview](https://localhost:8001/). The result area shows the
renderer’s error, including mismatched dimensions or exceeded limits.

Only the room ID and matching expressions are requested from localhost.
The server fetches channel sets and images from 7TV, caches sets for ten
minutes and saves WebPs in the repository root. Chat expressions are limited
to 256 characters and 40 tokens, with explicit scale factors from 0.125 to 4.
Each transform allows up to 2048 pixels per side, 1200 frames and 33,554,432
pixels across all frames (128 MiB of RGBA output).

### Troubleshooting and development

- **Missing add-on** — Copy `https://localhost:8001/script/addons.json` into a
  new tab in the browser profile running Twitch. Accept the local development
  certificate if prompted and check that the JSON lists `twemod`. Opening it
  in an editor's built-in browser only covers that browser. Reload Twitch.
- **Check the connection** — The [preview](https://localhost:8001/) shows the
  most recent cross-origin requests for the manifest and add-on script since startup.
  Opening the manifest directly does not count. In Chrome, click the site
  controls beside the **Twitch** address, open **Site settings** and check
  **Loopback network** (or **Local network access**). Allow it and reload Twitch.
- **Still missing** — In the Twitch tab, open Developer Tools → Network, filter
  by `localhost:8001` and reload. If there is no request for `addons.json`, check
  that the userscript is active and the development setting stayed enabled.
  If the browser blocked access to localhost, check the local or loopback
  network permission for Twitch in site settings.
- **Restart** — Use Ctrl+C to stop the server and `make dev` to start it again.
  The localhost certificate and key are kept under `$XDG_CACHE_HOME/twemod`
  (by default `~/.cache/twemod`). The server does not install a system trust root.
- **Edit** — Reload Twitch after changing `ffz/script.js` or `ffz/addons.json`.
  Rebuild with `make site` after preview changes. Restart `make dev` after
  server changes. Run `go test ./...` and
  `node --test ffz/script.test.js` for the renderer and add-on tests.
- **Remove** — Disable **Emote Combinations** and **Use Local Development Server**
  in FFZ, then stop the server.

## How to use

The CLI uses the same space-separated syntax as chat and the preview.
For example, `go run . 0.5 vahui scalex` halves the width of `vahui`.
Here’s how to combine two results in one expression.

```
vahui dup stacky Widevahui iscaley iscalex stackx
```

1. `vahui dup stacky` stacks two copies of [vahui](https://7tv.app/emotes/62c5c34724fb1819d9f08b4d) vertically.
2. `Widevahui iscaley iscalex` doubles the height and width of [Widevahui](https://7tv.app/emotes/63053d5701b7faa7ef5f2a78).
3. `stackx` places the two results side by side.

### Examples

These examples use the 7TV aliases in `rprtr258`. To regenerate the images
and modifier tables, run `go run ./cmd/update-readme` from the repository root.

<!-- examples:start -->
`vahui dup revx stackx`

![vahui dup revx stackx](examples/15f0af50492c6329fb9dac6f37f9d6847666361d.webp)

`0.5 vahui scalex`

![0.5 vahui scalex](examples/a1120bf769c62e9ca756c57a91bce479f70a49fb.webp)

`vahui DIESOFCRINGE stackx`

![vahui DIESOFCRINGE stackx](examples/9a2d4a90d095f8635786c590e320abe4311ef801.webp)

`TrollDespair SnowTime over`

![TrollDespair SnowTime over](examples/0bec73feca45003e5c84ec79654f6bdd8afda75d.webp)

`Susge dup revx stackx dup revy stacky revx`

![Susge dup revx stackx dup revy stacky revx](examples/50b85f8285659365c1a558ebb420dba2826c7aaf.webp)

`DIESOFCRINGE dscalex`

![DIESOFCRINGE dscalex](examples/24d5f66ab01518b5c6af73e8828dbf2d76179997.webp)

`DIESOFCRINGE dscaley`

![DIESOFCRINGE dscaley](examples/e580e7be47f60ae6ac9af9e302eea9f366d47bf0.webp)

`DIESOFCRINGE iscalex iscalex iscalex dscalet dscalet`

![DIESOFCRINGE iscalex iscalex iscalex dscalet dscalet](examples/4b7ca926cb0849ca5ed0c13fece359175b6be7bd.webp)

`vahui dup stacky Widevahui iscaley iscalex stackx`

![vahui dup stacky Widevahui iscaley iscalex stackx](examples/940b7e073173566c939f4054ed5857046d486534.webp)

`vahui Widevahui vahui stackx stackx`

![vahui Widevahui vahui stackx stackx](examples/801898df473cc703f00b7644be1e856c6a44e667.webp)

`Widevahui vahui stackx`

![Widevahui vahui stackx](examples/060cdf6a3205f34a6e57c1db520a02547d374d35.webp)

`Widevahui iscaley iscalex`

![Widevahui iscaley iscalex](examples/9ccc6a1f5a038eb1e9c54b5bfa4ba703949a94b6.webp)

`TrollDespair JailTime over`

![TrollDespair JailTime over](examples/40bdb2a880a063a0318c0c18bf23f645fc228623.webp)

`peepoClap SnowTime over`

![peepoClap SnowTime over](examples/0e0068e0ffa10eab9e3481681c2c33ae6754182c.webp)

`DIESOFCRINGE revt`

![DIESOFCRINGE revt](examples/4b16d8d9b0cefe207c06cfbe4b109faa08e27961.webp)

`DIESOFCRINGE revx`

![DIESOFCRINGE revx](examples/ebce0928e231aa774868871536fa186f7ef89d0e.webp)

`DIESOFCRINGE revy`

![DIESOFCRINGE revy](examples/c804f757ead65491c004f18a565877e54b31faa1.webp)

`DIESOFCRINGE DIESOFCRINGE revt stackt`

![DIESOFCRINGE DIESOFCRINGE revt stackt](examples/1dd84209d53144ffa10d867b553e9f6e6c150477.webp)

`DIESOFCRINGE DIESOFCRINGE revt stackx`

![DIESOFCRINGE DIESOFCRINGE revt stackx](examples/65916bf81760793423a7f21765a425b8bc18ba32.webp)

`DIESOFCRINGE DIESOFCRINGE revt stacky`

![DIESOFCRINGE DIESOFCRINGE revt stacky](examples/a6ca6cae842b53ec76efa11037e21c94bb79c67b.webp)

`Watching dup stackx Ceiling stackx Resting vahui Ceiling stackx stackx Resting WatchingR dup stackx stackx stacky stacky`

![Watching dup stackx Ceiling stackx Resting vahui Ceiling stackx stackx Resting WatchingR dup stackx stackx stacky stacky](examples/59ff4bda63a24e41f10e2fc2730a8ce9e11583c1.webp)
<!-- examples:end -->

## Available modifiers

### Meta modifiers

- `dup` copies the top item on the stack.
- `swap` switches the top two items.

Both leave two items to combine. For example, `vahui dup revx stackx`
flips the copy horizontally and puts it next to the original.

<!-- operators:nilary:start -->
| command | stack before | stack after |
|---|---|---|
| `vahui dup` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) |
| `vahui peepoClap swap` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) |
<!-- operators:nilary:end -->

### Unary modifiers

These change the top emote on the stack.

- `revx` flips it horizontally, `revy` flips it vertically and `revt` reverses playback.
- `iscalex`, `iscaley` and `iscalet` double the width, height or duration.
- `dscalex`, `dscaley` and `dscalet` halve the width, height or duration.
- `gray` converts the image to grayscale. Try `vahui gray`.
- `shake` shifts each frame randomly, `slide_in` slides in from the left and `rave` cycles the hue of an animation.

For a custom scale, put the factor before the emote and end with `scalex`,
`scaley` or `scalet`. For example, `1.5 vahui scalet` stretches playback to
1.5 times its original duration.

<!-- operators:unary:start -->
| command | stack before | stack after |
|---|---|---|
| `DIESOFCRINGE revx` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE revx](examples/ebce0928e231aa774868871536fa186f7ef89d0e.webp) |
| `DIESOFCRINGE revy` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE revy](examples/c804f757ead65491c004f18a565877e54b31faa1.webp) |
| `DIESOFCRINGE revt` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE revt](examples/4b16d8d9b0cefe207c06cfbe4b109faa08e27961.webp) |
| `DIESOFCRINGE iscalex` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE iscalex](examples/e2c4f64efc858154d5816e35ab61e161ee7cffea.webp) |
| `DIESOFCRINGE iscaley` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE iscaley](examples/3a6502e863a9c5d47f05fbd92cd0c8435434eb89.webp) |
| `DIESOFCRINGE iscalet` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE iscalet](examples/cf1a0106ec861947d1f2e9f3743f73e5de4b327d.webp) |
| `DIESOFCRINGE dscalex` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE dscalex](examples/24d5f66ab01518b5c6af73e8828dbf2d76179997.webp) |
| `DIESOFCRINGE dscaley` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE dscaley](examples/e580e7be47f60ae6ac9af9e302eea9f366d47bf0.webp) |
| `DIESOFCRINGE dscalet` | ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![DIESOFCRINGE dscalet](examples/995cd8995ea9269944d5395d3796b03b0dbe5284.webp) |
<!-- operators:unary:end -->

### Binary modifiers

These combine the top two emotes into a single result.

- `over` layers the second emote over the first.
- `stackx` places them side by side.
- `stacky` places the second below the first.
- `stackt` plays the two emotes in sequence.

<!-- operators:binary:start -->
| command | stack before | stack after |
|---|---|---|
| `TrollDespair SnowTime over` | ![TrollDespair](examples/01EZPGMA6G00047EF100A1SBTF.webp) ![SnowTime](examples/01FE5VRARG000FV5W0DYEQ6JKP.webp) | ![TrollDespair SnowTime over](examples/0bec73feca45003e5c84ec79654f6bdd8afda75d.webp) |
| `vahui DIESOFCRINGE stackx` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![DIESOFCRINGE](examples/01FCX95ZG80009QXBMY7YYTVBJ.webp) | ![vahui DIESOFCRINGE stackx](examples/9a2d4a90d095f8635786c590e320abe4311ef801.webp) |
| `vahui peepoClap stacky` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![vahui peepoClap stacky](examples/923fcb67d38ebea57c04a80a888c1f0d56918e15.webp) |
| `vahui peepoClap stackt` | ![vahui](examples/01G7A85KAR00029YRR37CZ12TD.webp) ![peepoClap](examples/01F6NET6G00009JYTB75QDKV1S.webp) | ![vahui peepoClap stackt](examples/12a2c42c866319e897c4a1547450451df52f7966.webp) |
<!-- operators:binary:end -->

## Known limitations
- images must match exactly by size, e.g. when `over` - they must be exactly of same size, when `stackx` - must be same height, etc.
- merged animated emotes may produce somehow laggy animations with frames longer than they must be. Not sure why, because of go bindings for `libwebp`, because of `libwebp`, because of format limitations or what
- very early version, random errors may occur
- not optimised in any way, larger emotes or emotes with high number of frames takes proportionally longer time to process
