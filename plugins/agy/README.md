# Antigravity

The models of the Antigravity CLI (`agy`) in your chats, with the sign-in you have there: the connection `agy:sdk`.
agenticc runs its own loop, prompts and tools and asks for your approval as always; `agy` only answers as the model.

**Before.** Install the Antigravity CLI, run `agy` once in a terminal and sign in.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install agy`) and switch it on. You are asked
about the program, its folder `~/.gemini/antigravity-cli`, what agenticc writes for it, and the conversations agenticc
deletes there: only those it opened itself. Then choose `agy:sdk` in the settings or with `/connections agy:sdk`. No restart is needed.

**How agy runs** is a setting of the plugin. "One agy for all chats" is the default. With "An agy for each chat" calls made
at once run at once and tokens are known for each request; but a chat starts about 2 seconds later and takes memory of its
own (some 150 MB; at most 8 idle chats of one model keep it, for an hour), thinking is shown only after each step, and agy's telemetry cannot be switched off. It counts from your next message.

On Linux `agy` has to keep its sign-in in its folder, for a keyring is not reachable. On Windows there is no sandbox for it:
it starts only with `AGENTICC_PROGRAM_UNCONFINED=1`. `AGENTICC_AGY_BINARY` names another `agy`.
