# Quiet mode

Quiet mode holds back Docker's own output — build steps, image pulls, `Container … Started` lines — and shows only madock's messages. When a step fails, you get the error. Most of a long log is not shown: it goes to a file, and the error output names that file.

It is meant above all for **AI agents and scripts** that read madock's output. A rebuild prints hundreds or thousands of lines of build progress. An agent pays for every one of them in tokens and acts on none of them. In quiet mode a successful `madock rebuild` costs a few lines.

A failure is a different matter. The error is the one part of the output an agent nearly always needs, so it is printed, not hidden behind a path. Reading a file costs the agent another tool call, and each call sends the whole conversation to the model again. That costs far more than the few hundred characters an error takes. Only the bulk around the error goes to a file: the earlier build steps, a cascade of hundreds of lines, a long trace.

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

`start`, `stop`, `restart`, `rebuild`, `setup`, `prune`, `proxy:*` except `proxy:logs`, `service:enable`, `service:disable`, `service:restart`, `debug:enable`, `debug:disable`, `debug:profile:enable`, `debug:profile:disable`, `snapshot:create`, `snapshot:restore`, `project:clone`, `project:remove`.

These list `--quiet` and `--verbose` in `--help`, and `output/quiet` applies to them.

Every other command has no quiet mode, and `output/quiet` does not affect it. These commands still accept `-q` and ignore it, so scripts that pass it everywhere keep working. Their `--help` does not list it. The commands that hand their arguments to another program, such as `composer`, pass `-q` on to it.

## What a failure looks like

Nothing from Docker is printed while a step succeeds. When a step fails, stderr gets the step and its error.

**A short output (up to 20 lines and 2000 characters) is printed whole.** No file is written, because nothing is left over to keep:

```
madock: docker compose build --quiet failed (exit status 1):
target app: failed to solve: ubuntu:99.04: failed to resolve source metadata for docker.io/library/ubuntu:99.04: not found
```

**A longer output is printed as its end**, where Docker, a compiler or a test runner states the error: up to 20 lines and 2000 characters. If a line that reads as an error appears earlier, it is printed first, above a `…`. The path of a file with the whole output closes the report:

```
madock: docker compose build --quiet failed (exit status 1):
E: Unable to locate package foo
…
------
Dockerfile:12
--------------------
  12 | >>> RUN apt-get install -y foo
--------------------
ERROR: failed to solve: process "/bin/sh -c apt-get install -y foo" did not complete successfully: exit code: 100
Full output, 412 lines: /path/to/madock/aruntime/output/20261202-170701-123456.log
```

- The file starts with the command that was run. It is worth reading only for what the screen does not show, such as the earlier build steps or a long trace.
- Lines longer than 500 characters are cut on the screen; the file keeps them whole.
- Files are kept in `<installation>/aruntime/output/`. The newest 20 are kept and older ones are removed.

madock's own messages (titles, spinners, warnings, errors) are printed as usual.

## Through the MCP server

`madock mcp` runs `madock_start`, `madock_stop`, `madock_restart` and `madock_rebuild` in quiet mode whatever `output/quiet` says. The server's instructions and each of those tools' descriptions describe the report. The agent gets the error in the tool result itself, and reads the file only for what the error does not say.

## What is held back

- `docker compose pull`, `build`, `up`, `start`, `stop`, `down`, `kill`, `rm`, `restart`
- The shared proxy's container operations
- Generating the local SSL certificate during `start`
- Non-interactive steps madock runs inside containers for these commands: starting cron, `chown`, restoring volumes during `project:clone` and `snapshot:restore`

## What is never held back

- madock's own messages
- Interactive commands, which keep the terminal: `bash`, `composer`, `magento`, `cli` and the other pass-through commands
- `madock logs`

---

**Back:** [JSON output](json_output.md) · **Next:** [MCP server](mcp.md)

**Related:** [Troubleshooting](troubleshooting.md) · [Commands](commands.md) · [All pages](README.md)
