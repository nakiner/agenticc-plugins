# Exa search

Lets agenticc's web search ask Exa instead of the built-in search. Needs an Exa API key.

After installing, choose it in Settings, MCP servers, Web search, and enter the key there. Or in `config.json`:

```json
{"web_search": {"provider": "exa", "plugin": "web-search-exa"}}
```

The key stays in the keychain of the computer. agenticc adds it to the request; the plugin never sees it.
The plugin can reach only `api.exa.ai`.
