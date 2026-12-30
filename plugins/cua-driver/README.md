# Cua Driver

Adds an MCP server, `cua-driver mcp`, and a skill, `cua-driver:computer-use`. It has no code of its own: agenticc runs the program and loads the skill from `plugin.json`.

The program comes from the Cua Driver project page. Install it, then allow it to record the screen and control the computer. On macOS, the screen rights go to the Cua Driver app, not to agenticc. On Linux, the program's screen and input limits apply; it gets `DISPLAY`, `WAYLAND_DISPLAY` and `XAUTHORITY` of your environment, if they are set, to find the screen.

- `plugin.json` names the MCP server, the variables it gets and the skill.
- `skills/computer-use/SKILL.md` teaches the model how to use the server in general.
- The plugin has no actions, panels or settings.

The plugin is not tried with the live program.
