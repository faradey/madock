# Manticore Search

A full-text search server that needs far less memory than Elasticsearch or
OpenSearch: it is written in C++ and has no JVM. You talk to it in SQL over the
MySQL protocol, or in JSON and SQL over HTTP. It is off by default.

It is not a drop-in replacement for OpenSearch. An application that was written
for the OpenSearch or Elasticsearch API, Magento included, needs a module that
speaks to Manticore. Take it when your code asks for Manticore by name.

The service runs where OpenSearch can: on the custom, Magento 2, Shopware,
PrestaShop, WooCommerce and Sylius platforms. On the others `service:enable
manticore` is accepted, but no container starts.

## Turn it on

```bash
madock service:enable manticore
```

The command asks for the version and rebuilds the project. To answer in the same
line:

```bash
madock service:enable manticore --service-version 32.1.3
```

A search engine the project already runs stays on beside it. If you no longer
need it, turn it off and get its memory back:

```bash
madock service:disable opensearch
```

## Connect to it

| From | HTTP | MySQL protocol |
|---|---|---|
| The project's containers | `manticore:9308` | `manticore:9306` |
| Your machine | `127.0.0.1:<port>` | `127.0.0.1:<port>` |

The ports on your machine are allocated per project:

```bash
madock info:ports
```

`manticore` is HTTP and `manticore_mysql` is the MySQL protocol.

From PHP it is an ordinary PDO connection, with no user and no password:

```php
$manticore = new PDO('mysql:host=manticore;port=9306');
```

To look at it by hand, use the client that is in the container:

```bash
madock cli --service manticore mysql -h127.0.0.1 -P9306 -e "SHOW TABLES"
```

## Try it

Over HTTP, from your machine. Put the port of `manticore` in place of `17010`:

```bash
curl 'http://127.0.0.1:17010/sql?mode=raw' -d 'query=CREATE TABLE products (title text, price float)'
curl 'http://127.0.0.1:17010/sql?mode=raw' -d "query=INSERT INTO products (title, price) VALUES ('Red shirt', 19.9)"
curl 'http://127.0.0.1:17010/sql?mode=raw' -d "query=SELECT * FROM products WHERE MATCH('shirt')"
```

## Is it ready

The container has a health check: it sends a query and waits for the answer. A
script that starts the project and goes straight to indexing can ask the same:

```bash
curl -sf 'http://127.0.0.1:17010/sql?mode=raw' -d "query=SHOW STATUS LIKE 'uptime'"
```

It succeeds as soon as Manticore answers queries.

## Settings

| Key | Default | What it is |
|---|---|---|
| `search/manticore/enabled` | `false` | the service |
| `search/manticore/repository` | `manticoresearch/manticore` | the image |
| `search/manticore/version` | `32.1.3` | the image's tag |

There is no heap to size, and madock sets no memory limit. What it takes now is in
`madock memory manticore`. Its log is in `madock logs -s manticore`.

The image sends anonymous usage statistics to its vendor by default. madock turns
that off with `TELEMETRY=0`.

## Data

The tables are in the `manticore_vlm_<version>` volume. They survive `rebuild`,
`restart` and `stop`, and [snapshots](snapshot.md) and
[clones](project_clone.md) carry them.

The volume's name has the version in it, as with the other search engines.
Another version therefore starts empty, and you index again. The old volume
stays, so going back to the old version brings its tables back.

## Who can reach it

Manticore asks for no password: whoever reaches a port can read, change and drop
every table. That is why madock publishes both ports on `127.0.0.1` only, and
another computer cannot open them. With `ports/publish` set to `false` they are
not published at all, and with [isolation](isolation.md) the container has no way
out of the project's own network.

---

**Back:** [Apache Kafka](kafka.md) · **Next:** [Image packages](image_packages.md)

**Related:** [Project configuration](config.md) · [Search settings](config_reference.md#search) · [All pages](README.md)
