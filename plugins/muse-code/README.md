# Muse Code

Muse Code in your chats, with its own loop and tools: the connection `muse-code_muse:acp`. Before Muse Code runs one of its
tools, agenticc asks you.

**Before.** Install Muse Code. The sign-in comes after the plugin is on, for Muse Code keeps this one apart from your own.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install muse-code`) and switch it on. You are
asked about the program and its variables. Then sign in with `agenticc auth login muse-code_muse:acp` and choose
`muse-code_muse:acp` in the settings or with `/connections muse-code_muse:acp`.

agenticc has no connection to Muse Code built in. The ACP mode of Muse Code is experimental; the plugin switches it on with
`MUSE_EXPERIMENTAL_ACP=on`. On Windows there is no sandbox for the program: it starts only with `AGENTICC_ACP_UNCONFINED=1`.

The plugin is not tried with the live program.
