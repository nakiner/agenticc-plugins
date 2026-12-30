# Muse Code

Adds one ACP connection, `muse-code_muse:acp`, for Muse Code. It has no code of its own: agenticc writes the connection from `plugin.json`, and the person signs in with `agenticc auth login muse-code_muse:acp`.

The connection uses `muse acp` with `MUSE_EXPERIMENTAL_ACP=on`. That ACP mode is experimental; treat anything it does as experimental too.

- `plugin.json` says which program to run and which environment to pass.
- `muse-code_muse:acp` is the connection name agenticc writes for this plugin.
- The plugin has no actions, panels or settings.

 Install Muse Code first, then sign in with the command above. The plugin is not tried with the live program.
