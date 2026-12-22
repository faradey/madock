# How madock works

You have the code of a shop or an application. To run it you need the right PHP, a database, a
search engine, a web server, a host name and a certificate — and next to it, another project that
needs different versions of all of them. madock is one program that sets this up for each project
and keeps the projects apart.

You do not have to know Docker to use it. You do need these five ideas; the rest of the
documentation leans on them.

## 1. A project is a directory

`madock setup`, run in a directory, makes that directory a project. From then on every command is
about the project you are standing in:

```bash
cd ~/projects/shop
madock status        # this shop
cd ~/projects/blog
madock status        # that blog
```

The project's name is the name of its directory. A period or a space in it is refused, so call
the directory `shop-example`, not `shop.example`.

## 2. Each project has its own containers

A container is a small isolated Linux system with one job. A typical PHP project has these:

| Service | What it does | How you reach it |
|---|---|---|
| `php` | runs your code | `madock bash`, `madock composer`, `madock cli` |
| `nginx` | serves the site | the browser |
| `db` | the database | `madock db:info`, `madock db:import` |
| `redisdb`, `opensearch`, `rabbitmq`, … | whatever else you turned on | `madock service:enable`, `madock logs` |

A project in another language has `nodejs`, `python`, `golang` or `ruby` where this table says `php`.

Your code is not copied anywhere: the project directory is mounted into the container as
`/var/www/html`. Edit it in your IDE as usual, and the container sees the change.

**Inside a container, `localhost` is that container.** Your application reaches the database by its
service name: the host is `db`, not `localhost`. `madock db:info` prints the exact values.

## 3. One proxy stands in front of all projects

Only one program on a machine can listen on ports 80 and 443. madock gives them to a single shared
nginx, the proxy, which looks at the host name and passes the request to the right project:

```
browser ──► proxy (80, 443) ──┬─ shop.test ──► nginx of "shop" ──► php of "shop"
                              └─ blog.test ──► nginx of "blog" ──► php of "blog"
```

That is why several projects run at once, and why each needs a host name of its own. madock also
issues the certificates, from a certificate authority it creates on your machine, so
`https://shop.test` opens without a warning.

The one thing it leaves to you is the name itself: `shop.test` has to lead to your machine, which is
one line in `/etc/hosts`. [Your first project](first_project.md) shows it.

## 4. Settings are files, and the project has the last word

A setting is a path such as `php/version`. madock reads it from several places, and a later one wins:

1. the defaults built into madock;
2. `<installation>/projects/config.xml` — all projects on this machine;
3. `<installation>/projects/<project>/config.xml` — this project on this machine. `madock setup`,
   `madock config:set` and `madock service:enable` write here;
4. `.madock/config.xml` in the project itself — committed, shared with the team, edited by hand.

**`<installation>` is the directory the madock binary lies in**, `~/.madock` if you followed the
[installation](installation.md) page. A symlink in `/usr/local/bin` does not count: it is the
directory of the real file. Every page here uses that word for it.

[Project configuration](config.md) has the whole story.

## 5. A change is applied by a rebuild

From those settings madock writes the Docker files and starts the containers. So after changing
a setting:

```bash
madock rebuild
```

It creates the containers anew. Your code and your database stay: the code is your own directory, and
the database lives in a volume, a storage area that outlives its container.

What does not survive is anything you changed *inside* a container by hand, such as an `apt install`
or an edited `php.ini`. Make such a change in the settings, and it is there after every rebuild.

## What can destroy your data

Very little, and it is worth knowing by name:

| Command | What it deletes |
|---|---|
| `madock stop` | nothing |
| `madock rebuild`, `madock prune` | what Redis, Valkey and RabbitMQ held in memory, unless `redis/persist` and its siblings are on. The code and the database stay |
| `madock prune --with-volumes` | the database |
| `madock project:remove` | the database **and the project directory** |
| `madock db:import` | the tables that are also in the dump; see [Import](database.md#import) |
| `madock snapshot:restore` | the code and the database, replaced by the snapshot's |
| `madock install` | reinstalls the platform over the existing database |

Before anything risky take a [snapshot](snapshot.md): `madock snapshot:create`.

---

**Next:** [Installation](installation.md)

**Related:** [Project configuration](config.md) · [Isolation](isolation.md) · [All pages](README.md)
