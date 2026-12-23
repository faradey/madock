# Commands

Every command of madock, by what it is for. The names, the one-line descriptions and the options are
the ones the binary prints, so this page and `madock help` say the same thing.

```bash
madock help                 # the list
madock <command> --help     # one command: what it does and its options. It does not run it
```

`--help` never runs a command, with one exception that is deliberate: the commands that hand their
arguments to another program — `composer`, `magento`, `cli`, `node`, `wp` and the other platform CLIs —
pass `--help` to that program too, so `madock composer --help` is Composer's help.

## Options most commands share

| Option | What it does |
|---|---|
| `--json`, `-j` | Answer with one JSON document on stdout instead of text. Works only where the description below says "Supports --json". `--help` lists the flag for the other commands too, and they **refuse** it rather than print something a parser would choke on. See [JSON output](json_output.md) |
| `--quiet`, `-q` | On the commands that build or start containers: hold back Docker's own output; a failed step still prints its error. `output/quiet` makes it the default. See [Quiet mode](quiet_mode.md) |
| `--verbose` | The opposite, for when `output/quiet` is `true` |
| `--help` | Explain the command and exit. Type it in full: a few commands do not know `-h` and simply run, `madock install -h` among them, and on `setup:env` it means `--host` |

A command that acts on a project refuses to run outside one and says so. These run anywhere: `setup`,
`project:list`, `project:clone`, `project:hosts`, `project:remove`, `project:orphans`, `system:df`, `proxy:reload`, `proxy:logs`, `mail:list`, `mail:show`, `version`,
`help`, `matrix`, `mcp`, `template:convert`, `memory --container` and `config:set --global`.

## Index

