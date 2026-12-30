# Weather

An example of a plugin with a script: a panel, a button under the message field, two commands and two settings. It asks
[open-meteo.com](https://open-meteo.com/), which needs no key.

- `plugin.json` says what the plugin is and which hosts it may reach.
- `main.js` answers events with actions.

To try it: Settings, Tools, Library, "Import plugin folder…", choose this folder, and switch the plugin on. Its panel stands
beside Changes. In a chat, `/weather show Rome` draws it for another city and `/weather insert` puts the weather into
your message. The city it begins with is in Settings, Tools, Plugin settings.
