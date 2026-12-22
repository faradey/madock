# Daily workflow

The project is [set up](first_project.md) and opens in the browser. This page is the ordinary day after that:
start, work, look, stop. Run every command in the project's directory.

## Morning: start

```bash
madock start
```

It brings the project back after `madock stop` or a reboot. Straight after `madock setup` there is nothing to start:
setup leaves the project running. `madock status` shows what is up, and `madock open` opens the site.

Several projects may run at the same time. `madock project:list --running` lists them.

## Run commands in the project

Your code runs in the container, so its tools do too. That way they get the project's own PHP or Node and can reach the
database:

```bash
madock composer install
madock composer require vendor/package
```

The platform's own console has a short command:

| Platform | Command |
|---|---|
| Magento 2 | `madock m cache:flush` |
| Shopware | `madock sw cache:clear` |
| PrestaShop | `madock ps cache:clear` |
| WooCommerce | `madock wp cache flush` |
| Others | [the platform's page](README.md#your-platform) |

Anything else goes through `cli`, or a shell of its own:

```bash
madock cli php -v
madock cli "php bin/magento setup:upgrade && php bin/magento cache:flush"
madock bash                          # a shell in the application container
madock bash --service db             # in another one
```

Quote a command that has `&&` or `|` in it. Without the quotes your own shell takes everything after them.

## Work on the front end

A build tool can live in one of two places:

- **inside the application container** — enough for grunt, a theme build, a script now and then:

  ```bash
  madock service:enable nodejs/embedded
  madock cli npm install
  madock cli grunt watch
  ```

- **in a Node container of its own** — for a dev server or a Node application:

  ```bash
  madock service:enable nodejs
  madock node npm run build
  ```

[Node.js in two places](config.md#nodejs-in-two-places-and-they-are-different-questions) explains the difference,
[LiveReload](livereload.md) refreshes the browser for you, and [file watching on macOS](macos-hmr.md) is for when a watcher
does not notice your edits.

## See what is going on

```bash
madock logs php                      # what a container printed: php, nginx, db, …
madock db:info                       # the database: host, user, password, port for your IDE
madock service:enable phpmyadmin     # the database in the browser
madock open --service phpmyadmin
madock mail:list                     # the mail the project sent
```

**What PHP sends with `mail()` does not leave your machine.** It goes to Mailpit, which keeps every message:
<http://localhost:8025>, or `madock mail:show latest`. An SMTP server set up inside the application is a different way out, and
madock does not see it: a copy of a live shop can still write to its customers. Remove that server's address, or turn on
[isolation](isolation.md).

To stop at a line and look at variables, turn the debugger on:
[Xdebug with PhpStorm](xdebug_phpstorm.md) or [with VS Code](xdebug_vscode.md).

## Change the environment

```bash
madock service:list                          # what there is, and what is on
madock service:enable redis                  # turns it on and rebuilds
madock config:set --name=php/version --value=8.4
madock rebuild                               # applies config:set
```

`service:enable` rebuilds the project itself; after `config:set` you do it. Both write to this machine only. To give a setting
to the whole team, put it into `.madock/config.xml`: [Project configuration](config.md).

## Before something risky

```bash
madock snapshot:create --name=before-upgrade
madock snapshot:restore --name=before-upgrade     # if it went wrong
```

A snapshot holds the database and the files: [Snapshots](snapshot.md).

## Evening: stop

```bash
madock stop
```

The containers stop and free the memory. Nothing is lost.

---

**Back:** [Bring an existing project](deployment-guide.md) · **Next:** [LiveReload](livereload.md)

**Related:** [Commands](commands.md) · [Database](database.md) · [Troubleshooting](troubleshooting.md) · [All pages](README.md)
