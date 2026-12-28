# Releasing Halpwords

Releases are built by GitHub Actions from a version tag. Everything below
the first section is set up once.

## Cutting a release

1. Make sure `main` is green in CI, and try a build: `make check`, then
   `make serve-web` or `make bundle-mac` and play a floor.
2. Add a section for the version to [CHANGELOG.md](../CHANGELOG.md), headed
   `## v1.2.3`. It becomes the release notes.
3. Tag and push:

   ```sh
   git tag -a v1.2.3 -m "Halpwords v1.2.3"
   git push origin v1.2.3
   ```

The [Release workflow](../.github/workflows/release.yml) then:

- runs the tests;
- builds the Linux, Windows (x64 and Arm) and web versions on Linux, and the
  universal macOS app on macOS;
- publishes a GitHub release with the archives and `SHA256SUMS.txt`;
- puts the web version on GitHub Pages, at
  <https://halpworld.github.io/halpwords/>.

To check the builds without publishing anything, run the workflow by hand
from the Actions tab (**Run workflow**). Its archives are in the run's
artifacts.

The version comes from `git describe`, so a build from a tag says `v1.2.3`
on the title screen, and anything else says where it was built from.

## Building

`make help` lists the targets. Go 1.26 is needed. Everything goes into
`dist/`, which is not committed.

The `toolchain` line in `go.mod` (and `tools/staticcheck/go.mod`) is the
oldest Go that CI and releases use, so they get its security fixes. Before
a release, move both to the newest patch release on <https://go.dev/dl/>,
and check with `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
A newer Go on your computer is used as it is, so keep that up to date too.

| Target | What it makes |
|---|---|
| `run` | Runs the game from source. |
| `test`, `vet`, `check` | `go test ./...`; `go vet`, staticcheck and a gofmt check; both. CI runs the same. |
| `balance`, `sounds`, `icon` | The balance tables; the sounds as WAV files in `dist/sounds`; the icons in `dist/icon` (PNGs, `halpwords.icns`, `halpwords.ico`). |
| `build` | A binary for this computer in `dist/`. |
| `build-mac`, `build-mac-intel` | `dist/mac-arm64` and `dist/mac-amd64`, from any OS. |
| `build-mac-universal` | `dist/mac-universal`, joined with `lipo` (macOS only). |
| `bundle-mac` | `dist/Halpwords.app`, from `build/macos/Info.plist`, signed (macOS only). |
| `build-windows`, `build-windows-arm64` | `dist/windows-amd64` and `dist/windows-arm64`, from any OS. They run `winres` first, which adds the icon and version. |
| `build-linux` | `dist/linux-amd64`. Run it on Linux: it needs the C packages listed in the README. |
| `build-web` | `dist/web`: `halpwords.wasm`, `wasm_exec.js`, icons and `index.html`. `SERVER=https://…` names the server it talks to (below). |
| `serve-web` | `build-web`, then serves `dist/web` at <http://localhost:8000>. |
| `build-moved` | `dist/moved`: the *We've moved* page (see below). |
| `release-mac`, `release-windows`, `release-linux`, `release-web` | The archives in `dist/release`. |
| `clean` | Removes `dist/` and the generated Windows resources. |

`build/web/index.html` is the web page. `build-web` copies it into
`dist/web` with `@VERSION@`, `@WASM_SIZE@` and `@SERVER@` filled in (the
page shows the size while it loads). The macOS `Info.plist` has
`@VERSION@` too.

A web build talks to <https://halpwords.com> unless it is built with
`SERVER`, like the desktop game unless `HALPWORDS_SERVER` is set. A web
page has no environment of its own, so `SERVER` is written into the page,
which hands it to the game as `HALPWORDS_SERVER` before the game starts
(`go.env` in `wasm_exec.js`):

```sh
make build-web SERVER=https://test.halpwords.com   # the test server's web game
make serve-web SERVER=http://localhost:8080        # against a local halpwords-server
```

The link, reports and everything else that uses `serverurl` then go
there. `SERVER` must be `https` (or `http` to this computer), with only
plain URL characters; anything else stops the build. Only the command
line sets it: a `SERVER` in the environment is ignored. The release
workflow never passes `SERVER`, so release builds talk to halpwords.com.
Don't run `make release-web SERVER=…`: it would package a test build. halpwords-server's `hw deploy-web` builds
the test server's web game this way, at <https://play.test.halpwords.com>
(`deploy/docker/README.md` in that repo).

The archives are named for the version:

