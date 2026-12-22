# JSON output

Text is for people. A script that reads it breaks with the first reworded line. The commands on this page answer with one JSON document instead, and their
fields stay.

## Usage

Add `--json` or `-j` flag to supported commands:

```bash
madock status --json
madock config:list -j
```

## Response Format

All JSON responses follow a consistent structure:

**Success:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error:**
```json
{
  "success": false,
  "error": "Error message"
}
```

## Supported Commands

### status

Shows container states, proxy status, and tools status. A stopped service is listed only when it is a worker; `--all` lists every one, with how it ended, and the proxy's too.

```bash
madock status --json
madock status --all --json
```

**Response** of `--all`:
```json
{
  "success": true,
  "data": {
    "services": [
      {"name": "php-container", "service": "php", "state": "running", "running": true},
      {"name": "nginx-container", "service": "nginx", "state": "running", "running": true},
      {"name": "db-container", "service": "db", "state": "exited", "running": false, "exit_code": 1}
    ],
    "proxy": [
      {"name": "proxy-container", "service": "nginx", "state": "running", "running": true}
    ],
    "tools": {
      "cron_enabled": false,
      "cron_running": false,
      "cron_jobs": -1,
      "cron_jobs_known": false,
      "debugger_enabled": true
    }
  }
}
```

`cron_enabled` is what the configuration asks for and `cron_running` is what the container has; they can disagree. `cron_jobs` counts the entries actually installed in the crontab — a running daemon with an empty one is a scheduler that schedules nothing — and is `-1` with `cron_jobs_known: false` when the container could not be asked, which is not the same as none.

### config:list

Shows all project configuration parameters.

```bash
madock config:list --json
```

**Response:**
```json
{
  "success": true,
  "data": {
    "project": "myproject",
    "config": {
      "platform": "magento2",
      "php/version": "8.2",
      "db/version": "10.6",
      "nginx/hosts/base/name": "myproject.test"
    }
  }
}
```

### scope:list

Shows all available scopes with active scope marker.

```bash
madock scope:list --json
```

**Response:**
```json
{
  "success": true,
  "data": {
    "scopes": [
      {"name": "default", "active": true},
      {"name": "staging", "active": false}
    ],
    "active": "default"
  }
}
```

### service:list

Shows all services with their enabled/disabled status.

```bash
madock service:list --json
```

**Response:**
```json
{
  "success": true,
  "data": {
    "services": [
      {"name": "elasticsearch", "enabled": true},
      {"name": "redis", "enabled": true},
      {"name": "rabbitmq", "enabled": false},
      {"name": "xdebug", "enabled": false}
    ]
  }
}
```

### db:info

Shows database connection details.

```bash
madock db:info --json
```

**Response:**
```json
{
  "success": true,
  "data": {
    "databases": [
      {
        "name": "First DB",
        "host": "db",
        "database": "magento",
        "user": "magento",
        "password": "magento",
        "root_password": "root",
        "remote_host": "localhost",
        "remote_port": 33060
      },
      {
        "name": "Second DB",
        "host": "db2",
        "database": "magento",
        "user": "magento",
        "password": "magento",
        "root_password": "root",
        "remote_host": "localhost",
        "remote_port": 33061
      }
    ]
  }
}
```

### db:export

Exports the database and returns the path of the created dump file. The dump is produced inside the database container, so no PHP or database client is required on the host.

```bash
madock db:export --json
```

**Response:**
```json
{
  "success": true,
  "data": {
    "file": "/path/to/madock/projects/myproject/backup/db/local_2026-06-12_13-38-56.sql.gz"
  }
}
```

### db:execute

The rows of the query, as an array of objects keyed by column, in `data`.
MySQL, MariaDB and PostgreSQL; MongoDB refuses `--json`.

```bash
madock db:execute --json "SELECT entity_id, sku FROM catalog_product_entity LIMIT 2"
```

```json
{"success": true, "data": [{"entity_id":"1","sku":"24-MB01"},{"entity_id":"2","sku":"24-MB04"}]}
```

A query that fails answers `{"success": false, "error": "…"}` with the
client's own message on stderr. Until 4.5.17 the answer was the bare array.

### system:df

What fills the Docker disk, by kind and by project. Read-only.

```bash
madock system:df --json
```

