# Claude Code

Your chats through the Claude Code on this computer, with the sign-in it has: the connection `claude:sdk`. agenticc keeps
its own loop, tools, prompts and history; Claude Code only carries the requests.

**Before.** Install Claude Code 2.1.311 or later, run `claude` once in a terminal and sign in with `/login`.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install claude`) and switch it on. You are
asked about the program with its command line, its variables, what the plugin may write to it, and the folder of the
sessions of agenticc's own chats. Then choose `claude:sdk` in the settings or with `/connections claude:sdk`. No restart is
needed.

**Different from the connection built into agenticc.** It does the same, but a script of the plugin (`main.js`) speaks to
Claude Code. The script sees the chats on this connection, never the sign-in, and can reach no network. The plugin can
follow a new Claude Code without a new agenticc. While it is on it takes the place of the built-in connection; switch it
off and that one is back. Chats and profiles stay as they are.

`AGENTICC_CLAUDE_BINARY` names another `claude`, `AGENTICC_CLAUDE_TRACE` a file for a line about each process that is started.