- `Halpwords-<version>-macos.zip`
- `Halpwords-<version>-windows-amd64.zip` and `-windows-arm64.zip`
- `Halpwords-<version>-linux-amd64.tar.gz` (with `LICENSE` and the icon)
- `Halpwords-<version>-web.zip`
- `SHA256SUMS.txt`, made by the workflow

### Versions

`VERSION` is `git describe --tags --always --dirty`, set into
`game.Version` with `-ldflags`. `VERSION_NUM` is the leading `x.y.z` of that, for the
app bundle and `.exe`, or `0.0.0` when there is none. A build
with no version set says `dev` and the commit it was built from.

### CI and the release workflow

[ci.yml](../.github/workflows/ci.yml) runs on every push and pull request.
On Linux it runs `make vet`, `make test`, a short balance check
(`go run ./tools/balance -runs 100 -floors 9`), then builds Linux, macOS,
Windows and web and keeps them as the artifact `halpwords-builds`. On macOS
it runs `make test` and `make bundle-mac` (artifact `Halpwords-mac`).

[release.yml](../.github/workflows/release.yml) runs on a tag starting `v`,
or by hand as a dry run that publishes nothing. Its jobs are `test`, then
`linux-windows-web`, and `macos` (which signs and notarises when the
secrets below are set; Windows builds are not signed),
then, for tags only, `publish` (checksums and the GitHub release) and
`pages` (deploys the web game).

### The web game

The web game is `dist/web`, plain static files, so any static host works.
Today it is served from GitHub Pages by the release workflow (Pages source:
GitHub Actions). The wasm file is about 27 MB, so it is loaded once and
cached by the browser. Saves live in the browser's local storage, which is
why the address matters (see below). There is no server code in the web
build: the optional link and AI helper are plain HTTPS calls from the page.

### The CHANGELOG

Write changes under `## Unreleased` as you go. To release, rename that
heading to the version, exactly as the tag (`## v1.2.3`) and add a new empty
`## Unreleased` above it. The workflow copies the section whose heading
is exactly the tag (`## v1.2.3`), or the tag, a space and more text
(`## v1.2.3 - 2026-10-16`) into the release notes; if there is none, the
release gets a plain line. The match is exact, so `## v1.2.30` and
`## v1.2.3-rc1` are not taken for `v1.2.3`. Notes for anything the server
relies on
(list format, grading, scores, maps, `pkg/` names) are required.

## One-time setup

### GitHub Pages

In the repository's **Settings → Pages**, set **Source** to **GitHub
Actions**. The web version is then at
<https://halpworld.github.io/halpwords/>. Don't set a custom domain here, or
on the organisation's own `halpworld.github.io` site: that would redirect
this address before players' saves have moved (see below).

### Signing and notarising the macOS app

Without this, the app is signed just for the Mac that runs it, and macOS
asks players to right-click and choose **Open** the first time. With it,
the app opens like any other.