```json
{
  "success": true,
  "data": {
    "images": {"count": 581, "bytes": 50510552075, "reclaimable_bytes": 38457009953},
    "volumes": {"count": 178, "bytes": 15968258935, "reclaimable_bytes": 438701176},
    "build_cache": {"count": 2503, "bytes": 60040000000, "reclaimable_bytes": 60040000000},
    "dangling_images": {"count": 410, "bytes": 34440000000, "reclaimable_bytes": 33100000000},
    "projects": [
      {"project": "shop", "registered": true, "images": 4, "image_bytes": 1150000000, "volumes": 2, "volume_bytes": 328000000}
    ]
  }
}
```

Image sizes are unique sizes: a layer shared between images is counted once.
`reclaimable_bytes` is what no container uses — for volumes that is data, not
cache.

Freeing the space is left to an extension; madock itself only reports.

### memory

A container's memory from its cgroup v2 files, read inside the container. In a
project with no service named, every running service; `--container <name>`
reads any container, inside a project or not.

```bash
madock memory --json
madock memory opensearch --watch --interval=500 --duration=30 --json
```

```json
{"success": true, "data": {"containers": [
  {"service": "db", "container": "madock_shop-db-1", "current_bytes": 78745600,
   "peak_bytes": 128999424, "limit_bytes": null, "oom_kills": 0}
]}}
```

`peak_bytes` is `memory.peak`: the highest the kernel charged since the
container started — exact, not sampled. `null` on a kernel that does not keep
it (older than 5.19). `limit_bytes` `null` is no limit, not zero. A container
that could not be read has `error` instead of figures, and the command exits 1.

With `--watch` the answer is one container's samples and a summary:

```json
{"success": true, "data": {
  "container": "madock_shop-opensearch-1", "interval_ms": 500, "limit_bytes": 4294967296,
  "samples": [{"at": "2026-12-14T13:20:13.97+02:00", "current_bytes": 79785984, "peak_bytes": 128999424, "oom_kills": 0}],
  "summary": {"samples": 61, "highest_sampled_bytes": 80437248,
    "peak_at_start_bytes": 128999424, "peak_at_end_bytes": 318767104,
    "new_peak_in_window": true,
    "oom_kills_at_start": 0, "oom_kills_at_end": 1, "oom_kills_in_window": 1}}}
```

`new_peak_in_window` true means the container reached `peak_at_end_bytes`
during the window, whether or not a sample landed on it: a spike shorter than
the interval is missing from `samples` and present here.

### matrix

