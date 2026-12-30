# Plugins for agenticc

The plugins agenticc offers in its store. Install one from the app's page "Plugins", with `/plugins` in the terminal, or:

```sh
agenticc plugin search
agenticc plugin install web-search-brave
agenticc plugin install web-search-brave@1.0.0
```

They need a version of agenticc that reads `"api": 2` in `plugin.json`; the next release will.

| Plugin | What it does |
| --- | --- |
| [local-review](plugins/local-review/) | Comments on lines of the changes, sent to the agent as one review |
| [web-search-brave](plugins/web-search-brave/), [web-search-exa](plugins/web-search-exa/) | Web search with your own key |
| [cua-driver](plugins/cua-driver/) | Sees the screen and uses the mouse and keyboard |
| [muse-code](plugins/muse-code/) | Muse Code as a connection |
| [weather](plugins/weather/) | A small example of a plugin with a script |

## Add or change a plugin

A plugin is a folder in `plugins/`, named like the plugin:

- `plugin.json`: what the plugin is and what it may do. A change needs a higher `version`.
- `main.js`, `skills/` and so on: its files. A module in Go stands in `src/`, and `"build"` in `store.json` names its folder.
- `store.json`: `category`, `author`, `changes` (what is new), and if needed `needs`, `platforms`, `build`.
- `icon.png` (256×256), and up to four pictures in `screenshots/`. PNG, 256 KiB each.

Check it before you push:

```sh
go test ./... && go run ./tools/publish
```

This writes the archives of new versions to `dist/`. Do not commit the changed `index.json`: a push to `main` builds the
modules, publishes each new version as a release and updates `index.json`. agenticc reads that file and checks the
digest of every archive. Published versions never change and stay installable.

A repository of your own works the same way: copy `tools/`, `.github/` and `go.mod`,
and add it in agenticc as a plugin source.
