# MCP server

If an AI assistant already helps you with the code, it can look after the environment too: see whether the containers run, read a log, change the PHP
version, import a dump. `madock mcp` gives it madock's commands as tools, over [MCP](https://modelcontextprotocol.io), the protocol Claude Code, Cursor,
VS Code and others share. You need a madock project that already starts and one of those assistants.

The assistant then acts with your rights, and some tools change data: `madock_db_import` and `madock_db_execute` write to the project's database. Keep the
assistant's own confirmation switched on for those.

## Setup

### Claude Code

For every project on the machine:

```bash
claude mcp add --scope user madock -- madock mcp
```

For one project, shared with the team, put this in `.mcp.json` in the project's root:

```json
{
  "mcpServers": {
    "madock": {
      "command": "madock",
      "args": ["mcp"]
    }
  }
}
```

### Cursor

Add to `.cursor/mcp.json` in your project:

```json
{
  "mcpServers": {
    "madock": {
      "command": "madock",
      "args": ["mcp"]
    }
  }
}
```

### VS Code (GitHub Copilot)

Add to `.vscode/mcp.json` in your project:

```json
{
  "servers": {
    "madock": {
      "command": "madock",
      "args": ["mcp"]
    }
  }
}
```

### Other MCP clients

Any MCP-compatible client can connect using stdio transport:

```
madock mcp
```

## Available Tools

### Informational (read-only)

| Tool | Description |
|------|-------------|
| `madock_status` | Container status (JSON) |
| `madock_config_list` | Project configuration (JSON) |
| `madock_db_info` | Database connection info (JSON) |
| `madock_service_list` | Available services and their status (JSON) |
| `madock_scope_list` | Configuration scopes (JSON) |
| `madock_info_ports` | Exposed port mappings (JSON) |
| `madock_logs` | Container logs (optional: by service) |
| `madock_help` | Command help |

### Configuration

| Tool | Description |
|------|-------------|
| `madock_config_set` | Set a configuration option (key + value) |
| `madock_service_enable` | Enable a service (redis, elasticsearch, etc.) |
| `madock_service_disable` | Disable a service |

### Container Lifecycle

| Tool | Description |
|------|-------------|
| `madock_start` | Start containers |
| `madock_stop` | Stop containers |
| `madock_restart` | Restart containers |
| `madock_rebuild` | Rebuild containers (after config changes) |

These four run in [quiet mode](quiet_mode.md), so Docker's build and container output does not reach the agent's context. A failed step comes back with its error on stderr — the whole output when it is short, its end when it is long — and the path of a file holding the rest when there is a rest. The error is what the agent acts on, so it is never only behind a path: reading a file is one more tool call, which costs more than the error does.

### Development

| Tool | Description |
|------|-------------|
| `madock_composer` | Run Composer commands |
| `madock_magento` | Run Magento CLI commands |
| `madock_n98` | Run n98-magerun commands (Magento 2) |
| `madock_cloud` | Run Magento Cloud CLI commands (Magento 2) |
| `madock_wp` | Run WP-CLI commands (WooCommerce) |
| `madock_shopware` | Run Shopware `bin/console` commands |
| `madock_shopware_bin` | Run a script from Shopware's `bin/` |
| `madock_shopify` | Run a command in the project root (Shopify) |
| `madock_shopify_web` | Run a command in `web/` (Shopify) |
| `madock_shopify_web_frontend` | Run a command in `web/frontend/` (Shopify) |
| `madock_prestashop` | Run PrestaShop `bin/console` commands |
| `madock_flush_cache` | Flush all caches |
| `madock_cron_enable` | Enable cron |
| `madock_cron_disable` | Disable cron |
| `madock_debug_enable` | Enable Xdebug |
| `madock_debug_disable` | Disable Xdebug |
| `madock_ssl_rebuild` | Rebuild SSL certificates |

### Database

| Tool | Description |
|------|-------------|
| `madock_db_import` | Import database dump |
| `madock_db_export` | Export database |
| `madock_db_execute` | Execute SQL query |

### Scopes (Multi-site)

| Tool | Description |
|------|-------------|
| `madock_scope_add` | Add a new scope |
| `madock_scope_set` | Set active scope |

### Remote Sync

| Tool | Description |
|------|-------------|
| `madock_remote_sync_db` | Sync database from remote server |
| `madock_remote_sync_media` | Sync media files from remote server |

## Resources

The MCP server also exposes a resource `madock://docs/llms.txt` with a short overview of madock: its commands, main settings and platforms. It is read from the file `llms.txt` next to the madock binary, so an assistant gets it only when that file is there; the tools above work without it.

## Usage Examples

Once configured, you can ask your AI assistant things like:

- "What's the status of my containers?"
- "Switch PHP version to 8.3"
- "Enable Elasticsearch and rebuild"
- "Import the database from dump.sql.gz"
- "Run magento setup:upgrade"
- "Show me the nginx logs"
- "Sync the database from production"
- "Add a new scope for the B2B store"

---

**Back:** [Quiet mode](quiet_mode.md) · **Next:** [AI assistants in a project](ai_assistants.md)

**Related:** [JSON output](json_output.md) · [Commands](commands.md) · [Snapshots](snapshot.md) · [All pages](README.md)
