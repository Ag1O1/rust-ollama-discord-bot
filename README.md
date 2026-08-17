# Ollama discord bot

>[!Note]
> Configuration and AI context are not split per server yet

## Usage

- Requires [ollama](https://ollama.com) to be installed

- Env variables:
  - DISCORD_TOKEN

  - SEARXNG_LINK (optional)
    - example: <https://search.domain.com/search?q=%s&format=json>

  - SEARXNG_AUTH_HEADER (if the searxng instance is protected with auth)
    - example: Authorization

  - SEARXNG_AUTH_VALUE (goes with SEARXNG_AUTH_HEADER)
    - example: Bearer abc123

- Configuration options are set in discord via slash commands.

## TODO

- [ ] Improve slash commands
- [ ] Make configuration per server
- [ ] Cleanup AI code
- [ ] Improve or replace readWebsites tool
  - currently fails to read most websites
