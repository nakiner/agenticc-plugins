# Publishing plugins

This page describes how plugins are structured in this repository, packed into archives, checked by CI, listed in `index.json`, and hosted in your own repository.

## Plugin folder in this repository

Each plugin lives in `plugins/<name>/`, where `<name>` matches `"name"` in `plugin.json`:

```text
plugins/<name>/
├── plugin.json           manifest ("api": 2, semver "version")
├── store.json            store metadata (not packed into the archive)
├── icon.png              256×256 PNG, ≤ 256 KiB (not packed)
├── screenshots/          optional, up to 4 PNGs, ≤ 256 KiB each (not packed)
├── README.md             optional short guide for users (packed)
└── …                     main.js, skills/, commands/, agents/, bin/, hooks/, data/
```

For Go WebAssembly modules, put the Go package in `src/<module>/` and set `"build": "src/<module>"` in `store.json`. Do not commit a prebuilt `plugin.wasm`; the publisher builds it cleanly when packing a new version.

## `store.json`

Required by `tools/publish` (JSON Schema in `schema/`). Not included in the downloadable archive.

```json
{
  "category": "Search",
  "author": "nakiner",
  "build": "src/web-search",
  "needs": "A Brave API key",
  "platforms": ["linux", "darwin", "windows"],
  "changes": "First version in the store."
}
```

| Field | Type | Meaning |
| --- | --- | --- |
| `category` | string | Required, one line, up to 64 bytes. Free text (for example `Review`, `Search`, `Agents`, `Computer use`). |
| `author` | string | Required, one line, up to 120 bytes. Author name or handle. |
| `changes` | string | Required, up to 1,000 bytes, may have several lines. Release notes for this version. |
| `needs` | string | Optional, one line, up to 200 bytes. External requirement shown in the store (for example `A Brave API key`). |
| `platforms` | string[] | Optional list of `darwin`, `linux`, `windows` if **nothing** of the plugin works elsewhere: the store then does not offer it there. If only one MCP server or connection is limited, write `platforms` at that part in `plugin.json` instead. |
| `build` | string | Optional relative path to a Go package folder (for example `src/web-search`). Built with `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<name>/<code.wasm> ./<build>`; `plugin.json` has to name the module in `code.wasm`. |

The store also takes less of two fields of `plugin.json` than agenticc does: `title` up to 120 **bytes** (60 Cyrillic letters) and `homepage` up to 512. One text past a limit would make agenticc refuse the whole list, so `tools/check` refuses it.

## Icon and screenshots

- `icon.png`: **required**. PNG, **256×256**, at most **256 KiB**.
- `screenshots/*.png`: optional, at most **4** PNG files, at most **256 KiB** each.
- Only shown by the store; never packed into the `.tar.gz` archive, so `plugin.json` may name nothing there.

## What an archive may hold

`tools/publish` packs `plugins/<name>/` into a PAX `.tar.gz` archive, skipping `store.json`, `icon.png` and `screenshots/`. It refuses hidden files (starting with `.`) and non-regular files (such as symlinks).

When agenticc installs an archive (`.tar.gz`, at most **40 MiB** compressed, **64 MiB** unpacked, **256** files, **1,024** entries with the folders), it accepts **only**:

- `plugin.json` (≤ 64 KiB)
- The file named by `code.js` (≤ 1 MiB) and the file named by `code.wasm` (≤ 32 MiB, valid WebAssembly binary)
- Files under `skills/`, `commands/`, `agents/`, `bin/`, `hooks/`, `data/`
- Top-level text files named `README`, `LICENSE`, `LICENCE`, `NOTICE`, `COPYING` or `CHANGELOG` (any case, optional `.md` or `.txt`)

Symlinks, hidden files, names that are not valid on Windows (`a?b`, `CON.txt`), and names differing only in case or in how an accent is written are refused. So is an archive without a file that `plugin.json` names. The executable bit (`0755`) is preserved only under `bin/`, `hooks/` and `skills/`.

## Versions and immutability

