# ChatGPT plan

The models of your ChatGPT plan, as two connections. The plugin has no code: agenticc does all of it, and the plugin says
where the models are and how you sign in.

- `openai:oauth` has a login of its own.
- `openai:borrowed` uses the login that the Codex CLI keeps in `~/.codex/auth.json`, renews it and writes it back there. This
  is unofficial and may stop working.

**Before.** You need a ChatGPT plan. For `openai:borrowed` install the Codex CLI and sign in there with your ChatGPT account;
an API key in its file is not used.

**Switch it on.** Install the plugin (Settings, Plugins, or `agenticc plugin install openai`) and switch it on. You are asked
about the addresses, the login and what is sent. For `openai:oauth` choose "Sign in" in the plugin's settings, or run
`agenticc auth login openai`. Then choose one of the two in the settings or with `/connections openai:oauth`.

**Different from the connections built into agenticc.** While the plugin is on it takes the place of both; switch it off and
they are back. `openai:oauth` does not know the login you gave agenticc before: sign in once more. The plugin has two
switches, **Daybreak Blue**, one for each connection and off at first. They ask for OpenAI's Trusted Access for Cyber, and
are there only if your account has it for the chosen model. OpenAI decides at each request, and the chat says what it
applied. A refused request is not sent again without it.

The plugin is not tried with the live service.
