# WooCommerce

A WordPress site with WooCommerce as a madock project: PHP, nginx, a database,
and [WP-CLI](https://wp-cli.org) in the PHP container. Start with the section that
fits you: a new, empty store, or one that already exists.

## A new store

```bash
mkdir shop && cd shop
madock setup --platform woocommerce --download --install
```

`setup` asks for what it was not told on the command line — the WordPress
version to download, PHP, the database, the host name — and then:

1. **`--download`** fetches `wordpress-<version>.tar.gz` from wordpress.org and
   unpacks it into the project directory;
2. **`--install`** writes `wp-config.php` for the project's database, installs
   WordPress at `https://<host>`, installs and activates the WooCommerce
   plugin, and sets the permalink structure to `/%postname%/`.

Without questions:

```bash
madock setup --platform woocommerce --platform-version 6.8 --php 8.2 \
  --hosts shop.test --download --install --yes
```

The store is at `https://<host>`, the admin at `https://<host>/wp-admin`. The
admin login is the one madock uses for every platform's installer — the
`magento/admin_user`, `magento/admin_password` and `magento/admin_email`
settings, `admin` / `admin123` unless you changed them:

```bash
madock config:list | grep magento/admin_
```

Change the password after the first login, or set the keys before `--install`.

## An existing store

```bash
cd my-store                      # wp-config.php and wp-content/ are here
madock setup --platform woocommerce   # also starts the containers
madock db:import ~/Downloads/shop.sql.gz
```

See [Database](database.md) for import, export and synchronization with a
remote site.

Then point `wp-config.php` at the project's database:

| `wp-config.php` | Value |
|---|---|
| `DB_HOST` | `db` |
| `DB_NAME` | `db/database` — `db` by default |
| `DB_USER` | `db/user` — `db` by default |
| `DB_PASSWORD` | `db/password` — `db` by default |

`madock db:info` prints the real values. If the dump came from another host
name, replace it:

```bash
madock wp search-replace 'https://old.example.com' 'https://shop.test' --skip-columns=guid
madock wp cache flush
```

## WP-CLI

`madock wp` runs `wp` in the PHP container, in the project's working
directory, as `www-data`. Everything after it is WP-CLI's, `--help` included.

```bash
madock wp plugin list
madock wp plugin install query-monitor --activate
madock wp user create dev dev@example.com --role=administrator
madock wp option get siteurl
madock wp wc --help              # WooCommerce's own commands
```

## What the stack is

| | Default | Set at `setup` with |
|---|---|---|
| PHP | 8.2 | `--php` |
| Database | MariaDB 10.6 | `--db`, `--db-type` |
| Composer | 2 | `--composer` |
| Search engine | none | `--search-engine`, `--search-engine-version` |
| Redis, RabbitMQ | asked at setup | `--redis`, `--rabbitmq` |

Everything else is the same as for any PHP project:

- object cache in Redis or [Memcached](memcached.md) — enable the service, then
  install the matching WordPress drop-in;
- [cron](cron.md) — WordPress runs its own pseudo-cron on page views; to run it
  from the system cron instead, set `DISABLE_WP_CRON` in `wp-config.php` and add
  a job that calls `wp cron event run --due-now`;
- [Xdebug](xdebug_phpstorm.md), [database import and export](database.md),
  [media synchronization](media.md), [snapshots](snapshot.md);
- mail sent by WordPress lands in Mailpit, at `http://localhost:8025`.

---

**Back:** [Bring an existing project](deployment-guide.md) · **Next:** [Daily workflow](workflow.md)

**Related:** [Database](database.md) · [Cron](cron.md) · [Commands](commands.md#other-platforms) · [All pages](README.md)
