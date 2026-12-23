# Troubleshooting

Find what you see on the screen. If nothing here matches, start with the first section anyway: three
commands tell most of the story.

## Start with these three

Run them in the project's directory:

```bash
madock status --all      # what runs, what stopped and with which exit code
madock logs php          # what a container printed; any service name works: nginx, db, …
madock info              # hosts, services, versions of this project
```

`madock <command> --help` explains a command without running it.

## The site does not open

Take them in order; each step rules one thing out.

**The browser cannot find the site** (`ERR_NAME_NOT_RESOLVED`, "server not found"). The name does not lead to
your machine. Check that `/etc/hosts` has the line, with the name exactly as `madock info` prints it:

```bash
grep shop.test /etc/hosts        # 127.0.0.1 shop.test
```

On Windows it is `C:\Windows\System32\drivers\etc\hosts`, also when madock runs in WSL2.

**The connection is refused.** Nothing listens on ports 80 and 443. Look at the proxy:

```bash
madock proxy:start
madock proxy:logs
```

If it cannot start because a port is taken, another program holds it: usually a local Apache, nginx or
another development environment. `sudo lsof -nP -iTCP:80 -sTCP:LISTEN` names it. Stop that
program and start the proxy again.

**502 Bad Gateway.** The proxy works, and nothing behind it answers yet. `madock status --all` shows whether the
main container is up, and `madock logs php` (or `nodejs`, `python`, …) why not. In a project that is not PHP the
usual reason is a program listening on `127.0.0.1` instead of `0.0.0.0`, or on another port than madock expects:
see [Custom platform](deployment-guide.md#custom-platform).

**504, or it breaks off after a few minutes.** A request ran longer than allowed. There are three limits and the
smallest wins: [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy).

**It opens the old address.** The application redirects to the address stored in its database. That is step 6 of
[Bring an existing project](deployment-guide.md#6-the-new-address).

## The browser warns about the certificate

madock signs the certificates itself and has to be trusted on your machine once. Create them again, let the proxy
pick them up, and restart the browser completely:

```bash
madock ssl:rebuild
madock proxy:reload
```

It asks for your system password. If the browser keeps its own list of authorities, import
`<installation>/aruntime/ctx/madockCA.pem` into it by hand.

After that run `madock rebuild` in the projects that call each other over HTTPS: the containers trust the authority
through their image. See [HTTPS to a project from inside a container](config.md#https-to-a-project-from-inside-a-container).

## A container does not start, or stops at once

`start` names it:

```
Containers started in 8s, but some are not running:
  db — exited (exit 1)
```

Its own log says why:

```bash
madock logs db
```

- **Out of memory** (exit 137, or `madock memory` counts OOM kills): give Docker more memory, or turn off what the
  project does not need. A search engine is the largest: `madock service:disable opensearch`.
- **The database refuses to start after you changed its version or engine.** Its files were written by another one.
  Export with the old version, change it, import. A lower version cannot read a higher one's files.
- **No space left on device.** `madock system:df` shows what fills Docker's disk, by project.

## I changed a setting and nothing happened

```bash
madock config:list --origin
```

prints where each value comes from. Usually it is one of these:

- the containers were not rebuilt: `madock rebuild`;
- the project's own `.madock/config.xml` sets the same key, and it wins over `config:set`. Edit it there;
- another [scope](scopes.md) is active, or `.madock/config.xml` names a different one;
- the key belongs to the shared proxy, and has to be set with `--global`.

If madock seems to read an old value, clear its cache: `madock config:cache:clean`.

## The application cannot reach the database

Inside a container `localhost` is that container. The host is the service name, `db`, and the port is the engine's
own: 3306, 5432 or 27017. The user, the password and the name:

```bash
madock db:info
```

The `localhost:<port>` it prints as well is for a program on your machine, such as a database client in the IDE.

The same goes for the others: `redisdb:6379`, `valkeydb:6379`, `opensearch:9200`, `elasticsearch:9200`,
`manticore:9308`, `rabbitmq:5672`, `memcached:11211`.

## Permission denied

The code runs in the container as `www-data`, which madock gives your own user's id, so files stay yours on both
sides. The balance breaks when something runs there as root. To put it right:

```bash
madock rebuild --with-chown
```

If it comes back, look for what runs as root: files changed inside `madock bash`, which is a root shell, or a
`MADOCK_USER="root"` in a script. `madock cli` and `madock composer` run as `www-data`, and so does the shell you open
with `madock bash -u www-data`. Shopware has more to say about it in
[File permissions](shopware.md#file-permissions-files-owned-by-root).

## Changes to files are not noticed

On macOS a watcher inside a container may not hear about files saved outside it: [file watching on macOS](macos-hmr.md).
On Windows, keep the project on the Linux side of WSL2, not under `/mnt/c`.

## Composer fails

- **"found … but these were not loaded, because they are affected by security advisories"**: for Magento, read
  [Magento and Composer's security advisories](magento.md#magento-and-composers-security-advisories).
- **Authentication on repo.magento.com or another private repository**: Composer needs your keys in `auth.json`,
  the project's or your global one.

## "This directory is not a madock project"

Every command works on the directory you are in. Either `cd` to the project, or run `madock setup` to make this directory
one. `madock project:list` shows what is registered and where.

## Start over

When you want a clean stack and to keep the data:

```bash
madock prune             # removes the containers; code and database stay
madock start
```

To build the images from nothing as well: `madock rebuild --no-cache`.

`madock prune --with-volumes` deletes the database too. Export it first, `madock db:export`, or take a
[snapshot](snapshot.md).

## Still stuck

Open an [issue](https://github.com/faradey/madock/issues) with the output of `madock version` and `madock info`, and the
log of the service that fails. **`madock info` prints passwords, the database's among them: remove them before you paste**, and
read the log for the same reason.

---

**Back:** [Assistants in a container](ai_assistants.md) · **Next:** [Commands](commands.md)

**Related:** [Project configuration](config.md) · [How madock works](how_it_works.md) · [All pages](README.md)
