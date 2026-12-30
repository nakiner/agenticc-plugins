# Antigravity

The models of the Antigravity CLI (`agy`) in your chats, with the sign-in you have there: the connection `agy:sdk`.
agenticc runs its own loop, prompts and tools and asks for your approval as always; `agy` only answers as the model.

**Before.** Install the Antigravity CLI, run `agy` once in a terminal and sign in.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install agy`) and switch it on. You are asked
about the program, its folder `~/.gemini/antigravity-cli`, and the conversations agenticc deletes there: only those it
opened itself. Then choose `agy:sdk` in the settings or with `/connections agy:sdk`. No restart is needed.

**Different from the connection built into agenticc.** It works the same, from the same description. The plugin can follow
a new version of `agy` without a new agenticc. While it is on it takes the place of the built-in connection; switch it off
and that one is back. Chats and profiles stay as they are.

On Linux `agy` has to keep its sign-in in its folder, for a keyring is not reachable. On Windows there is no sandbox for it:
it starts only with `AGENTICC_ACP_UNCONFINED=1`. `AGENTICC_AGY_BINARY` names another `agy`.
