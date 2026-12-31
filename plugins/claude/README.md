# Claude Code

Your chats through the Claude Code on this computer, with the sign-in it has: the connection `claude:sdk`. agenticc keeps
its own loop, tools, prompts and history; Claude Code only carries the requests.

**Before.** Install Claude Code 2.1.311 or later, run `claude` once in a terminal and sign in with `/login`.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install claude`) and switch it on. You are
asked about the program with its command line, its variables, what the plugin may write to it, and the folder of the
sessions of agenticc's own chats. Then choose `claude:sdk` in the settings or with `/connections claude:sdk`. No restart is
needed.

A script of the plugin (`main.js`) speaks to Claude Code. It sees the chats on this connection, never the sign-in, and can
reach no network.

`AGENTICC_CLAUDE_BINARY` names another `claude`, `AGENTICC_CLAUDE_TRACE` a file for a line about each process that is started.
