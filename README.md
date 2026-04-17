# memctl

**memctl** is a command-line tool for [Pryon](https://www.pryon.com) knowledge collections and ingestion. It talks to the same Knowledge REST API as the admin UI, so you can create collections, add sources, watch ingestion, and activate domains from the terminal or in automation.

- **Interactive use:** run `memctl tui` for a terminal UI built with [rivo/tview](https://github.com/rivo/tview).
- **Automation:** every workflow is available non-interactively with flags; use `-o json` (or `output: json` in config) for machine-readable output.

## Documentation

| Document | Contents |
|----------|----------|
| [docs/usage.md](docs/usage.md) | Installation assumptions, configuration, authentication, and command reference |
| [docs/build.md](docs/build.md) | Building from source, tests, lint, and release-style binaries |
| [docs/design.md](docs/design.md) | Architecture, API surface, domain model, TUI design, and phased delivery |
| [docs/requirements.md](docs/requirements.md) | Product requirements for the ingestion CLI |
| [docs/knowledge-collections-and-ingestion.md](docs/knowledge-collections-and-ingestion.md) | How the admin UI maps to the Knowledge API (context for parity with memctl) |

User-defined metadata (org fields, tagging, manifests): see **User-defined metadata** in [docs/usage.md](docs/usage.md).

## Quick start

1. **Install or build** — see [docs/build.md](docs/build.md).

2. **Configure** the Pryon API base URL and organization (file or environment):

   ```bash
   memctl config init ~/.config/memctl/config.yaml
   # Edit the file: set api_url (or top-level api_url) and org_id (or auth.org_id)
   ```

3. **Sign in** (browser PKCE by default):

   ```bash
   memctl --api-url https://your-host.example.com --org-id your-org auth login \
     --client-id your-oauth-client-id
   ```

4. **Create a collection** with at least one source URL:

   ```bash
   memctl collections create --name "My KB" \
     --source https://docs.example.com \
     --code-name Ge
   ```

   By default the command waits for ingestion to finish and activates the new domain when successful. Use `--no-activate` or `--watch` to change that behavior; see [docs/usage.md](docs/usage.md).

5. **Optional:** run the full interactive experience:

   ```bash
   memctl tui
   ```

## Module

```text
bitbucket.org/pryoninc/memctl
```

## License

See repository or team policy for license terms.
