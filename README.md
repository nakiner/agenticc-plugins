# Plugins for agenticc

The public plugin store for agenticc. Install plugins from the desktop app's **Plugins** page, with `/plugins` in the terminal, or from the shell:

```sh
agenticc plugin search
agenticc plugin install web-search-brave
```

From agenticc 0.9.8 on, `agenticc plugin install` without a name lists what can be installed, with the name to write first.

Plugins in this repository use `"api": 2` in `plugin.json`, in the form of agenticc 0.9.7. An older agenticc keeps the versions it has.

The list of this store is signed, and what comes from it is shown as **Verified**: it is what the owner of the store published. That says where a plugin came from, not that its code is without a fault: read what it asks for ([what the signature protects](docs/publishing.md#what-the-signature-protects)).

## Plugins

| Plugin | What it does |
| --- | --- |
| [local-review](plugins/local-review/) | Comments on lines of the changes, sent to the agent as one review |
| [github-review](plugins/github-review/) | The comments of a GitHub pull request at their lines, and your answers back |
| [web-search-brave](plugins/web-search-brave/), [web-search-exa](plugins/web-search-exa/) | Web search with your own key |
| [tinyasr](plugins/tinyasr/) | Dictation: speech becomes text on your computer, in more than 70 languages |
| [cua-driver](plugins/cua-driver/) | Sees the screen and uses the mouse and keyboard |
| [agy](plugins/agy/) | Antigravity as a connection, with the sign-in it has |
| [claude](plugins/claude/) | Claude Code as a connection, with the sign-in it has |
| [openai](plugins/openai/) | Two connections to the models of a ChatGPT plan |
| [muse](plugins/muse/) | The models of Muse Code as a connection, with the sign-in it has. It takes the place of muse-code |
| [gemini](plugins/gemini/) | Gemini CLI as a connection, with its own loop and tools |
| [weather](plugins/weather/) | Small example of a plugin with a JavaScript script |

## Documentation

- [docs/README.md](docs/README.md) — full plugin contract (manifest, permissions, events/actions, JavaScript, panels, Changes, settings, auth, WASM tools, speech/files, data parts, lifecycle, publishing)
- [docs/connections.md](docs/connections.md) — how to connect a model program or a service
- [CONTRIBUTING.md](CONTRIBUTING.md) — how to write, test locally and submit a plugin
- [AGENTS.md](AGENTS.md) — short guide for coding agents
- [docs/publishing.md](docs/publishing.md) — `store.json`, archives, CI, `index.json` and hosting your own plugin repository
