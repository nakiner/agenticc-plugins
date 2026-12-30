# Brave search

Lets agenticc's web search ask Brave instead of the built-in search. Needs a Brave API key.

After installing, choose it in Settings, MCP servers, Web search, and enter the key there. Or in `config.json`:

```json
{"web_search": {"provider": "brave", "plugin": "web-search-brave"}}
```

The key stays in the keychain of the computer. agenticc adds it to the request; the plugin never sees it.
The plugin can reach only `api.search.brave.com`.
