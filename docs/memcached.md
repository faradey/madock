# Memcached

A plain in-memory cache server, off by default. Enable it when the application
expects Memcached specifically — Magento session storage, a legacy PrestaShop or
WooCommerce cache backend, a framework whose driver list has no Redis.

For anything new, prefer Redis or Valkey: they cover the same ground, madock
already ships them, and they can persist. Memcached is here for the code that asks
for it by name.

## Turn it on

```bash
madock service:enable memcached
madock service:disable memcached
```

Both commands rebuild the project. Enabling it also rebuilds the PHP image,
because the `php-memcached` extension is installed only while the service is on.

## Connect to it

The host is `memcached`, the port `11211`. The port is not published to your
machine: the other containers of the project reach it by the service name.

For example Magento's session storage, in `app/etc/env.php`:

```php
'session' => [
    'save' => 'memcached',
    'save_path' => 'memcached:11211',
],
```

## Version and memory

| Key | Default | What it is |
|---|---|---|
| `memcached/version` | `1.6.39-alpine` | the image's tag |
| `memcached/memory` | `256` | cache size in megabytes, `-m` |
| `memcached/max_connections` | `1024` | connections at the same time, `-c` |
| `memcached/repository` | `memcached` | the image |

```bash
madock config:set --name memcached/memory --value 512
madock rebuild
```

`service:enable` asks for the version. To answer in the same line:

```bash
madock service:enable memcached --service-version 1.6.39-alpine
```

## The PHP extension

`php{version}-memcached` is installed into the PHP image while the service is
enabled, and left out otherwise. The install is tolerant of a missing package —
ondrej's repository lags a release or two behind for the newest PHP versions, and
a hard failure there would break the image build for everyone. If `php -m` does
not list `memcached` after a rebuild, that package is not published for your PHP
version yet; pin an older PHP version or wait for the repository to catch up.

PHP has two separate extensions: `memcached` (libmemcached-based, what
madock installs, what Magento uses) and the older `memcache`. They are not
interchangeable.

## With isolation

With `isolation/enabled` the container joins the `isolated` network alongside the
rest of the stack, so nothing outside the project can reach it. See
[Isolation](isolation.md).

---

**Back:** [Varnish](varnish.md) · **Next:** [Apache Kafka](kafka.md)

**Related:** [Project configuration](config.md) · [Magento 2](magento.md) · [All pages](README.md)