You need an [Apple Developer](https://developer.apple.com/programs/)
account. Add these repository secrets (**Settings → Secrets and variables →
Actions**):

| Secret | What |
|---|---|
| `MACOS_CERT_P12` | Your **Developer ID Application** certificate and key, exported from Keychain Access as a `.p12`, then base64-encoded: `base64 -i cert.p12 \| pbcopy` |
| `MACOS_CERT_PASSWORD` | The password you gave the `.p12` |
| `MACOS_SIGN_IDENTITY` | The certificate's name, such as `Developer ID Application: Jane Doe (AB12CD34EF)` |
| `APPLE_ID` | The Apple ID of the developer account |
| `APPLE_TEAM_ID` | The team ID, such as `AB12CD34EF` |
| `APPLE_APP_PASSWORD` | An [app-specific password](https://support.apple.com/102654) for that Apple ID |

With the first three the app is signed; with all six it is also notarised
and stapled.

To sign locally, pass the identity to make:

```sh
make bundle-mac MACOS_SIGN_IDENTITY="Developer ID Application: Jane Doe (AB12CD34EF)"
```

### Windows

The Windows builds carry the icon and version, added by
[go-winres](https://github.com/tc-hib/go-winres) (fetched by `go run` the
first time). They are not code-signed, so SmartScreen may warn about them
until they are well known; signing needs a code-signing certificate and is
not set up.

## The web game's address

Where players are sent to play in a browser is `move.WebURL` in
[internal/move/move.go](../internal/move/move.go). The README and this file
link to it, and `make test` fails if they don't agree. Today it is the
GitHub Pages address, <https://halpworld.github.io/halpwords/>. It is moving
to `play.halpwords.com` (halpwords-server W1.16).

A browser keeps local storage per address, so the saves at the old address
(the hero, word memory, own word lists, Hall of Fame and settings) can't be
seen at the new one. So the old address will serve a small *We've moved*
page, [web/moved](../web/moved) (`make build-moved` builds it into
`dist/moved`). It reads the saves and opens the new address with them in
the URL fragment (`#import=…`, compressed), which browsers never send to a
server. The game there takes them in once, asks before replacing progress
that browser already has, and clears the fragment. A save too big for one
address (over 900,000 characters once compressed, which is rare, as a
browser only holds about 5 MB) goes in parts: the game fetches each part
from the old page in turn. The AI helper's keys (`ai.json`) stay behind,
since an address can end up in the browser's history; players set them up
again. The format is described in `internal/move`.

The proposed release workflow for after the move is
[docs/cutover/release.yml](cutover/release.yml). It pushes the web game to
the `halpworld/play` repository, whose Pages site has the custom domain
`play.halpwords.com`, and puts the *We've moved* page on this repository's
Pages site, only once the new address has the game.

### Cut-over checklist

> **Out of date: do only step 1 for now.** Since 5 December 2026 (an owner
> decision, in halpwords-server's PLAN.md), `play.halpwords.com` is served
> from the Docker host, not from GitHub Pages. Don't create the
> `halpworld/play` site, add its `CNAME` record or use
> [docs/cutover/release.yml](cutover/release.yml): they would take the web
> game off the Docker host. The later steps need rewriting for it first.

For a person to do, in this order. The old address keeps serving the game
until step 6.

1. **Claim the domain first.** In the `halpworld` organisation's
   **Settings → Pages**, choose **Add a domain**, enter `halpwords.com`,
   add the `TXT` record it shows to the DNS and press **Verify**. This
   covers `play.halpwords.com` too. Keep the `TXT` record for good. Don't go
   on until the domain shows as verified: once the DNS points at GitHub
   Pages, anyone on GitHub could otherwise claim the address and serve
   their own page on it.
2. **The new site**, then its DNS. Create the public repository
   `halpworld/play` with a `README` on `main`. In its **Settings → Pages**,
   set **Source** to **Deploy from a branch**, `main`, `/ (root)`, and
   **Custom domain** to `play.halpwords.com`. Only then add the DNS record
   (halpwords-server W0.10): a `CNAME` from `play.halpwords.com` to
   `halpworld.github.io`. Check the `CAA` records allow Let's Encrypt,
   which GitHub Pages uses. Wait for the certificate, and tick **Enforce
   HTTPS**. If the site is ever taken down, remove the `CNAME` record
   first.
3. **The deploy key.** `ssh-keygen -t ed25519 -f play-deploy -N ""`. Add
   `play-deploy.pub` to `halpworld/play` as a deploy key with write access,
   and the private key `play-deploy` to this repository as the Actions
   secret `PLAY_DEPLOY_KEY`. Delete both files.
4. **A rehearsal**, before the old address changes. Put the web game on
   the new site by hand (`make build-web`, then push `dist/web` with a
   `CNAME` file containing `play.halpwords.com` to `halpworld/play`) and
   check <https://play.halpwords.com/> plays. Then, in a browser that has
   played at <https://halpworld.github.io/halpwords/>, open that address,
   open the browser's developer console and paste in the whole of
   `web/moved/moved.js`: it does what the moved page will do. Check that
   the hero, word memory, an own word list, the Hall of Fame and the
   settings arrive; that the game asks first when the new address already
   has progress; and that the address bar loses its `#import=…`.
5. **The code.** On a branch: set `WebURL = PlayURL` in
   `internal/move/move.go`; change the web game links in `README.md` and in
   this file to <https://play.halpwords.com/> (`make test` says
   which are left); copy `docs/cutover/release.yml` over
   `.github/workflows/release.yml` (this needs someone who may change
   workflows); add a CHANGELOG line. Merge.
6. **Tag a release.** The workflow puts the game on
   `play.halpwords.com` first, then the *We've moved* page on
   `halpworld.github.io/halpwords/`. From then on every old link lands on
   the moved page, which hands over any saves and opens the new address:
   old links redirect only once the saves have gone with them.
7. **Check it live**: in a browser that played at the old address, open
   <https://halpworld.github.io/halpwords/> and check the progress arrives
   at <https://play.halpwords.com/>. Tell players (release notes, the
   website).
8. **Keep the moved page up** for at least a year. Never set a custom
   domain on this repository's Pages site: that turns the old address into
   a plain redirect, and any saves still there are lost to their players.
   halpwords-server's API allows only `https://play.halpwords.com` for
   CORS, so check that is in its configuration too.
