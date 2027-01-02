# Muse Code

The models of Muse Code in your chats, with the sign-in you have there: the connection `muse:sdk`. agenticc runs its own
loop, prompts and tools and asks for your approval as always; Muse only answers as the model.

**Before.** Install Muse Code, run `muse` once in a terminal and sign in.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install muse`) and switch it on. You are asked
about the program, its folders `~/.config/muse` and `~/.local/share/muse`, and on a Mac the keychain, where Muse keeps its sign-in. Then choose `muse:sdk` in the settings or with
`/connections muse:sdk`. No restart is needed.

**How Muse runs** is a setting of the plugin. "A Muse for each message" is the default: you choose the model, for example
`muse-ember-1.1`, and the effort, tokens are known for each message, and nothing runs between two messages. agenticc's instructions then
go to Muse in an argument, which other programs on the computer may be able to read, and which has room for 28,000 bytes. "One Muse for
all chats" keeps one Muse running: it uses the model and the effort that Muse itself is set to, and tells no tokens.

Muse keeps the conversations in its own history, and agenticc does not delete them there. About 4,000 tokens of Muse's own
reminders go with each request. On Windows there is no sandbox for it: it starts only with `AGENTICC_PROGRAM_UNCONFINED=1`.
`AGENTICC_MUSE_BINARY` names another `muse`.
