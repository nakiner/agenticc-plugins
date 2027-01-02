# The module of the plugin tinyasr

[tinyasr](https://github.com/dkaraush/tinyasr) as a WASI module that answers the events of agenticc
([docs/speech-and-files.md](../../docs/speech-and-files.md)).

- `build.sh` fetches tinyasr at a fixed commit, tests, and builds `plugins/tinyasr/tinyasr.wasm`. It needs git and
  [rustup](https://rustup.rs), which takes the Rust of `rust-toolchain.toml`. The module is committed: on Linux x86-64 the
  same source gives the same bytes, so after a build `git status` shows no change.
- `src/languages.tsv` has each language's name in the settings, its code and its model. `plugin.json` has to say the same,
  which `go test ./src/tinyasr` checks.
- `TINYASR_FILES=<folder with the downloaded files> go test ./src/tinyasr` also recognises `testdata/`. It needs Node.js. The German
  model must not be in that folder.

A new version of tinyasr: change the commit in `build.sh`. New models: change the revision in every `url` of `plugin.json`
with the sizes and the `sha256` that Hugging Face shows for it, and look at the `version` in the `models.json` of
tinyasr, which must not be above the `version()` of its library.