- [Project lifecycle](#project-lifecycle): `setup`, `setup:env`, `start`, `stop`, `restart`, `rebuild`, `status`, `info`, `info:ports`, `install`, `open`, `prune`, `system:df`, `version`, `help`, `matrix`
- [Projects on this machine](#projects-on-this-machine): `project:list`, `project:clone`, `project:hosts`, `project:remove`, `project:orphans`, `compress`, `uncompress`
- [Services](#services): `service:list`, `service:enable`, `service:disable`, `service:restart`
- [Inside the containers](#inside-the-containers): `bash`, `cli`, `logs`, `memory`, `composer`, `node`, `c:f`
- [Database](#database): `db:info`, `db:execute`, `db:export`, `db:import`, `remote:sync:db`, `remote:sync:media`, `remote:sync:file`
- [Configuration](#configuration): `config:list`, `config:set`, `config:unset`, `config:cache:clean`, `scope:list`, `scope:add`, `scope:set`, `template:convert`
- [Cron and debugging](#cron-and-debugging): `cron:enable`, `cron:disable`, `cron:status`, `debug:enable`, `debug:disable`, `debug:profile:enable`, `debug:profile:disable`
- [Snapshots](#snapshots): `snapshot:create`, `snapshot:list`, `snapshot:restore`, `snapshot:remove`
- [The shared proxy](#the-shared-proxy): `proxy:start`, `proxy:stop`, `proxy:restart`, `proxy:reload`, `proxy:rebuild`, `proxy:logs`, `proxy:prune`, `ssl:rebuild`
- [Mail](#mail): `mail:list`, `mail:show`
- [Magento](#magento): `magento`, `n98`, `magento-cloud`, `mftf`, `mftf:init`, `patch:create`, `diff`
- [Other platforms](#other-platforms): `shopware`, `shopware:bin`, `shopware:cli`, `shopware:consume`, `shopify`, `shopify:web`, `shopify:web:frontend`, `bigcommerce`, `prestashop`, `wp`, `medusa`, `saleor`, `spree`, `sylius`
- [AI assistants](#ai-assistants): `claude`, `opencode`, `mcp`

## Project lifecycle

Run in the project's directory. `setup` is what makes a directory a project.

### `setup`

Setup project.

```
madock setup [--json] [--quiet] [--verbose] [--download] [--install] [--sample-data] [--yes] [--platform PLATFORM] [--platform-edition PLATFORM-EDITION] [--platform-version PLATFORM-VERSION] [--preset PRESET] [--allow-advisory ALLOW-ADVISORY] [--language LANGUAGE] [--php PHP] [--python PYTHON] [--ruby RUBY] [--go GO] [--db DB] [--db-type DB-TYPE] [--composer COMPOSER] [--search-engine SEARCH-ENGINE] [--search-engine-version SEARCH-ENGINE-VERSION] [--redis REDIS] [--valkey VALKEY] [--rabbitmq RABBITMQ] [--hosts HOSTS] [--nodejs NODEJS] [--yarn YARN]
```

| Option | What it is |
|---|---|
| `--download, -d` | Download code from repository |
| `--install, -i` | Install service (Magento, Shopify, Shopware, etc.) |
| `--sample-data, -s` | Sample data |
| `--yes, -y` | Skip confirmation prompts |
| `--platform PLATFORM` | Platform |
| `--platform-edition PLATFORM-EDITION` | Platform edition |
| `--platform-version PLATFORM-VERSION` | Platform version |
| `--preset PRESET` | Use a preset of the platform, by its version or its name (e.g. '2.4.8', 'lts'); 'madock matrix --platform &lt;platform&gt;' lists them. A preset that matches none is refused |
| `--allow-advisory ALLOW-ADVISORY` | Magento download only: security advisory ids Composer may install past for this project, comma-separated (e.g. PKSA-w9tt-7782-78jx). Written into the project's composer.json as audit.ignore. Never all advisories |
| `--language LANGUAGE, -l LANGUAGE` | Primary language (php, nodejs, python, golang, ruby, none) |
| `--php PHP` | PHP version |
| `--python PYTHON` | Python version (custom platform, language python) |
| `--ruby RUBY` | Ruby version (custom platform, language ruby) |
| `--go GO` | Go version (custom platform, language golang) |
| `--db DB` | DB version |
| `--db-type DB-TYPE` | DB engine: mariadb, mysql, postgresql, mongodb |
| `--composer COMPOSER` | Composer version |
| `--search-engine SEARCH-ENGINE` | Search Engine |
| `--search-engine-version SEARCH-ENGINE-VERSION` | Search Engine Version |
| `--redis REDIS` | Redis version |
| `--valkey VALKEY` | Valkey version |
| `--rabbitmq RABBITMQ` | RabbitMQ version |
| `--hosts HOSTS` | Hosts |
| `--nodejs NODEJS` | Node.js version |
| `--yarn YARN` | Yarn version |

More: [Your first project](first_project.md), [Bring an existing project](deployment-guide.md)

### `setup:env`

Setup environment.

Magento: writes `app/etc/env.php` from the project's configuration, for a project that came without one. Refuses when the file exists; `--force` overwrites it.

```
madock setup:env [--json] [--force] [--host HOST]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |
| `--host HOST, -h HOST` | Host |

### `start`

Start containers.

```
madock start [--json] [--quiet] [--verbose] [--with-chown]
```

| Option | What it is |
|---|---|
| `--with-chown, -c` | With Chown |

More: [workflow.md](workflow.md)

### `stop`

Stop containers.

```
madock stop [--quiet] [--verbose]
```

More: [workflow.md](workflow.md)

### `restart`

Restart containers.

```
madock restart [--json] [--quiet] [--verbose] [--with-chown]
```

| Option | What it is |
|---|---|
| `--with-chown, -c` | With Chown |

More: [workflow.md](workflow.md)

### `rebuild`

Rebuild containers.

`--changed` rebuilds only the services whose definition changed and leaves the rest running.

```
madock rebuild [--json] [--quiet] [--verbose] [--force] [--with-chown] [--changed] [--no-cache]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |
| `--with-chown, -c` | With Chown |
| `--changed` | Only the services whose definition or files changed; nginx reloads for a vhost edit. Everything else is left running |
| `--no-cache` | Build every image anew, base images pulled again, before anything is stopped. For a security fix in a package an image installs |

More: [config.md](config.md#configuration-commands)

### `status`

Show container status. --all lists stopped services too. Supports --json (-j) output.

```
madock status [--json] [--all]
```

| Option | What it is |
|---|---|
| `--all` | List stopped services too, with how they ended, and the proxy's |

More: [json_output.md](json_output.md)

### `info`

Show project info. Supports --format=text\|json\|md\|xml and --json (-j) output.

```
madock info [--json] [--show-secrets] [--format FORMAT]
```

| Option | What it is |
|---|---|
| `--show-secrets` | Print secret values in full where they are withheld by default |
| `--format FORMAT` | Output format: text (default), json, md, xml |

More: [json_output.md](json_output.md)

### `info:ports`

Show project ports. Supports --json (-j) output.

```
madock info:ports [--json]
```

More: [json_output.md](json_output.md)

### `install`

Install the project's platform into its containers. Destructive: on an already installed project this reruns the platform installer over the existing database.

**Destructive on an installed project**: it reruns the platform installer over the existing database. `madock install --help` is safe — it explains and runs nothing.

More: [magento.md](magento.md)

### `open`

Open project in browser.

Opens `https://<first host of the project>` in the default browser; `--service phpmyadmin` opens `https://<host>/phpmyadmin`.

```
madock open [--json] [--service SERVICE]
```

| Option | What it is |
|---|---|
| `--service SERVICE, -s SERVICE` | Service name |

### `prune`

Prune Docker resources.

`docker compose down` for the current project: containers and the network go, volumes and images stay, and `madock start` brings it back. `--with-volumes` also removes the data volumes and the images — the database is gone — and obeys `allow_destructive_commands`.

```
madock prune [--json] [--quiet] [--verbose] [--with-volumes]
```

| Option | What it is |
|---|---|
| `--with-volumes, -v` | With Volumes |

More: [config.md](config.md#settings-that-belong-to-the-installation-not-the-project)

### `system:df`

Show what fills the Docker disk: images, volumes and build cache, in total and per project. Removes nothing. Supports --json (-j) output.

Reads only. For what to do about a full disk see `prune` and `project:orphans`.

### `version`

Alias: `--version`, `-v`.

Show madock version. Supports --json (-j) output.

```
madock version [--json]
```

More: [json_output.md](json_output.md)

### `help`

Show help.

`madock help <command>` and `madock <command> --help` print the same thing, and neither runs the command.

```
madock help [--json] [COMMAND]
```

| Option | What it is |
|---|---|
| `COMMAND` | Command name to show detailed help for |

### `matrix`

Show the compatibility matrix: every rule of every platform, the presets and common.xml. Supports --json (-j) and --platform.

```
madock matrix [--json] [--platform PLATFORM]
```

| Option | What it is |
|---|---|
| `--platform PLATFORM` | Only this platform's file (e.g., magento2). common.xml is printed either way |

More: [version_matrix.md](version_matrix.md)

## Projects on this machine

What is registered on this machine, and what to do with a whole project.

### `project:list`

List registered projects. --running for the ones that are up, --stale for the entries that are not a project of their own. Supports --json (-j) output.

```
madock project:list [--json] [--stale] [--running]
```

| Option | What it is |
|---|---|
| `--stale` | Only the entries that are not a project of their own: source gone, link broken, or path inside another project |
| `--running` | Only the projects that have containers running |

### `project:clone`

Clone project. Supports --json (-j).

```
madock project:clone [--json] [--quiet] [--verbose] --name NAME --domain-suffix DOMAIN-SUFFIX [--from FROM] [--muted] [--no-start] [--path PATH]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Name of the project |
| `--domain-suffix DOMAIN-SUFFIX, -s DOMAIN-SUFFIX` | Suffix appended to each host before the TLD dot, written with an equals sign: -s=-update turns shop.test into shop-update.test. Required to avoid domain collisions with the source project |
| `--from FROM` | Clone from this snapshot of the project instead of from the project as it is now. The project is not stopped or touched. A directory name, or the name given at creation (the newest one carrying it) |
| `--muted` | Make a copy that cannot act as its source: clone/muted is set on it, so cron is off and mail() goes to mailpit, and a persisted RabbitMQ is emptied of the source's messages |
| `--no-start` | Only write the clone's files and restore its data; no container of the clone is created or started. madock start creates and starts them |
| `--path PATH` | Directory to put the clone in, as &lt;path&gt;/&lt;name&gt;, instead of beside the source. Relative to the current directory; ~/ is the home directory; missing directories are created. Refused when &lt;path&gt;/&lt;name&gt; exists and is not empty, or lies inside the source project |

More: [project_clone.md](project_clone.md)

### `project:hosts`

Rename a registered project's host names (--name &lt;project&gt; --set &lt;old&gt;=&lt;new&gt;), refused when another project routes the new name, and apply them to the shared proxy.

```
madock project:hosts --name NAME --set OLD=NEW [--set OLD=NEW ...]
```

Writes the new names into this installation's copy of the project's configuration and renders and reloads the shared proxy in place, certificate included; the other projects stay up. Runs from anywhere. For a copy restored or cloned next to its original with a domain suffix, to take the original's names back once the original is removed.

Refused, with nothing written:
- another project, running or not, routes the new name — the proxy would refuse the duplicate on every project's start;
- the old name comes from the project's own committed `.madock/config.xml`, which wins over this installation's copy — change it there;
- the project has no host by the old name, or would end up with one name twice.

Inside the project's own containers the new names apply on its next start (`madock restart` in the project). Addresses the application stores itself — a Magento base URL, a Shopware sales channel domain — are not changed.

### `project:remove`

Remove project.

Removes the registry entry, the generated runtime, the volumes, the images **and the project directory**. Obeys `allow_destructive_commands`.

```
madock project:remove [--json] [--quiet] [--verbose] [--force] [--name NAME] [--registry-only]
```

| Option | What it is |
|---|---|
| `--force, -f` | Skip interactive confirmations (requires --name) |
| `--name NAME, -n NAME` | Project name to remove (required with --force) |
| `--registry-only` | Remove only what the installation holds for the project — registry entry, runtime, proxy block, ports and containers. Volumes and images stay, and project:orphans lists them. The project directory is never touched (requires --name) |

More: [config.md](config.md#settings-that-belong-to-the-installation-not-the-project)

### `project:orphans`

List docker volumes, networks and images, and projects/&lt;name&gt; directories, left by projects the registry no longer knows; --remove &lt;name&gt; takes one project's docker resources away, its stopped containers first. Supports --json (-j) output.

Lists what removed projects left behind: docker volumes, networks and images, and `projects/<name>` directories of the installation. Removes nothing by itself. `--remove <name>` takes one project's docker resources away (add `--force` to do it rather than be told what it would remove) and obeys `allow_destructive_commands`. Stopped containers this installation made for the project go first, so a project whose run was killed after its registry entry was gone can be cleaned up; a running container, or a stopped one made by another madock installation, refuses the whole removal. Up to 4.7.7 any container under the name refused it. A source that could not be read is reported as `unknown`, with a non-zero exit — never as "nothing left". Under `--json` too since 4.7.12; before that, `--json` exited 0 with `unknown` filled. The text listing also exits non-zero when it finds something; `--json` exits 0 then, and the list is the answer.

### `compress`

Archive the project directory into madock_compressed_project.zip and delete the files it archived. Nothing is deleted unless the archive was written and read back whole.

**Archives the project directory into `madock_compressed_project.zip` and then deletes every other file and directory in it.** It is for putting a project you are not working on away to save disk space; it is not a backup, and the database is not in it. Nothing is deleted unless the archive was written and read back whole: a file that cannot be read, or a full disk, ends the command with the files untouched. The archive keeps file permissions and symbolic links. A project that is already compressed is refused. `uncompress` reverses it. Before 4.7.6 the files were deleted even when the archive had failed, and permissions and links were lost.

### `uncompress`

Restore the project directory from madock_compressed_project.zip and remove the archive.

Restores the project directory from `madock_compressed_project.zip`, with permissions and links, and removes the archive when everything was written. On a failure the archive is kept.

## Services

### `service:list`

List services. Supports --json (-j) output.

```
madock service:list [--json]
```

More: [json_output.md](json_output.md)

### `service:enable`

Enable service.

```
madock service:enable [--json] [--quiet] [--verbose] [--global] [--service-version SERVICE-VERSION] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |
| `--global, -g` | Global |
| `--service-version SERVICE-VERSION` | Service version (for services that support it, e.g. valkey, memcached, artemis, kafka, manticore) |

More: [config.md](config.md)

### `service:disable`

Disable service.

```
madock service:disable [--json] [--quiet] [--verbose] [--global] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |
| `--global, -g` | Global |

More: [config.md](config.md)

### `service:restart`

Restart one service of the project, leaving the others running.

```
madock service:restart [--json] [--quiet] [--verbose] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |

## Inside the containers

Everything after the command name is handed to the program it runs, `--help` included.

### `bash`

Execute bash in container.

```
madock bash [--json] [--service SERVICE] [--user USER] [--shell SHELL]
```

| Option | What it is |
|---|---|
| `--service SERVICE, -s SERVICE` | Service name (php, nginx, db, etc.) |
| `--user USER, -u USER` | User |
| `--shell SHELL` | Shell. Example: bash, sh. Default: bash |

More: [workflow.md](workflow.md)

### `cli`

Execute CLI in container. Optional first argument: --service &lt;name&gt;.

Runs a command in the application container, in the project's working directory: `madock cli ls -la`, `madock cli --service nodejs npm run build`.

More: [workflow.md](workflow.md)

### `logs`

Show container logs.

```
madock logs [--json] [--service SERVICE] [--file] [--tail TAIL] [NAME]
```

| Option | What it is |
|---|---|
| `NAME` | Service name; the same thing --service takes |
| `--service SERVICE, -s SERVICE` | Service name (php, nginx, db, etc.) |
| `--file, -f` | Not available in this edition: the command says so and prints no log. Without it you get the container's own output |
| `--tail TAIL` | Belongs to `--file` |

More: [workflow.md](workflow.md)

### `memory`

Show a container's memory from its cgroup: usage now, the kernel's peak since it started, the limit and OOM kills. --watch samples it over time; --container takes any container. Supports --json (-j).

```
madock memory [--json] [--service SERVICE] [--container CONTAINER] [--watch] [--interval INTERVAL] [--duration DURATION] [NAME]
```

| Option | What it is |
|---|---|
| `NAME` | Service name; the same thing --service takes. Every running service of the project when omitted |
| `--service SERVICE, -s SERVICE` | Service name (php, db, opensearch, nginx, varnish, ...) |
| `--container CONTAINER, -c CONTAINER` | Any running container by its docker name, inside a project or not |
| `--watch, -w` | Sample usage over time instead of once |
| `--interval INTERVAL` | With --watch: milliseconds between samples, at least 100 (default 500) |
| `--duration DURATION` | With --watch: seconds to sample for. Ctrl+C ends it earlier with the summary (default 60) |

The peak is `memory.peak`, which the kernel keeps for every cgroup: the highest
usage it ever charged, so a spike shorter than any sampling interval is in it.
`docker stats` has no peak at all. In `--watch` the summary says whether that
peak rose during the window; it is exact whatever the interval. Reads cgroup v2
only, from inside the container (`sh` and `sleep` are all it needs). With
`--container` it runs anywhere.

### `composer`

Execute composer command.

More: [workflow.md](workflow.md)

### `node`

Execute node command.

### `c:f`

Flush cache.

Magento only: runs `bin/magento cache:flush` and removes the generated static files and code (`pub/static/frontend`, `pub/static/adminhtml`, `var/view_preprocessed/pub`, `generated/code`, `pub/static/deployed_version.txt`). On another platform it says it is not supported.

```
madock c:f [--json] [--user USER]
```

| Option | What it is |
|---|---|
| `--user USER, -u USER` | User |

## Database

### `db:info`

Show database info. Supports --json (-j) output.

```
madock db:info [--json] [--show-secrets]
```

| Option | What it is |
|---|---|
| `--show-secrets` | Print the passwords in full where they are withheld by default |

More: [database.md](database.md)

### `db:execute`

Alias: `db:e`.

Execute SQL query. Supports --json (-j) output on MySQL, MariaDB and PostgreSQL.

```
madock db:execute [--json] [--service SERVICE] [--user USER] QUERY
```

| Option | What it is |
|---|---|
| `QUERY` | SQL query to execute |
| `--service SERVICE, -s SERVICE` | DB service name. For example: db |
| `--user USER, -u USER` | User |

More: [database.md](database.md)

### `db:export`

Export database. Supports --json (-j) output.

```
madock db:export [--json] [--name NAME] [--service SERVICE] [--ignore-table IGNORE-TABLE] [--user USER]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Name of the archive file |
| `--service SERVICE, -s SERVICE` | DB service name. For example: db |
| `--ignore-table IGNORE-TABLE` | Leave this table out of the dump. May be given more than once |
| `--user USER, -u USER` | System user the dump runs as inside the database container |

More: [database.md](database.md)

### `db:import`

Import database.

```
madock db:import [--json] [--force] [--service SERVICE] [--user USER] [--reset-gtid] [--strip-gtid] [FILE]
```

| Option | What it is |
|---|---|
| `FILE` | Path to database file |
| `--force, -f` | Force |
| `--service SERVICE, -s SERVICE` | DB service name. For example: db |
| `--user USER, -u USER` | User |
| `--reset-gtid` | Reset GTID state before import (RESET MASTER / RESET BINARY LOGS AND GTIDS) to avoid GTID_PURGED conflicts |
| `--strip-gtid` | Import without the dump's GTID statements, with no prompt |

More: [database.md](database.md)

### `remote:sync:db`

Sync remote database.

```
madock remote:sync:db [--json] [--name NAME] [--ignore-table IGNORE-TABLE] [--ssh-type SSH-TYPE] [--db-host DB-HOST] [--db-port DB-PORT] [--db-user DB-USER] [--db-password DB-PASSWORD] [--db-name DB-NAME]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Name of the archive file |
| `--ignore-table IGNORE-TABLE, -i IGNORE-TABLE` | Ignore db table |
| `--ssh-type SSH-TYPE, -s SSH-TYPE` | SSH type (dev, stage, prod) |
| `--db-host DB-HOST` | DB Host |
| `--db-port DB-PORT` | DB Port |
| `--db-user DB-USER` | DB User |
| `--db-password DB-PASSWORD` | DB Password |
| `--db-name DB-NAME` | DB Name |

More: [database.md](database.md)

### `remote:sync:media`

Sync remote media.

```
madock remote:sync:media [--json] [--images-only] [--compress] [--ssh-type SSH-TYPE]
```

| Option | What it is |
|---|---|
| `--images-only, -i` | Sync images only |
| `--compress, -c` | Compress images |
| `--ssh-type SSH-TYPE, -s SSH-TYPE` | SSH type (dev, stage, prod) |

More: [media.md](media.md)

### `remote:sync:file`

Sync remote file.

```
madock remote:sync:file [--json] [--path PATH] [--ssh-type SSH-TYPE]
```

| Option | What it is |
|---|---|
| `--path PATH, -p PATH` | Path to file on server (from site root folder) |
| `--ssh-type SSH-TYPE, -s SSH-TYPE` | SSH type (dev, stage, prod) |

More: [ssh_example.md](ssh_example.md)

## Configuration

### `config:list`

List configuration. Supports --json (-j) output.

```
madock config:list [--json] [--origin]
```

| Option | What it is |
|---|---|
| `--origin, -o` | Say which file each value comes from, and what this machine keeps out |

More: [config.md](config.md)

### `config:set`

Set configuration option.

```
madock config:set [--json] [--name NAME] [--value VALUE] [--global]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Parameter name |
| `--value VALUE, -v VALUE` | Parameter value |
| `--global, -g` | Write it to the installation's own config, where the shared proxy and other installation-wide settings are read from |

More: [config.md](config.md)

### `config:unset`

Remove a configuration option, so the value underneath it applies again.

```
madock config:unset [--json] [--name NAME] [--global] [--machine]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Parameter name. May be given more than once |
| `--global, -g` | Also remove it from the installation-wide config (config.xml and projects/config.xml), which every project reads |
| `--machine, -m` | Keep the key out on this machine, even when the project's committed .madock/config.xml sets it (not available in every edition) |

More: [config.md](config.md)

### `config:cache:clean`

Alias: `c:c:c`.

Clean config cache.

More: [config.md](config.md)

### `scope:list`

List scopes. Supports --json (-j) output.

```
madock scope:list [--json]
```

More: [scopes.md](scopes.md)

### `scope:add`

Add scope.

```
madock scope:add [--json] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |

More: [scopes.md](scopes.md)

### `scope:set`

Set active scope.

```
madock scope:set [--json] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |

More: [scopes.md](scopes.md)

### `template:convert`

Rewrite docker template overrides from the old &lt;&lt;&lt;if&gt;&gt;&gt; syntax to text/template.

For projects that keep their own copies of docker templates under `.madock/docker/`: rewrites the old `<<<if>>>` syntax to the `text/template` syntax madock renders now.

```
madock template:convert [--json] [--dry-run] [PATH]
```

| Option | What it is |
|---|---|
| `PATH` | Directory of templates to convert (default: .madock/docker in the current project) |
| `--dry-run` | Report what would change without writing |

More: [customizations.md](customizations.md)

## Cron and debugging

### `cron:enable`

Enable cron.

```
madock cron:enable [--json]
```

More: [cron.md](cron.md)

### `cron:disable`

Disable cron.

```
madock cron:disable [--json]
```

More: [cron.md](cron.md)

### `cron:status`

Report whether cron is running and how many jobs are installed. Supports --json (-j). Exit code: 0 healthy, 1 problem, 2 could not tell.

```
madock cron:status [--json]
```

More: [cron.md](cron.md)

### `debug:enable`

Enable debug mode.

```
madock debug:enable [--json] [--quiet] [--verbose]
```

More: [xdebug_phpstorm.md](xdebug_phpstorm.md)

### `debug:disable`

Disable debug mode.

```
madock debug:disable [--json] [--quiet] [--verbose]
```

More: [xdebug_phpstorm.md](xdebug_phpstorm.md)

### `debug:profile:enable`

Enable profiler.

```
madock debug:profile:enable [--json] [--quiet] [--verbose]
```

More: [xdebug_phpstorm.md](xdebug_phpstorm.md)

### `debug:profile:disable`

Disable profiler.

```
madock debug:profile:disable [--json] [--quiet] [--verbose]
```

More: [xdebug_phpstorm.md](xdebug_phpstorm.md)

## Snapshots

### `snapshot:create`

Create snapshot. Supports --json (-j).

```
madock snapshot:create [--json] [--quiet] [--verbose] [--name NAME]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Name |

More: [snapshot.md](snapshot.md)

### `snapshot:list`

List this project's snapshots, oldest first. Supports --json (-j).

```
madock snapshot:list [--json]
```

More: [snapshot.md](snapshot.md)

### `snapshot:restore`

Restore snapshot. Supports --json (-j), which requires --name.

```
madock snapshot:restore [--json] [--quiet] [--verbose] [--name NAME]
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Snapshot name to restore. Without it, choose from a list |

More: [snapshot.md](snapshot.md)

### `snapshot:remove`

Remove a snapshot, the engine's copy included. Supports --json (-j).

```
madock snapshot:remove [--json] --name NAME
```

| Option | What it is |
|---|---|
| `--name NAME, -n NAME` | Snapshot to remove: its directory name, or the name given at creation (the newest one carrying it) |

More: [snapshot.md](snapshot.md)

## The shared proxy

One proxy serves every project on the machine.

### `proxy:start`

Start proxy.

```
madock proxy:start [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

More: [config.md](config.md#the-shared-proxy)

### `proxy:stop`

Stop proxy.

```
madock proxy:stop [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

### `proxy:restart`

Restart proxy.

```
madock proxy:restart [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

### `proxy:reload`

Regenerate the proxy config and reload it in place, without downtime. Supports --json (-j): data.reloaded, and on failure data.reason (no_project_running, proxy_disabled, proxy_not_running, reload_refused).

```
madock proxy:reload [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

More: [config.md](config.md#the-shared-proxy)

### `proxy:rebuild`

Rebuild proxy.

```
madock proxy:rebuild [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

### `proxy:logs`

Show proxy logs.

```
madock proxy:logs [--json] [--service SERVICE] [--follow] [--tail TAIL]
```

| Option | What it is |
|---|---|
| `--service SERVICE, -s SERVICE` | Proxy service (nginx, mailcatcher). Default nginx |
| `--follow, -f` | Keep streaming new lines |
| `--tail TAIL` | Lines from the end of the log. Default 200, 'all' for everything |

### `proxy:prune`

Prune proxy.

```
madock proxy:prune [--json] [--quiet] [--verbose] [--force]
```

| Option | What it is |
|---|---|
| `--force, -f` | Force |

### `ssl:rebuild`

Rebuild SSL certificates.

## Mail

Every project on the machine sends its mail to one Mailpit, which runs with the proxy and keeps it
(`proxy/mailpit/*`). These read it from the terminal, through the same API its web page uses, at the
address `proxy/mailpit/interface_ip` publishes port 8025 on. Both run anywhere: what they show belongs
to no one project. Reading a message marks it read, as the web page does.

### `mail:list`

List the mail caught by Mailpit, newest first, from every project on this machine. Supports --json (-j).

```
madock mail:list [--json] [--limit LIMIT] [--start START] [--search SEARCH]
```

| Option | What it is |
|---|---|
| `--limit LIMIT, -n LIMIT` | How many messages, newest first. Default 20 |
| `--start START` | Skip this many of the newest messages |
| `--search SEARCH, -s SEARCH` | Mailpit search, e.g. 'to:someone@example.com subject:"order"' |

### `mail:show`

Show one message caught by Mailpit: headers and text body, or --html, or --raw. Supports --json (-j).
A message with no text part prints its HTML, and says so on stderr.

```
madock mail:show [--json] [--html] [--raw] ID
```

| Option | What it is |
|---|---|
| `ID` | Message ID from mail:list, or 'latest' |
| `--html` | Print the HTML body alone |
| `--raw` | Print the message source as it arrived, headers and every part |

```bash
madock mail:show latest --html | grep -o 'https\?://[^/"]*' | sort | uniq -c   # which hosts its links point at
```

## Magento

### `magento`

Alias: `m`.

Execute Magento CLI.

More: [magento.md](magento.md)

### `n98`

Execute n98-magerun.

More: [magento.md](magento.md)

### `magento-cloud`

Alias: `cloud`.

Execute Magento Cloud CLI.

```
madock magento-cloud [--json] [ARGS [ARGS ...]]
```

| Option | What it is |
|---|---|
| `ARGS` | — |

More: [magento.md](magento.md)

### `mftf`

Execute MFTF.

More: [mftf.md](mftf.md)

### `mftf:init`

Initialize MFTF.

More: [mftf.md](mftf.md)

### `patch:create`

Create patch file.

```
madock patch:create [--json] [--file FILE] [--name NAME] [--title TITLE] [--force]
```

| Option | What it is |
|---|---|
| `--file FILE` | File path |
| `--name NAME, -n NAME` | Parameter name |
| `--title TITLE, -t TITLE` | Title |
| `--force, -f` | Force |

### `diff`

Show diff.

```
madock diff [--json] --platform PLATFORM --old OLD --new NEW [--path PATH]
```

| Option | What it is |
|---|---|
| `--platform PLATFORM` | Platform for diff (e.g., magento) |
| `--old OLD, -o OLD` | OLD version or path |
| `--new NEW, -n NEW` | NEW version or path |
| `--path PATH, -p PATH` | Path output directory relative to site root (default: diffs) |

## Other platforms

Each hands its arguments to the platform's own CLI inside the project's container.

### `shopware`

Alias: `sw`.

Execute Shopware bin/console.

More: [shopware.md](shopware.md)

### `shopware:bin`

Alias: `sw:b`.

Run an executable from the project's bin/ directory.

More: [shopware.md](shopware.md)

### `shopware:cli`

Alias: `sw:cli`.

Execute shopware-cli (extension validate, build, zip). Needs shopware/cli/enabled.

More: [shopware.md](shopware.md)

### `shopware:consume`

Alias: `sw:c`.

Run Shopware messenger consumer (foreground) — for debugging.

More: [shopware.md](shopware.md)

### `shopify`

Alias: `sy`.

Execute Shopify CLI.

More: [shopify.md](shopify.md)

### `shopify:web`

Alias: `sy:w`.

Execute Shopify web.

More: [shopify.md](shopify.md)

### `shopify:web:frontend`

Alias: `sy:w:f`.

Execute Shopify frontend.

More: [shopify.md](shopify.md)

### `bigcommerce`

Alias: `bc`.

Run a command inside the BigCommerce project's main container (preset-aware).

More: [bigcommerce.md](bigcommerce.md)

### `prestashop`

Alias: `ps`.

Execute PrestaShop CLI.

More: [prestashop.md](prestashop.md)

### `wp`

Execute WP-CLI command.

WooCommerce and WordPress projects: `madock wp plugin list`, `madock wp cache flush`.

More: [woocommerce.md](woocommerce.md)

### `medusa`

Execute Medusa CLI.

More: [medusa.md](medusa.md)

### `saleor`

Execute Saleor manage.py CLI.

More: [saleor.md](saleor.md)

### `spree`

Execute Spree rails CLI (e.g. `madock spree console`).

More: [spree.md](spree.md)

### `sylius`

Execute Sylius / Symfony console (bin/console &lt;cmd&gt;).

More: [sylius.md](sylius.md)

## AI assistants

### `claude`

Execute Claude AI assistant.

More: [ai_assistants.md](ai_assistants.md)

### `opencode`

Execute opencode in a sandboxed container (needs opencode/enabled).

More: [ai_assistants.md](ai_assistants.md)

### `mcp`

Start MCP (Model Context Protocol) server for AI assistants.

More: [mcp.md](mcp.md)

## Your own commands

A project can add commands of its own under `custom_commands` in its configuration — an alias and the
command it stands for. See [Custom commands](custom_commands.md).

---

**Back:** [Troubleshooting](troubleshooting.md) · **Next:** [Configuration reference](config_reference.md)

**Related:** [Daily workflow](workflow.md) · [JSON output](json_output.md) · [Quiet mode](quiet_mode.md) · [All pages](README.md)
