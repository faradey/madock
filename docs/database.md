# Database

Every project has a database of its own, in its own container, with its own data. This page is about putting data in,
taking it out, looking at it, and changing the engine.

## Connect

```bash
madock db:info
```

prints everything, for two different callers:

| Who connects | Host | Port |
|---|---|---|
| Your application, in a container | `db` | the engine's own: 3306, 5432, 27017 |
| A program on your machine: the IDE, DBeaver | `localhost` | the one in `remote HOST:PORT` |

The user, the password and the database name are all `db` unless you changed them.

A query from the terminal:

```bash
madock db:execute "SELECT COUNT(*) FROM customer_entity"
```

In the browser, turn on the admin tool that fits the engine and open it:

| Engine | Tool | Turn it on |
|---|---|---|
| MySQL, MariaDB | phpMyAdmin | `madock service:enable phpmyadmin`, then `madock open --service phpmyadmin` |
| PostgreSQL | pgAdmin | `madock service:enable pgadmin`, its port is in `madock info:ports` |
| MongoDB | Mongo Express | `madock service:enable mongo_express`, its port is in `madock info:ports` |

pgAdmin's login is `admin@admin.com` / `admin`: the keys `db/pgadmin/email` and `db/pgadmin/password`.

## Export

```bash
madock db:export
madock db:export --name before-cleanup --ignore-table log_visitor
```

The dump goes to `<installation>/projects/<project>/backup/db`, where `<installation>` is
[the directory madock lies in](how_it_works.md#4-settings-are-files-and-the-project-has-the-last-word).
Only the account that made the dump, and root, can read it: the file is `0600` and the directory `0700`.

On MySQL and MariaDB the dump holds the tables with their triggers, the views, the stored procedures and functions, and the
events. The `DEFINER` of each is left out, so the dump restores on a server that has no such account: the account that
imports it becomes the definer. A view keeps its `SQL SECURITY`. From a database the project shares with other
projects the dump has no procedures, functions or events, because the project's account there may not read them;
`db:export` says so.

## Import

```bash
madock db:import path/to/dump.sql.gz
madock db:import                      # choose from the dumps madock already has
```

It takes `.sql` and `.sql.gz`; unpack a `.zip` first. Export what you have before you import, because the result depends on the engine:

- **MySQL, MariaDB**: the tables in the dump replace the ones of the same name, the other tables stay.
- **PostgreSQL**: import into an empty database. `madock db:export` does not write `DROP` statements, so over existing tables the
  import fails. It stops at the first error and rolls back what it had done. A dump of another server may name a role or a setting that
  yours does not have; `--force` goes on past every statement that fails, and leaves out what failed.
- **MongoDB**: the collections in the archive replace the ones of the same name. The dump is a `.archive.gz`, which the list does not
  show, so name the file: `madock db:import <installation>/projects/<project>/backup/db/<file>.archive.gz`.

A dump from a server with GTID replication may be refused. `--strip-gtid` imports it without those statements.

## From the remote server

With the server described as in [Remote server over SSH](ssh_example.md):

```bash
madock remote:sync:db                 # makes a dump there and downloads it
madock db:import                      # choose it from the list; on MongoDB name the file
```

The server needs very little for that. madock tries, in order:

1. **What you pass**: `--db-host`, `--db-port`, `--db-user`, `--db-password`, `--db-name`. The dump is made on the server with
   `mysqldump`, `pg_dump` or `mongodump`.
2. **madock on the server**, if it is there: `madock db:export` runs in `ssh/site_root_path`, inside the container. The server
   needs no PHP and no database client.
3. **The application's own configuration**, read from the server and parsed on your machine:

   | Platform | File, from `ssh/site_root_path` |
   |---|---|
   | Magento 2 | `app/etc/env.php` |
   | Shopware, Sylius, Medusa, Saleor, Spree | `.env`, `.env.local` (`DATABASE_URL`) |
   | WooCommerce | `wp-config.php` |
   | PrestaShop | `app/config/parameters.php` |
   | Shopify, BigCommerce, custom | no standard place: use the first or the second way |

After an import the database still holds the server's addresses. Changing them is step 6 of
[Bring an existing project](deployment-guide.md#6-the-new-address).

## Choose the engine

`madock setup` asks for it. MariaDB is the default; MySQL, PostgreSQL and MongoDB are the others. The versions on offer are printed
by `madock matrix`.

To change it later, set three keys and rebuild:

| Engine | `db/type` | `db/repository` | `db/version`, for example |
|---|---|---|---|
| MariaDB | `mysql` | `mariadb` | `11.4` |
| MySQL | `mysql` | `mysql` | `8.4` |
| PostgreSQL | `postgresql` | `postgres` | `17` |
| MongoDB | `mongodb` | `mongo` | `8.0` |

> **The data does not move by itself.** One engine cannot read another's files, and a lower version cannot read a higher one's.
> Export first, and import after the change. If the new container refuses to start on the old files, a
> [scope](scopes.md) gives the project a second, empty database.

```bash
madock db:export
madock config:set --name=db/repository --value=mysql
madock config:set --name=db/version --value=8.4
madock rebuild
```

The commands on this page stay the same whatever the engine: they call `mysqldump`, `pg_dump` or `mongodump` as it needs.

## Two databases, or one for two projects

**A second database in one project** is the service `db2`. `madock service:enable db2` turns it on, and the commands take
`--service db2`.

**One database for two projects**, a shop and a separate admin panel for example. The project that owns the database runs as
usual. In the other one, tell the application to connect to:

- host `host.docker.internal`;
- the port from `remote HOST:PORT` of the owner's `madock db:info`;
- the owner's user, password and database name.

For Magento 2, in `app/etc/env.php`:

```php
'host' => 'host.docker.internal:17004',   // the owner's port
'dbname' => 'db',
'username' => 'db',
'password' => 'db',
```

The second project does not need a database container then: `madock config:set --name=db/enabled --value=false`, and `madock rebuild`.
Its database commands answer that it has none, and [snapshots](snapshot.md) of it leave the database out.

---

**Back:** [File watching on macOS](macos-hmr.md) · **Next:** [Remote server over SSH](ssh_example.md)

**Related:** [Snapshots](snapshot.md) · [Commands](commands.md#database) · [Configuration reference](config_reference.md#database) · [All pages](README.md)
