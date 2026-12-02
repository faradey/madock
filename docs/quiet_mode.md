# Quiet Mode

Quiet mode holds back Docker's own output — build steps, image pulls, `Container … Started` lines — and shows only madock's messages. When a step fails, you get one line instead of the whole log, and the whole log goes to a file.

It is meant above all for **AI agents and scripts** that read madock's output. A rebuild prints hundreds or thousands of lines of build progress. An agent pays for every one of them in tokens and acts on none of them. In quiet mode a successful `madock rebuild` costs a few lines, and a failed one costs one line that names a file. The agent reads the file only if it needs to, and only as much of it as it needs.

It also keeps IDE terminals (JediTerm, VS Code) from flooding.

## Turning it on

For one run:

```bash
madock rebuild -q
madock start --quiet
```

As the default, for one project or for every project on the machine:

```bash
madock config:set --name output/quiet --value true            # this project
madock config:set --name output/quiet --value true --global   # the whole installation
```

or in `.madock/config.xml`:

```xml
<output>
    <quiet>true</quiet>
</output>
```

The shipped default is `false`, so everything is printed unless you ask otherwise.

When quiet is the default, `--verbose` shows everything for one run:

```bash
madock rebuild --verbose
```

`-q` and `--verbose` together are refused.

## Which commands have it

The commands where Docker has output of its own to hold back:

`start`, `stop`, `restart`, `rebuild`, `setup`, `prune`, `proxy:*`, `service:enable`, `service:disable`, `service:restart`, `debug:enable`, `debug:disable`, `debug:profile:enable`, `debug:profile:disable`, `snapshot:create`, `snapshot:restore`, `project:clone`, `project:remove`.

These list `--quiet` and `--verbose` in `--help`, and `output/quiet` applies to them.

Every other command has no quiet mode, and `output/quiet` does not affect it. These commands still accept `-q` and ignore it, so scripts that pass it everywhere keep working. Their `--help` does not list it.

## What a failure looks like

Nothing from Docker is printed while a step succeeds. When a step fails, stderr gets one line:

```
madock: docker compose build --quiet failed (exit status 1): E: Unable to locate package foo. Full output, 412 lines: /path/to/madock/aruntime/output/20261202-170701-123456.log
```

- The text after the colon is the step's **last line**, which is usually where Docker says what went wrong. Lines longer than 300 characters are cut.
- The **file** holds the step's complete output, starting with the command that was run. Read the end of it first: a build log puts the error at the bottom.
- Files are kept in `aruntime/output/` in the madock installation directory. The newest 20 are kept and older ones are removed.

madock's own messages (titles, spinners, warnings, errors) are printed as usual.

## Through the MCP server

`madock mcp` runs `madock_start`, `madock_stop`, `madock_restart` and `madock_rebuild` in quiet mode whatever `output/quiet` says. The server's instructions and each of those tools' descriptions tell the agent about the one-line report and the file. An agent therefore reads the file only when the last line does not explain the failure.

## What is held back

- `docker compose pull`, `build`, `up`, `start`, `stop`, `down`, `kill`, `rm`, `restart`
- The shared proxy's container operations
- Generating the local SSL certificate during `start`
- Non-interactive steps madock runs inside containers for these commands: starting cron, `chown`, restoring volumes during `project:clone` and `snapshot:restore`

## What is never held back

- madock's own messages
- Interactive commands, which keep the terminal: `bash`, `composer`, `magento`, `cli` and the other pass-through commands
- `madock logs`
