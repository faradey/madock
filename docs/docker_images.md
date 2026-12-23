# Docker images

What madock runs, and where each image comes from. The default version of every image is in the
[configuration reference](config_reference.md); which version suits which platform is in the [version matrix](version_matrix.md).

To use another image or tag, set `<service>/repository` and `<service>/version`:

```bash
madock config:set --name=redis/version --value=8.2
madock rebuild
```

## Built by madock

These are built on your machine from Dockerfiles, so the language version is a setting and you can
[add packages](image_packages.md).

| Container | Based on | Version |
|---|---|---|
| PHP | Ubuntu | `php/version` |
| Python | Ubuntu; for Saleor [python](https://hub.docker.com/_/python) | `python/version` |
| Ruby | Ubuntu; for Spree [ruby](https://hub.docker.com/_/ruby) | `ruby/version` |
| Go | [golang](https://hub.docker.com/_/golang) | `go/version` |
| Node.js | [node](https://hub.docker.com/_/node) | `nodejs/version` |
| No language | Ubuntu | `os/version` |

## Web server and cache

| Service | Image |
|---|---|
| Nginx, the project's and the shared proxy | [nginx](https://hub.docker.com/_/nginx) |
| Varnish | [varnish](https://hub.docker.com/_/varnish) |
| Redis | [redis](https://hub.docker.com/_/redis) |
| Valkey | [valkey/valkey](https://hub.docker.com/r/valkey/valkey) |
| Memcached | [memcached](https://hub.docker.com/_/memcached) |

## Databases

| Service | Image |
|---|---|
| MariaDB | [mariadb](https://hub.docker.com/_/mariadb) |
| MySQL | [mysql](https://hub.docker.com/_/mysql) |
| PostgreSQL | [postgres](https://hub.docker.com/_/postgres) |
| MongoDB | [mongo](https://hub.docker.com/_/mongo) |
| phpMyAdmin | [phpmyadmin](https://hub.docker.com/_/phpmyadmin) |
| pgAdmin | [dpage/pgadmin4](https://hub.docker.com/r/dpage/pgadmin4) |
| Mongo Express | [mongo-express](https://hub.docker.com/_/mongo-express) |

## Search

| Service | Image |
|---|---|
| OpenSearch | [opensearchproject/opensearch](https://hub.docker.com/r/opensearchproject/opensearch) |
| OpenSearch Dashboards | [opensearchproject/opensearch-dashboards](https://hub.docker.com/r/opensearchproject/opensearch-dashboards) |
| Elasticsearch | [elasticsearch](https://hub.docker.com/_/elasticsearch) |
| Kibana | [kibana](https://hub.docker.com/_/kibana), at `https://<host>/kibana/` |
| Manticore Search | [manticoresearch/manticore](https://hub.docker.com/r/manticoresearch/manticore) |

OpenSearch Dashboards and Kibana have the version of their engine. They run on the host's own architecture, except where the vendor published amd64 only:
Dashboards 1.0 and Kibana before 7.16 are emulated on an arm64 machine.

## Messages

| Service | Image |
|---|---|
| RabbitMQ | [rabbitmq](https://hub.docker.com/_/rabbitmq) |
| Apache Kafka | [apache/kafka](https://hub.docker.com/r/apache/kafka), see [Apache Kafka](kafka.md) |
| Mailpit, the mail the projects send | [axllent/mailpit](https://hub.docker.com/r/axllent/mailpit), at <http://localhost:8025> |

## Monitoring

`madock service:enable grafana` adds a set of containers and opens at `https://<host>/grafana/`:

| Image | What it does |
|---|---|
| [grafana/grafana](https://hub.docker.com/r/grafana/grafana) | the dashboards |
| [grafana/loki](https://hub.docker.com/r/grafana/loki), [grafana/promtail](https://hub.docker.com/r/grafana/promtail) | collect the logs |
| [prom/prometheus](https://hub.docker.com/r/prom/prometheus) | collects the metrics |
| [prom/mysqld-exporter](https://hub.docker.com/r/prom/mysqld-exporter), [kbudde/rabbitmq-exporter](https://hub.docker.com/r/kbudde/rabbitmq-exporter) | read them from the database and from RabbitMQ |

The dashboards are ready: application logs, the database, Redis, RabbitMQ.

## Tests

[selenium/standalone-chrome](https://hub.docker.com/r/selenium/standalone-chrome) is the browser of [MFTF](mftf.md).

---

**Back:** [Version matrix](version_matrix.md) · **Next:** [Testing madock itself](testing.md)

**Related:** [Image packages](image_packages.md) · [Configuration reference](config_reference.md) · [All pages](README.md)
