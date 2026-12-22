# AI assistants in a project

madock can run a coding assistant next to a project, in a container of its own
that sees the project's files and not your machine. There are three separate
things, and they answer different needs:

| | What it is | Turn it on |
|---|---|---|
| [`madock claude`](#claude-code) | Claude Code CLI in a container that mounts the project | `claude/enabled` |
| [`madock opencode`](#opencode) | opencode with a model you run yourself, in a sandbox with no way out but the model | `opencode/enabled` |
| [`madock mcp`](mcp.md) | an MCP server, so an assistant running on your machine can drive madock | nothing to enable |

All are off by default: a project that never asked gets no extra container.

## Claude Code

```bash
madock config:set --name claude/enabled --value true
madock rebuild
madock claude                 # an interactive session in the project directory
madock claude -p "explain the cron setup of this project"
```

Everything after `madock claude` is handed to the `claude` CLI, `--help`
included.

The `claude` service is a Node.js image with `@anthropic-ai/claude-code`
installed. It mounts the project's code at the project's working directory, and
the project's `.madock/` **read-only**, so a session cannot rewrite the
environment it runs in. It runs as the same user id as the application
container, so the files it writes belong to you.

What to know before relying on it:

- **It reaches the network.** The container is an ordinary one: the assistant
  needs its API, and nothing stops a command it runs from reaching anything
  else.
- **It does not work together with [`isolation/enabled`](isolation.md).** With
  both on, the generated compose file is not valid and the project does not
  start. Turn one of them off, or use [opencode](#opencode), which works in an
  isolated project.
- **The login lives in the container.** It is kept across `madock stop` and
  `start`, and gone after `madock rebuild`, which recreates the container.
- **It is not the application container.** There is no PHP, Composer or
  database client in it. To run the project's own tools, use `madock cli` from
  your terminal, or give the assistant the [MCP server](mcp.md).

| Key | Default | What it is |
|---|---|---|
| `claude/enabled` | `false` | add the `claude` service to the project |
| `claude/nodejs_repository` | `node` | image the service is built from |
| `claude/nodejs_version` | `22.19.0` | its tag |

## opencode

[opencode](https://opencode.ai) driven by a model behind an OpenAI-compatible
endpoint — typically one you run yourself with llama.cpp, Ollama or vLLM.

```bash
madock config:set --name opencode/enabled  --value true
madock config:set --name opencode/base_url --value http://host.docker.internal:8080/v1
madock config:set --name opencode/model    --value my-model
madock rebuild
madock opencode
```

Everything after `madock opencode` is handed to the `opencode` CLI. Without
`opencode/enabled` the command refuses and says how to turn it on.

### The sandbox

opencode's own setting that keeps it inside the project directory stops its
write tool and nothing else: a shell command it runs writes wherever the user
can. So the boundary here is the container, not a setting, and it is three
services:

| Service | Holds | Reaches |
|---|---|---|
| `opencode` | Node.js, the opencode CLI, an ssh client, the project's code | one internal network: no database, no cache, no internet |
| `opencode-llm` | an nginx that forwards to `opencode/base_url` and nowhere else | the model — the only way out of that network |
| `opencode-exec` | the project's own image, with sshd | the project's network, like the application |

The model sees `php`, `composer`, `go`, `python`, `ruby` and the project's own
scripts as ordinary commands. They are shims: each runs the real tool in
`opencode-exec` over ssh, in the same directory. `madock-exec <command>` runs
anything else there. So the tools work — and what runs through them reaches
whatever the application reaches, the database included. The sandbox keeps the
assistant off your machine and off the internet; it does not keep it off the
project's own data.

Sessions are kept in a volume, so they survive a rebuild.

### Settings

| Key | Default | What it is |
|---|---|---|
| `opencode/enabled` | `false` | add the three services to the project |
| `opencode/version` | `2.2.5` | opencode version installed |
| `opencode/base_url` | `http://host.docker.internal:8080/v1` | the model's OpenAI-compatible endpoint; `host.docker.internal` is your machine |
| `opencode/model` | `gpt-oss-20b-64k` | model name sent to the endpoint |
| `opencode/context` | `65536` | the model's context window, tokens |
| `opencode/output` | `8192` | the most tokens it may answer with |
| `opencode/agents_file` | *(empty)* | a file of your own instructions for the model, instead of madock's default. `~/` is your home directory. A file that cannot be read stops the render: it does not fall back |
| `opencode/nodejs_repository`, `opencode/nodejs_version` | `node`, `22.19.0` | image the `opencode` service is built from |

Set `opencode/context` and `opencode/output` to what the model you serve was
actually started with. A window larger than the server's is how a session
fails halfway through a task.

The default instructions tell the model what the container is — that the tools
run elsewhere, to work only inside the project, to check every edit, to say
plainly when something failed, and not to commit or push unless asked.

## Which one

- You use Claude Code and want it kept away from the rest of your machine:
  `madock claude`.
- You run your own model and want a real boundary around what it can touch:
  `madock opencode`.
- Your assistant already runs on your machine and should start, stop and
  inspect projects itself: [`madock mcp`](mcp.md), together with
  [quiet mode](quiet_mode.md) and [JSON output](json_output.md).

---

**Back:** [MCP server](mcp.md) · **Next:** [Troubleshooting](troubleshooting.md)

**Related:** [Isolation](isolation.md) · [Project configuration](config.md) · [All pages](README.md)
