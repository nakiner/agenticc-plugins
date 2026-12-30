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
| `category` | string | Required. Store category, free text (for example `Review`, `Search`, `Agents`, `Computer use`). |
| `author` | string | Required. Author name or handle. |
| `changes` | string | Required. Release notes for this version (copied to `index.json`). |
| `needs` | string | Optional external requirement shown in the store (for example `A Brave API key`). |
| `platforms` | string[] | Optional list of `darwin`, `linux`, `windows` if **nothing** of the plugin works elsewhere: the store then does not offer it there. If only one MCP server or connection is limited, write `platforms` at that part in `plugin.json` instead. |
| `build` | string | Optional relative path to a Go package folder (for example `src/web-search`). Built with `GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o plugins/<name>/plugin.wasm ./<build>`. |

## Icon and screenshots

- `icon.png`: **required**. PNG, **256×256**, at most **256 KiB**.
- `screenshots/*.png`: optional, at most **4** PNG files, at most **256 KiB** each.
- Only shown by the store; never packed into the `.tar.gz` archive.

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
- **Published versions never change.** `tools/publish` computes a `content` SHA-256 digest of all packable plugin files (plus all regular non-`*_test.go` files in `store.json`'s `build` directory, excluding `plugin.wasm`).
- If `version` matches the current published version in `index.json` and `content` changed, `tools/publish` fails and asks you to raise `version`.
- Reusing any earlier version from `versions` is also refused.
- **A published version stays available.** It moves to `versions` with its archive, digest, `agenticc` and `platforms`, so a version that needs a newer agenticc, or fewer platforms, takes nothing from those who run the one before. `agenticc plugin install <name>@<version>` gets it. Only deleting the plugin's folder takes the plugin with all its versions out of the list.
- Go files outside the `build` directory that the module imports, such as `sdk/`, count as its source: after a change there the next publishing asks for a new version of every plugin that uses them.

## What CI does

`.github/workflows/publish.yml` runs two jobs:

1. **`check`** (on every pull request and push to `main`):
   - On pull requests, fails if `index.json` differs from the base branch.
   - `go vet ./... && go test ./...`
   - `go run ./tools/check`
   - `go run ./tools/publish -repo "$GITHUB_REPOSITORY"`
2. **`publish`** (on push to `main` after `check` passes):
   - Runs `go run ./tools/check` and `go run ./tools/publish -repo "$GITHUB_REPOSITORY" -commit "$GITHUB_SHA"` to build new archives into `dist/` and update `index.json`.
   - Uploads every `dist/<name>-v<version>.tar.gz` to a GitHub release tagged `<name>-v<version>` **first** (so `index.json` never references a missing archive).
   - Commits and pushes the updated `index.json`.

Do **not** commit `index.json` or `dist/` in a pull request.

## `index.json` format

Top-level object: `{"plugins": [ ... ]}`. agenticc accepts an index up to **1 MiB** and **2,000** entries; one invalid entry rejects the whole index.

Each entry in `plugins`:

| Field | Type | Meaning |
| --- | --- | --- |
| `name` | string | Plugin name. |
| `title` | string | Display name from `plugin.json` (omitted if empty). |
| `description` | string | `about` from `plugin.json` (omitted if empty; agenticc limit 2,000 bytes). |
| `author` | string | From `store.json` (omitted if empty). |
| `category` | string | From `store.json` (omitted if empty). |
| `agenticc` | string | The least version of agenticc, from `plugin.json` (omitted if empty). An older one shows the plugin and does not install it. |
| `platforms` | string[] | From `store.json` (omitted if empty). Elsewhere the plugin is shown and not installed. |
| `homepage` | string | `homepage` from `plugin.json`, or default `https://github.com/<repo>/tree/main/plugins/<name>`. |
| `needs` | string | From `store.json` (omitted if empty). |
| `permissions` | string[] | `permissions` from `plugin.json` (up to 64). On install, agenticc refuses any archive whose manifest asks for a permission not listed here. |
| `api` | integer | `api` from `plugin.json`. agenticc of another contract shows the plugin and does not install it. |
| `parts` | object | The ids and names of `ui`, `actions`, `commands`, `speech`, `tools`, `mcp` and `skills` from `plugin.json`; from them the store marks where the plugin works: window, terminal, model. `connections` has the `id`, `title`, `command` and `install` of each, so that a person sees before installing which program is needed. `mcp` and `connections` have their `platforms` too. |
| `icon` | object | `{"url": "https://raw.githubusercontent.com/...", "sha256": "<64 hex>"}`. |
| `screenshots` | object[] | Up to 4 `{"url", "sha256"}` objects (omitted if none). |
| `version` | string | Latest published version. |
| `source` | string | Archive download URL (`https://github.com/<repo>/releases/download/<name>-v<version>/<name>-v<version>.tar.gz`). |
| `sha256` | string | 64 lower-case hex digits of the `.tar.gz` archive. |
| `size` | integer | Archive size in bytes. |
| `date` | string | Publish date in UTC (`YYYY-MM-DD`). |
| `changes` | string | Release notes from `store.json` (omitted if empty). |
| `content` | string | SHA-256 digest of source files used to detect changes without a version bump. |
| `versions` | object[] | Earlier release objects (`version`, `api`, `agenticc`, `platforms`, `source`, `sha256`, `size`, `date`, `changes`, `content`), newest first (omitted if none). |

## Hosting your own plugin repository

1. Copy `tools/`, `sdk/`, `templates/`, `docs/`, `.github/` and `go.mod` into your own GitHub repository.
2. Add your plugins under `plugins/<name>/` and push to `main`. GitHub Actions publishes releases and updates `index.json`.
3. Add `https://raw.githubusercontent.com/<owner>/<repo>/main/index.json` (or a local absolute file path to an `index.json` for local testing) to `plugin_indexes` in your agenticc profile:
   - In the desktop app: **Plugins** → add source.
   - In the shell: `agenticc settings edit` and add the URL under `"plugin_indexes"`.

If the built-in store and one of your own sources list the same name, the store's entry is used. If two of your own sources list the same name, agenticc refuses to install it until one of them stops listing it.