The compatibility matrix compiled into the binary. Runs outside a project.
`--platform <name>` keeps one platform; `common` is always there. The shape and
how to evaluate it are in [version_matrix.md](version_matrix.md#reading-it-from-outside-madock).

```bash
madock matrix --json --platform magento2
```

```json
{
  "success": true,
  "data": {
    "platforms": [
      {
        "name": "magento2",
        "tools": [
          {"name": "php", "rules": [{"from": "2.4.9", "value": "8.5"}], "default": null}
        ],
        "presets": [{"version": "2.4.9", "name": "Magento 2.4.9 (Latest)", "description": "Latest stable with PHP 8.5, OpenSearch 3.0.0, …"}],
        "budgets": {}
      }
    ],
    "common": {"tools": [ … ], "offers": [{"name": "php", "versions": ["8.5", "8.4"]}]}
  }
}
```

### Commands that do work: snapshot:create, snapshot:restore, project:clone

These copy volumes, stop and start containers and untar into helpers, and
every step prints as it goes — so do the docker and tar processes they start.
With `--json` that progress goes to **stderr**, and stdout carries exactly one
document, written at the end.

If the process is ended from inside a helper before the command can answer,
stdout is **empty** and the exit status is non-zero; the reason is on stderr.
An empty stdout is never a success.

The same holds for every `--json` command when madock refuses before the
command is reached — run from inside an already registered project, or on a
project that requires a newer madock: the refusal goes to stderr, stdout stays
empty, the exit status is 1.

```bash
madock snapshot:create --name=before-upgrade --json
```

```json
{
  "success": true,
  "data": {
    "name": "snapshot-before-upgrade-2026-10-15-12-00-00",
    "path": "/path/to/madock/projects/myproject/backup/snapshot/snapshot-before-upgrade-2026-10-15-12-00-00",
    "files": ["db.tar.gz", "files.tar.gz"],
    "size_bytes": 104857600
  }
}
```

The shapes below are what `data` holds; every one of them arrives inside the
`{"success": …, "data": …}` envelope.

`snapshot:list --json` answers `{"snapshots": [ … ]}` with the same object for
each, oldest first. `snapshot:restore --json` requires `--name`, because without
it the snapshot is chosen at a prompt, and answers `{"name": "…"}`.
`project:clone --json` answers `{"name": "…", "path": "…", "hosts": ["…"]}`:

```json
{
  "success": true,
  "data": {"name": "shop-update", "path": "/path/to/shop-update", "hosts": ["shop-update.test"]}
}
```

A clone that fails answers `{"success": false, "error": "…"}` with docker's own
words in the error, and takes what it had made with it: the project directory,
its runtime, its containers, volumes and networks, and the directory beside the
source when the clone created it.

`mail:list --json` answers one page of Mailpit, newest first. `total` is every
message it holds, `matched` those `--search` matched (`total` without one), and
every list is `[]` rather than `null`:

```json
{
  "success": true,
  "data": {
    "total": 370, "matched": 96, "start": 0,
    "messages": [
      {"id": "0P5pp7RtFLIseV0JoHSOmE", "created": "2026-12-14T09:44:03.606Z",
       "from": "Sales <sales@example.com>", "to": ["John Smith <john@example.com>"], "cc": [],
       "subject": "Your order confirmation", "size": 22759, "attachments": 0, "read": false,
       "snippet": "John Smith, Thank you for your order…"}
    ]
  }
}
```

`mail:show <id> --json` answers `{"id", "message_id", "date", "from", "to", "cc",
"bcc", "reply_to", "subject", "size", "text", "html", "attachments"}`, both bodies
whole; each attachment, inline parts included, is `{"file_name", "content_type",
"size"}`. It refuses `--html` and `--raw`. An ID Mailpit does not hold, Mailpit
disabled or not answering: `{"success": false, "error": "…"}`, exit 1.

### proxy:reload

Regenerates the shared proxy's configuration and reloads nginx in place; the
nginx output goes to stderr. Success:

```json
{"success": true, "data": {"reloaded": true, "project": "shop"}}
```

`project` is the project the render ran on behalf of. A failure exits 1 and
says which failure it was in `data.reason`:

```json
{"success": false, "error": "No project is running, so the proxy has nothing to serve and was not reloaded", "data": {"reloaded": false, "reason": "no_project_running"}}
```

| `reason` | Meaning |
|---|---|
| `no_project_running` | Run outside a project with no project running: there is nothing to render on behalf of. On a fresh server this means "nothing to apply yet" |
| `proxy_disabled` | Run in a project whose proxy is off (`proxy/enabled`) |
| `proxy_not_running` | The proxy container is down; `madock proxy:start` |
| `reload_refused` | nginx rejected the new configuration and keeps serving the previous one |

Branch on `reason`, never on `error`: the reasons are never renamed and a new
failure gets a new value, while the sentence is written for people and may
change.

```bash
madock proxy:reload --json | jq -r '.data.reason // "reloaded"'
```

### project:list — no envelope

`project:list --json` is the one exception: it prints a bare array, one object
per project, without `success` and `data`. It predates the envelope and scripts
read it as it is.

```bash
madock project:list --json | jq -r '.[].name'
```

## Exit codes

**Zero means the question was answered, not that the answer was cheerful.** `status` on a project whose containers are all stopped — or that was never started — prints what it found and exits 0: "nothing is running" is a true answer to "what is running", and a script that treats it as a failure cannot tell a stopped project from a broken one.

A non-zero exit means the question could not be answered. `status` ends non-zero when docker itself cannot be asked, and says which command failed and what it printed.

Read the state from the payload rather than from the exit code:

```bash
madock status --all --json | jq -e '.data.services | length > 0 and all(.[]; .running or .exit_code == 0)'
```

`--all`, or a dead database is simply not in the list and this passes. A service that ended with status 0 is a one-shot, the same line `start` draws.

`cron_jobs` follows the same rule in the other direction: it is `-1`, with `cron_jobs_known` false, when the crontab could not be read. Zero jobs and unknown jobs are different answers, and only one of them is a problem you can act on.

## Examples

### Get database password with jq

```bash
madock db:info --json | jq -r '.data.databases[0].password'
```

### Check if container is running

```bash
madock status --json | jq -r '.data.services[] | select(.service == "php") | .running'
```

### Get PHP version from config

```bash
madock config:list --json | jq -r '.data.config["php/version"]'
```

### List enabled services

```bash
madock service:list --json | jq -r '.data.services[] | select(.enabled == true) | .name'
```

---

**Back:** [Environment variables](env.md) · **Next:** [Quiet mode](quiet_mode.md)

**Related:** [Commands](commands.md) · [MCP server](mcp.md) · [All pages](README.md)
