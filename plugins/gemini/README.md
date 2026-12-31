# Gemini CLI

The Gemini CLI on this computer in your chats, with its own loop and tools: the connection `gemini:acp`. Before the Gemini
CLI runs one of its tools, agenticc asks you; a file it reads or writes and a command it runs through agenticc is a call of
agenticc's own. The plugin has no code.

**Before.** Install the Gemini CLI. The sign-in comes after the plugin is on, for agenticc keeps this one apart from your own
and neither reads nor changes yours.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install gemini`) and switch it on. You are asked
about the program and its variable. Then sign in with `agenticc auth login gemini:acp`, which prints the link to open, and
choose `gemini:acp` in the settings or with `/connections gemini:acp`. No restart is needed.

The models are the ones the Gemini CLI offers; `default` leaves the choice to it. A repository can have settings for it
(`.gemini/settings.json`) that start MCP servers and hooks: use the connection in repositories you trust.

This is not the Gemini API: `gemini:key`, `gemini:env` and `gemini:oauth` are built in and need no plugin.

**Before 0.9.7** the connection was built in and kept its sign-in in the folder `acp/gemini-cli/` of agenticc's home. That one
is not used any more: sign in once more and delete it. `AGENTICC_GEMINI_BINARY` names another `gemini`. On Windows there is no
sandbox for the program: it starts only with `AGENTICC_PROGRAM_UNCONFINED=1`.
