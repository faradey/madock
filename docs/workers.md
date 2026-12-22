# Workers

A long-running process — a queue worker, a message consumer, a job runner — as a service of the environment, on any platform.

## Worker or cron

Both run a command you configure, and there the resemblance ends. They are different mechanisms, not two spellings of one.

| | [`cron`](cron.md) | `worker` |
|---|---|---|
| The command | starts, does its work, exits | starts once and stays up |
| Where it runs | **inside the existing container**, as a crontab line | **in a container of its own**, added to the compose file |
| What runs it | the `cron` daemon in the main service | docker, from a compose service |
| If it exits | nothing happens; cron runs it again at the next tick | docker restarts it when `restart_policy` says so (`unless-stopped`, for example); the default, `no`, leaves it stopped |
| Takes effect after | `start` or `restart` — the crontab is rewritten each time | `rebuild` — the compose file is regenerated |
| Visible in `madock status` | as `Cron is running (N jobs)` | as its own service, by name |
| Its output | goes wherever the crontab line sends it, `/dev/null` by default | `madock logs -s worker-<name>` |

Use `cron` for "every five minutes, do this". Use `worker` for "keep consuming this queue". Running `queue:work` from cron is a common way to get two of them at once, both half-dead; running a nightly cleanup as a worker means writing your own sleep loop.

The two are independent — a project can have both, and most that need a worker also need cron.

## Configuration

```xml
<worker>
    <enabled>true</enabled>
    <programs>
        <queue>php artisan queue:work redis --sleep=3 --tries=3 --max-time=3600</queue>
        <reindex>node build/reindex.js</reindex>
    </programs>
</worker>
```

Each named entry becomes its own compose service, called `worker-<name>`. Start it the usual way:

```bash
madock rebuild     # the service is created with the environment
madock status      # it appears among the services
madock logs -s worker-queue
```

| Element | Required | Default | Meaning |
|---|---|---|---|
| `enabled` | yes | `false` | Turns the whole block on |
| `programs/<name>` | yes | — | The command, run through `sh -c`. The element name becomes the service name |
| `user` | no | image default | Applies to every program. Usually `www-data` on PHP images |

**XML-escape `&` as `&amp;`** inside a command, as everywhere else in this file.

## What it renders

The two programs above become two compose services. This is the real output, from the fixture that tests it:

```yaml
  worker-queue:
    init: true
    build:
      context: ctx
      dockerfile: nodejs.Dockerfile
    working_dir: /var/www/html
    entrypoint: []
    command: ["sh", "-c", "exec node build/worker.js"]
    volumes:
      - ./src:/var/www/html:cached
      - ./src/.madock:/var/www/html/.madock:ro
    extra_hosts:
      - "host.docker.internal:host-gateway"
      - "golden.test:host-gateway"
    depends_on:
      - nodejs
    restart: no
```

`dockerfile` is the main service's — `nodejs.Dockerfile` here because the project's language is Node, `php.Dockerfile` on a PHP project. `exec` in the command means the process replaces the shell, so docker signals reach it and a stop is a stop rather than a ten-second wait.

`exec` is added only to a single program. A command with shell syntax in it — a `;` or `&&`, a pipe, a redirection, `$( )`, or a builtin such as `set` or `cd` at the front — is run by the shell as written, because `exec a && b` would never run `b`. So a worker can load the project's environment first:

```xml
<programs>
    <queue>set -a; . ./.env; php artisan queue:work redis</queue>
</programs>
```

The command is escaped for compose: a `$VAR` is expanded by the shell inside the container, from the container's environment, not by compose from the host's.

## What a worker gets

- **The main service's image.** `php` for a PHP project, `nodejs`, `python`, `golang`, `ruby`, or `app` for a language-less one — whatever the project is built around. So the worker has exactly the runtime the application has, and there is no second Dockerfile to drift out of step.
- **The project's `workdir`** as its working directory, so the command needs no absolute path. This matters on a deployer host, where the application lives under `current/` and that path changes with every release.
- **`entrypoint: []`.** The language images start the application; a worker replaces that rather than running after it.
- `depends_on` the main service, the same `extra_hosts`, the same restart policy, and the isolated network when isolation is on.

## Why a service and not a systemd unit on the host

Because a unit wrapping `madock cli <command>` looks like it works, and the ways it fails are all quiet. **Measured on a production machine on 2026-08-19:**

- the unit knew the path `/var/www/html/current/artisan`, and after the move to a deployer layout it pointed at a directory where that file does not exist;
- every rebuild kills the `docker exec` underneath it, so systemd restarts the whole chain — the restart counter had reached 74;
- `systemctl is-active` answers `active` whether or not the container is there, so the check reads the wrapper rather than the work.

A service has none of those. It is described where the rest of the environment is described, it dies and comes back with the container, and `madock status` counts it.

It also removes a subtler cost: a host-side unit keeps the madock binary open, and replacing an open binary with `cp` fails with `Text file busy`. That is a strange thing to discover while updating a server.

## Restarting one of them

A worker holds its code in memory. After a deploy moves `current` to a new release, the container that was already running goes on serving the old one — the symlink moved and the process was never told.

```bash
madock service:restart worker-queue      # one service
madock service:restart php worker-queue  # several, in one call
```

`restart` cannot do this job, and not because it is blunt. It stops every container of the project, `deployer` among them — and on a deployer host `deployer` is the container running the deploy, so a recipe that calls `restart` kills itself at the moment it succeeds. That is why restarting after a deploy stayed a second step for a person to remember, and **on 2026-08-19 three of four projects on one machine were serving a release older than the one `current` pointed at**, twice in the same session. Two of the three people who forgot knew about the trap.

With a service named, the recipe ends by restarting its own application and the deployer container lives to report the result. The same precision matters on a machine where several projects share a database: a project-wide restart there takes the database container down, and every application connected to it.

The names are the ones compose uses — `madock service:restart` with a name it does not have prints the list. The config key works too, so `search/opensearch` finds `opensearch`.

What it reports is the state after the restart, not the fact that a restart was ordered: `docker compose restart` exits zero once the signals are sent, and a worker whose command is broken is gone a moment later. A service that is not running when the command finishes is a failure with the name in it. A service that dies thirty seconds later is not caught here — that is what `madock status` and the worker's own log are for.

## When this is not enough

`worker` gives you restart-on-exit (with `restart_policy` set) and nothing more, which is what most projects need. For several copies of one program, per-program logs, a hot reload without a rebuild, or a status command that asks the supervisor rather than docker, an extension built on madock can add `supervisor` — the same idea with a process manager inside the container.

The platform-specific worker services that predate this — [Shopware's](shopware.md#scheduled-tasks-and-message-queue) `messenger`, [Sylius's](sylius.md#services) `messenger`, [Saleor's](saleor.md#services) `worker` — are unchanged and keep their own keys.

---

**Back:** [Cron](cron.md) · **Next:** [Varnish](varnish.md)

**Related:** [Apache Kafka](kafka.md#a-consumer-as-a-worker) · [Project configuration](config.md) · [All pages](README.md)
