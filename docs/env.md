# Environment variables

A few variables change how one madock command runs, without touching any setting. They are for scripts and CI, and for the rare moment when you need
another user or another container once.

| Variable | What it changes | Without it | For example |
|---|---|---|---|
| `MADOCK_TTY_ENABLED` | whether the command gets a terminal | `1` | `0` in CI |
| `MADOCK_USER` | the user inside the container | `www-data`; `root` for `madock bash` | `root` |
| `MADOCK_SERVICE_NAME` | the container the command runs in | the project's main one; `php` for `composer`, `nodejs` for `node` | `db`, `nginx`, `nodejs` |
| `MADOCK_WORKDIR` | the directory it starts in; `madock bash` ignores it | `/var/www/html` | `/var/www/html/app` |

## In CI

A pipeline has no terminal, and a command that expects one fails. Turn it off:

```bash
MADOCK_TTY_ENABLED="0" madock composer install --no-interaction
```

For the output side of the same job see [JSON output](json_output.md) and [quiet mode](quiet_mode.md).

## As root, once

```bash
MADOCK_USER="root" madock cli whoami
```

Files that root creates in the project belong to root, and the application may then fail to change them.
[Permission denied](troubleshooting.md#permission-denied) shows how to put that right.

## In another container

```bash
MADOCK_SERVICE_NAME="db" madock bash
```

`madock bash --service db` and `madock cli --service db <command>` do the same and read better when you type them by hand.

---

**Back:** [Clone a project](project_clone.md) · **Next:** [JSON output](json_output.md)

**Related:** [Quiet mode](quiet_mode.md) · [Commands](commands.md) · [All pages](README.md)