- `plugin.json` must have `"api": 2`, `"name"` matching the folder (`^[a-z0-9][a-z0-9-]{0,63}$`), and `"version"` matching `^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$` (for example `1.0.0` or `1.2.0-beta.1`).
- **Versions are compared as versions:** number by number, so `1.10.0` is later than `1.9.0`; a version with a tag is before the one without it (`1.0.0-beta`, then `1.0.0`); two tags are compared as text, so `beta.10` is before `beta.9`. A new version has to be later than the published one.
- **Published versions never change.** `tools/publish` computes a `content` SHA-256 digest of all packable plugin files (plus all regular non-`*_test.go` files in `store.json`'s `build` directory, without the module that `build` makes).
- If `version` matches the current published version in `index.json` and `content` changed, `tools/publish` fails and asks you to raise `version`. So it does when `platforms` in `store.json` changed. Other `changes` in `store.json` alone do not get into the list: `tools/publish` says so and keeps the published ones.
- Reusing any earlier version from `versions` is also refused.
- **A published version stays available.** It moves to `versions` with its archive, digest, `agenticc` and `platforms`, so a version that needs a newer agenticc, or fewer platforms, takes nothing from those who run the one before. `agenticc plugin install <name>@<version>` gets it. Only deleting the plugin's folder takes the plugin with all its versions out of the list.
- Go files outside the `build` directory that the module imports, such as `sdk/`, count as its source: after a change there the next publishing asks for a new version of every plugin that uses them.

## What CI does

`.github/workflows/publish.yml` runs the checks of [CONTRIBUTING.md](../CONTRIBUTING.md#4-run-the-checks) on every pull request and push, and fails a pull request that changes `index.json`. After a push to `main` it packs the new versions, uploads each archive to a GitHub release `<name>-v<version>`, and then commits `index.json`: the list never names an archive that is not there. A run that changes the list waits for the approval of the store's owner (environment `store`), then signs it. Do **not** commit `index.json` or `dist/` yourself.

## `index.json` format

`{"signature": "...", "plugins": [ ... ]}`, written by `tools/publish`; [index.json](../index.json) is an example. agenticc accepts up to **1 MiB** and **2,000** entries, so `tools/publish` writes no more; one invalid entry rejects the whole list.

`signature` is base64 of an Ed25519 signature over the line `agenticc plugin index 1` with its line feed and then the value of `plugins`, byte for byte as it stands in the file. agenticc has the public keys of the built-in store ([store.pub](../store.pub)) and takes that list only with a valid signature; what comes from it is shown as **Verified**. A list of your own needs none, and what comes from it is shown as **Unverified**. `tools/publish` goes on only from a list that a key of `store.pub` signed. Never edit `index.json` by hand: a changed space ends the signature.

You need the other fields only for a list of your own that you write by hand:

| Field | Meaning |
| --- | --- |
| `name`, `version` | As in `plugin.json`; the archive has to hold this very plugin and version. |
| `source`, `sha256`, `size` | `https://` address of the `.tar.gz` (in a local list a path too), its digest (64 lower-case hex digits) and its bytes. |
| `permissions` | Those of `plugin.json`: an archive that asks for one not listed here is refused. |
| `api`, `agenticc`, `platforms` | What it takes to run it. An agenticc of another contract, an older one or another system shows the plugin and does not install it. |
| `title`, `description` (`about`, up to 2,000 bytes), `author`, `category`, `needs`, `homepage`, `changes`, `date` | Shown in the store. Without a `homepage`, `tools/publish` names the plugin's folder at GitHub. |
| `icon`, `screenshots` | `{"url", "sha256"}`, and up to 4 of them. |
| `parts` | Ids and names of the parts, by which the store marks where the plugin works (window, terminal, model). `connections` has the whole objects of `plugin.json`, `programs` their `id`, `title`, `command`, `find` and `platforms`: by these agenticc offers the plugin to a person whose profile names the connection, or who has its program or login file. |
| `versions` | Earlier versions, newest first. Each has `version`, `api`, `agenticc`, `platforms`, `source`, `sha256`, `size`, `date`, `changes` and `content`, with the meaning they have here; `permissions` is not among them. With `versions`, the entry and each of them must have a `version`, and none twice. |
| `content` | For `tools/publish` alone: the digest it finds a change without a new version by. |

## Hosting your own plugin repository

1. Begin your own GitHub repository with a copy of this one without `plugins/`, `index.json` and `store.pub`. Without `store.pub` nothing is signed and no key is needed.
2. Add your plugins under `plugins/<name>/` and push to `main`. GitHub Actions publishes releases and updates `index.json`.
3. Add `https://raw.githubusercontent.com/<owner>/<repo>/main/index.json` (or a local absolute file path to an `index.json` for local testing) to `plugin_indexes` in your agenticc profile:
   - In the desktop app: **Plugins** → add source.
   - In the shell: `agenticc settings edit` and add the URL under `"plugin_indexes"`.

If the built-in store and one of your own sources list the same name, the store's entry is used. If two of your own sources list the same name, agenticc refuses to install it until one of them stops listing it.
