# Configuration reference

Every setting madock has, with the value it has when nothing sets it. The list and the defaults are read
from the default configuration the binary carries, so this page and `madock config:list` name the same keys.

How configuration is stored, layered and changed is in [Project configuration](config.md). In short:

```bash
madock config:list                                  # what the project has now
madock config:set --name php/version --value 8.3    # for this project, on this machine
madock config:set --global --name proxy/max_body_size --value 512M   # for the machine
madock config:unset --name php/version              # back to what is underneath
madock rebuild                                      # apply
```

A key is a path into the XML: `php/ini/memory_limit` is `<php><ini><memory_limit>` in `config.xml`. A value in
the project's own `.madock/config.xml` wins over what `config:set` writes; that file is edited by hand.

Every service has a pair of keys this page does not repeat for each: `<service>/repository` is its Docker
image and `<service>/version` its tag. `setup` writes the versions that suit the platform; the
[version matrix](version_matrix.md) (`madock matrix`) says which.

Keys that are not in the defaults and are written per project:

| Key | What it is |
|---|---|
| `nginx/hosts/<code>/name` | A host name of the project. `<code>` is the website code it is served as; on Magento it reaches the application as `MAGE_RUN_CODE` |
| `language` | Language of a custom project: `php`, `nodejs`, `python`, `golang`, `ruby`, `none` |
| `python/version`, `go/version`, `ruby/version` | Version of that language on the custom platform |
| `custom_commands/<name>/alias`, `custom_commands/<name>/origin` | A command of your own — see [Custom commands](custom_commands.md) |
| `worker/<name>/…` | A long-running process — see [Workers](workers.md) |
| `cron/jobs/…` | The project's cron jobs — see [Cron](cron.md) |
| `spree/storefront/site_url` | Public URL of the Spree storefront. Empty is `https://<host>` |
| `sylius/install/fixture_suite` | Fixture suite the Sylius installer loads. Empty is `default` |
| `madock/min_version` | In `.madock/config.xml`: the oldest madock that may run the project |
| `path` | Directory of the project on this machine. Written by `setup`; not for editing |

## General

| Key | Default | What it is |
|---|---|---|
| `activeScope` | `default` | The scope the project runs as. Written by `scope:set` — see [Scopes](scopes.md) |
| `allow_destructive_commands` | `true` | Whether `project:remove`, `project:orphans --remove` and `prune --with-volumes` may run on this machine. Top level of the installation's `config.xml`, outside `<scopes>`; a project cannot set it — see [Project configuration](config.md#settings-that-belong-to-the-installation-not-the-project) |
| `name` | `default` | Name of the default scope. Not for editing |
| `output/quiet` | `false` | Hold back Docker's own output on the commands that have a quiet mode — see [Quiet mode](quiet_mode.md) |
| `platform` | `magento2` | What the project is: `magento2`, `shopware`, `shopify`, `bigcommerce`, `prestashop`, `woocommerce`, `medusa`, `saleor`, `spree`, `sylius`, `custom`. Written by `setup` |
| `workdir` | `/var/www/html` | Directory of the project's code inside the containers |
| `public_dir` | `public` | Web root, relative to `workdir`. `setup` sets it per platform (`pub` on Magento) |
| `composer_dir` | *(empty)* | Directory `madock composer` runs in, relative to `workdir`. Empty is `workdir` itself |
| `timezone` | `UTC` | Time zone of the containers |
| `cron/enabled` | `false` | Run the project's cron jobs. Written by `cron:enable` / `cron:disable` — see [Cron](cron.md) |
| `container_name_prefix` | `madock_` | Prefix of every container name: `<prefix><project>-<service>-1` |
| `isolation/enabled` | `false` | Put the project on an internal network with no route out — see [Isolation](isolation.md) |
| `ports/publish` | `true` | `false` publishes no port of the project on the host; the shared proxy is then the only way in |
| `permissions/umask/permissive` | `true` | Application containers run with umask `0002`, so files they create are group-writable and editable from the host. Not read by the application images of Saleor and Spree. `false` for a production-like setup |
| `restart_policy` | `no` | Docker restart policy of every service: `no`, `unless-stopped`, `always`, `on-failure` |

## Images

| Key | Default | What it is |
|---|---|---|
| `os/name` | `ubuntu` | Distribution of the images madock builds itself |
| `os/version` | `26.04` | Its release. Projects set up before 4.7.0 were pinned to `22.04` |
| `app/packages/default` | `locales curl wget ca-certificates software-properties-com…` | apt packages installed into the application image of a non-PHP project — see [Image packages](image_packages.md) |
| `app/packages/extra` | *(empty)* | Further apt packages for that image, installed after `default` |

## Web server

| Key | Default | What it is |
|---|---|---|
| `nginx/enabled` | `true` | `false` gives the project no web server at all: no container, no vhost, no block in the shared proxy — see [A project with no web server](config.md#a-project-with-no-web-server) |
| `nginx/repository` | `nginx` | Docker image of the project's own web server |
| `nginx/version` | `1.30.7` | its tag |
| `nginx/port/unsecure` | `80` | HTTP port the shared proxy listens on. Read from the installation's config. Leave it at `80`: the container publishes its port 80 whatever is set here, so with another value nothing answers |
| `nginx/port/secure` | `443` | HTTPS port the shared proxy listens on. Read from the installation's config. Leave it at `443`, for the same reason |
| `nginx/port/internal` | `80` | Port the project's nginx listens on inside its container. Leave it at `80`, for the same reason |
| `nginx/upstream/service` | *(empty)* | Service the project's nginx proxies to, for a project whose language is not PHP. Empty is the main service |
| `nginx/upstream/port` | *(empty)* | Port of that service. Empty is the main service's port |
| `nginx/max_body_size` | `2G` | Largest request body the project's nginx accepts. The shared proxy has its own limit, `proxy/max_body_size`, and the smaller one wins |
| `nginx/ssl/enabled` | `true` | Serve the project over HTTPS with a certificate from madock's own CA |
| `nginx/http/version` | `http2` | `http2` turns HTTP/2 on in the shared proxy; any other value leaves it off. Read from the installation's config |
| `nginx/run_type` | `website` | Magento: `MAGE_RUN_TYPE`, `website` or `store` — see [Store scopes](store_scopes.md) |
| `nginx/default_host_first_level` | `.test` | Ending of the host name `setup` proposes: `<project>.test` |
| `nginx/interface_ip` | *(empty)* | Address the shared proxy's ports are published on, with a trailing colon: `127.0.0.1:`. Empty is every interface |

## PHP

| Key | Default | What it is |
|---|---|---|
| `php/enabled` | `false` | The project has a PHP container. `setup` sets it for PHP platforms |
| `php/version` | `8.2` | PHP version |
| `php/composer/version` | `2` | Composer version: `1`, `2`, or an exact one |
| `php/composer/shared_home` | `true` | Share Composer's global install (`~/.composer`: `composer.json`, `vendor/`) with the machine. `false` gives the project its own |
| `php/composer/shared_cache` | `true` | Share Composer's download cache with the machine |
| `php/ini/memory_limit` | `756M` | `memory_limit` of web requests, passed by the vhost; the CLI is not changed — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/max_execution_time` | `18000` | `max_execution_time` of web requests, passed by the vhost; the CLI is not changed — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/post_max_size` | `80M` | `post_max_size` in `php.ini` — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/upload_max_filesize` | `50M` | `upload_max_filesize` in `php.ini` — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/max_input_vars` | `50000` | `max_input_vars` in `php.ini` — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/session_cookie_lifetime` | `2592000` | `session_cookie_lifetime` in `php.ini` — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/ini/session_gc_maxlifetime` | `1440` | `session_gc_maxlifetime` in `php.ini` — see [Limits, php.ini, memory and the proxy](config.md#limits-phpini-memory-and-the-proxy) |
| `php/fpm/max_children` | `40` | `pm.max_children`: the most workers php-fpm starts |
| `php/fpm/start_servers` | `2` | `pm.start_servers`: workers started at boot |
| `php/fpm/min_spare_servers` | `1` | `pm.min_spare_servers`: idle workers kept at least |
| `php/fpm/max_spare_servers` | `3` | `pm.max_spare_servers`: idle workers kept at most |
| `php/xdebug/version` | `3` | Xdebug version, exact: `3.4.4`. `setup` picks it for the PHP version |
| `php/xdebug/ide_key` | `PHPSTORM` | IDE key — see [Xdebug with PhpStorm](xdebug_phpstorm.md), [with VS Code](xdebug_vscode.md) |
| `php/xdebug/remote_host` | `host.docker.internal` | Host the debugger connects back to |
| `php/xdebug/enabled` | `false` | Xdebug is on. Written by `debug:enable` / `debug:disable` |
| `php/xdebug/mode` | `debug` | `debug`, or `profile` (written by `debug:profile:enable`) |
| `php/ioncube/enabled` | `false` | Install the ionCube loader |
| `php/sendmail/enabled` | `true` | PHP's `mail()` sends to the host and port below. `false` leaves it to the system sendmail |
| `php/sendmail/host` | `host.docker.internal` | SMTP host `mail()` sends to. The default is Mailpit on the host |
| `php/sendmail/port` | `1025` | Its port |
| `php/sendmail/from` | *(empty)* | Envelope sender. Empty by default: no address is right for every project. Set it and a plain `mail()` works; without it only callers that pass their own sender get through |
| `php/browser_libs` | `false` | Old name of `nodejs/embedded/browser_libs`, still read |
| `php/packages/default` | `locales curl wget ca-certificates software-properties-com…` | apt packages installed into the PHP image — see [Image packages](image_packages.md) |
| `php/packages/extra` | *(empty)* | Further apt packages, installed after `default` |
| `php/extensions/default` | `bcmath cli common curl dev fpm gd intl mbstring mysql soa…` | PHP extensions installed (`php<version>-<name>`) |
| `php/extensions/extra` | *(empty)* | Further extensions, installed after `default` |

## Database

| Key | Default | What it is |
|---|---|---|
| `db/enabled` | `true` | The project has a database container. `false` for a project that uses none, or another project's |
| `db/type` | `mysql` | `mysql` (MySQL and MariaDB), `postgresql` or `mongodb` — see [Database](database.md) |
| `db/memory` | `768M` | Memory budget of the database engine, divided between its buffers |
| `db/flush_log_at_trx_commit` | `0` | `innodb_flush_log_at_trx_commit`. `0` is fast and loses up to a second of commits when the machine crashes; `1` makes every commit durable |
| `db/repository` | `mariadb` | Docker image: `mariadb`, `mysql`, `postgres`, `mongo` |
| `db/root_password` | `password` | Password of the database's root account |
| `db/user` | `db` | Application account |
| `db/password` | `db` | Its password |
| `db/database` | `db` | Database name |
| `db/phpmyadmin/enabled` | `false` | Run phpMyAdmin for this database, at `https://<host>/phpmyadmin` |
| `db/phpmyadmin/repository` | `phpmyadmin/phpmyadmin` | Docker image of the service |
| `db/phpmyadmin/version` | `5.2.1` | its tag |
| `db/pgadmin/enabled` | `false` | Run pgAdmin (PostgreSQL) |
| `db/pgadmin/repository` | `dpage/pgadmin4` | Docker image of the service |
| `db/pgadmin/version` | `9.17` | its tag |
| `db/pgadmin/email` | `admin@admin.com` | pgAdmin login |
| `db/pgadmin/password` | `admin` | pgAdmin password |
| `db/mongo_express/enabled` | `false` | Run Mongo Express (MongoDB) |
| `db/mongo_express/repository` | `mongo-express` | Docker image of the service |
| `db/mongo_express/version` | `1.0.2` | its tag |
| `db2/enabled` | `false` | A second database container, always MySQL or MariaDB |
| `db2/repository` | `mariadb` | Not read: the second database uses the image of the first, `db/repository` and `db/version` |
| `db2/root_password` | `password` | Root password of the second database |
| `db2/user` | `db` | Its application account |
| `db2/password` | `db` | Its password |
| `db2/database` | `db` | Its database name |
| `db2/phpmyadmin/enabled` | `false` | Run phpMyAdmin for the second database |
| `db2/phpmyadmin/repository` | `phpmyadmin/phpmyadmin` | Docker image of the service |
| `db2/phpmyadmin/version` | `5.2.1` | its tag |

## Node.js

| Key | Default | What it is |
|---|---|---|
| `nodejs/enabled` | `false` | A Node.js container of its own, running the project's node process — see [Node.js in two places](config.md#nodejs-in-two-places-and-they-are-different-questions) |
| `nodejs/embedded/enabled` | `false` | Install Node.js inside the application container, for build steps |
| `nodejs/embedded/browser_libs` | `false` | Install the libraries a headless browser needs into the application container |
| `nodejs/repository` | `node` | Docker image of the service |
| `nodejs/version` | `18.15.0` | Node.js version, shared by both |
| `nodejs/env` | `development` | Which `package.json` script the container starts: `dev` for `development`, `start` for `production`. Not exported as `NODE_ENV` |
| `nodejs/script` | *(empty)* | What the Node container runs. Empty picks `dev` or `start` from `package.json` by `nodejs/env` |
| `nodejs/script_type` | `auto` | How to read `nodejs/script`: `auto`, `package`, `command` |
| `nodejs/browser_libs` | `false` | Install the libraries a headless browser needs into the Node container |
| `nodejs/debug/enabled` | `false` | Start node with the inspector, for an IDE to attach |
| `nodejs/debug/break` | `false` | Stop on the first line until a debugger attaches. For a startup problem only: the container looks hung otherwise |
| `nodejs/yarn/enabled` | `false` | Install Yarn |
| `nodejs/yarn/version` | `1.22.19` | Not read: the image installs the newest Yarn 1 |
| `nodejs/packages/extra` | *(empty)* | apt packages added to the Node image |
| `nodejs/npm/default` | `grunt-cli` | npm packages installed globally wherever node is. Empty it to install none |
| `nodejs/npm/extra` | *(empty)* | Further global npm packages, installed after `default` |

## Search

| Key | Default | What it is |
|---|---|---|
| `search/elasticsearch/enabled` | `false` | Run Elasticsearch |
| `search/elasticsearch/memory_limit` | `2512m` | Memory limit of the container. Has to be well above the heap |
| `search/elasticsearch/heap` | `800m` | JVM heap |
| `search/elasticsearch/repository` | `elasticsearch` | Docker image of the service |
| `search/elasticsearch/version` | `8.11.4` | its tag |
| `search/elasticsearch/dashboard/enabled` | `false` | Run Kibana, at `https://<host>/kibana` |
| `search/elasticsearch/dashboard/repository` | `kibana` | Docker image of the service |
| `search/opensearch/enabled` | `false` | Run OpenSearch |
| `search/opensearch/memory_limit` | `2512m` | Memory limit of the container. Has to be well above the heap |
| `search/opensearch/heap` | `1g` | JVM heap |
| `search/opensearch/repository` | `opensearchproject/opensearch` | Docker image of the service |
| `search/opensearch/version` | `2.19.1` | its tag |
| `search/opensearch/dashboard/enabled` | `false` | Run OpenSearch Dashboards |
| `search/opensearch/dashboard/repository` | `opensearchproject/opensearch-dashboards` | Docker image of the service |
| `search/meilisearch/enabled` | `false` | Run Meilisearch — see [Medusa](medusa.md) |
| `search/meilisearch/repository` | `getmeili/meilisearch` | Docker image of the service |
| `search/meilisearch/version` | `1.11.3` | its tag |
| `search/meilisearch/master_key` | `masterKey` | Meilisearch master key |
| `search/manticore/enabled` | `false` | Run Manticore Search — see [Manticore Search](manticore.md) |
| `search/manticore/repository` | `manticoresearch/manticore` | Docker image of the service |
| `search/manticore/version` | `32.1.3` | its tag |

## Cache and queues

| Key | Default | What it is |
|---|---|---|
| `redis/enabled` | `false` | Run Redis |
| `redis/repository` | `redis` | Docker image of the service |
| `redis/version` | `7.2.3` | its tag |
| `redis/persist` | `false` | Keep Redis's data in a named volume, so it survives a recreated container and is carried by snapshots and clones |
| `redis/maxmemory` | *(empty)* | Redis `maxmemory`: `256mb`, `1gb`. Empty is no limit |
| `redis/maxmemory_policy` | *(empty)* | Redis `maxmemory-policy`: `allkeys-lru`, `volatile-lru`, … |
| `valkey/enabled` | `false` | Run Valkey instead of Redis |
| `valkey/repository` | `valkey/valkey` | Docker image of the service |
| `valkey/version` | `8.1.3` | its tag |
| `valkey/persist` | `false` | Keep Valkey's data in a named volume |
| `memcached/enabled` | `false` | Run Memcached — see [Memcached](memcached.md) |
| `memcached/repository` | `memcached` | Docker image of the service |
| `memcached/version` | `1.6.39-alpine` | its tag |
| `memcached/memory` | `256` | Memory, megabytes |
| `memcached/max_connections` | `1024` | Simultaneous connections |
| `rabbitmq/enabled` | `false` | Run RabbitMQ |
| `rabbitmq/repository` | `rabbitmq` | Docker image of the service |
| `rabbitmq/version` | `3.12.10` | its tag |
| `rabbitmq/persist` | `false` | Keep RabbitMQ's data in a named volume, with a fixed host name |
| `rabbitmq/user` | `guest` | RabbitMQ account |
| `rabbitmq/password` | `guest` | Its password |
| `artemis/enabled` | `false` | Run ActiveMQ Artemis |
| `artemis/repository` | `apache/activemq-artemis` | Docker image of the service |
| `artemis/version` | `2.42.0` | its tag |
| `artemis/user` | `artemis` | Artemis account |
| `artemis/password` | `artemis` | Its password |
| `kafka/enabled` | `false` | Run Apache Kafka, one node in KRaft mode, on the custom platform — see [Apache Kafka](kafka.md) |
| `kafka/repository` | `apache/kafka` | Docker image of the service |
| `kafka/version` | `4.4.0` | its tag |
| `kafka/heap` | `512m` | JVM heap, `-Xmx` and `-Xms` both |
| `kafka/auto_create_topics` | `true` | Create a topic the first time something writes to it |
| `kafka/ui/enabled` | `false` | Run Kafbat UI: topics, messages, consumer groups |
| `kafka/ui/repository` | `kafbat/kafka-ui` | Docker image of the service |
| `kafka/ui/version` | `v1.5.1` | its tag |
| `varnish/enabled` | `false` | Run Varnish in front of nginx — see [Varnish](varnish.md) |
| `varnish/repository` | `varnish` | Docker image of the service |
| `varnish/version` | `7.5.0` | its tag |
| `varnish/config_file` | `default.vcl` | Path of the VCL file, from the root of the project, without a leading slash |
| `varnish/size` | `1G` | Cache storage, `VARNISH_SIZE`. A ceiling, not memory reserved at start |

## Workers

| Key | Default | What it is |
|---|---|---|
| `worker/enabled` | `false` | Run the long-running processes listed under `worker` as services — see [Workers](workers.md) |
| `worker/user` | *(empty)* | User they run as. Usually needed on PHP images |

## Remote server

Where `remote:sync:db`, `remote:sync:media` and `remote:sync:file` copy from.

| Key | Default | What it is |
|---|---|---|
| `ssh/mount` | `true` | Mount your `~/.ssh` read-only into the application containers, so Composer and git reach private repositories. `false` for code that must not read those keys |
| `ssh/auth_type` | `key` | How `remote:sync:*` logs in: `key` or `password` — see [Remote server](ssh_example.md) |
| `ssh/host` | *(empty)* | The remote server |
| `ssh/port` | `22` | Its SSH port |
| `ssh/username` | *(empty)* | Login on it |
| `ssh/key_path` | *(empty)* | Private key file |
| `ssh/password` | *(empty)* | Password, for `auth_type` `password` |
| `ssh/site_root_path` | *(empty)* | Directory of the site on the remote server |

## Snapshots and clones

| Key | Default | What it is |
|---|---|---|
| `snapshot/engine` | `tar` | What `snapshot:*` and `project:clone` copy the data with. `tar` archives it; another value is an engine a build registers — see [Snapshots](snapshot.md) |
| `snapshot/live` | `auto` | `auto`: an engine whose snapshot is atomic keeps the project running. `stop`: the project is stopped for every snapshot |
| `snapshot/keep` | `0` | Snapshots the project holds; older ones are removed after each `snapshot:create`. `0` is no limit |
| `clone/muted` | `false` | `true` on a copy that must not act as its source: cron off, `mail()` to Mailpit. Set by `project:clone --muted` — see [Clone a project](project_clone.md) |

## Magento

The admin account keys are also what the installers of WooCommerce, PrestaShop and Sylius create their admin with. PrestaShop signs in with the email.

| Key | Default | What it is |
|---|---|---|
| `magento/admin_first_name` | `admin` | Admin account the installer creates: first name |
| `magento/admin_last_name` | `admin` | Last name |
| `magento/admin_email` | `admin@admin.com` | Email |
| `magento/admin_user` | `admin` | Login. The WooCommerce and Sylius installers use it too |
| `magento/admin_password` | `admin123` | Password |
| `magento/admin_frontname` | `admin` | Admin URL path |
| `magento/locale` | `en_US` | Locale the installer sets |
| `magento/currency` | `USD` | Currency the installer sets |
| `magento/timezone` | `America/Chicago` | Time zone the installer sets |
| `magento/mftf/enabled` | `false` | Run the Selenium container for MFTF — see [MFTF](mftf.md) |
| `magento/mftf/selenium/repository` | `selenium/standalone-chrome` | Docker image of the service |
| `magento/mftf/selenium/version` | `151.0` | its tag |
| `magento/mftf/admin_user` | `admin` | Admin account MFTF logs in as |
| `magento/mftf/otp_shared_secret` | `MFZWIZTHNBVGW3D2` | Two-factor shared secret for that account |
| `magento/cloud/enabled` | `false` | Install the Magento Cloud CLI (`madock cloud`) |
| `magento/cloud/username` | *(empty)* | Magento Cloud login |
| `magento/cloud/password` | *(empty)* | Its password |
| `magento/cloud/project_name` | *(empty)* | Magento Cloud project id |
| `magento/n98magerun/enabled` | `false` | Install n98-magerun2 (`madock n98`) |

## Shopware

| Key | Default | What it is |
|---|---|---|
| `shopware/messenger/enabled` | `false` | Run a `messenger:consume` worker container — see [Shopware](shopware.md) |
| `shopware/messenger/memory_limit` | `512M` | `--memory-limit`: the worker exits past it, and is restarted only when `restart_policy` is set to do so |
| `shopware/messenger/time_limit` | `3600` | `--time-limit`, seconds |
| `shopware/cli/enabled` | `false` | Install shopware-cli (`madock shopware:cli`) |
| `shopware/cli/version` | `0.17.3` | shopware-cli version |

## Medusa

| Key | Default | What it is |
|---|---|---|
| `medusa/storefront/enabled` | `true` | Run the Next.js storefront container — see [Medusa](medusa.md) |
| `medusa/storefront/repository` | `node` | Docker image of the service |
| `medusa/storefront/version` | `20.18.0` | its tag |
| `medusa/storefront/path` | `storefront` | Storefront directory, relative to the project |
| `medusa/storefront/workdir` | `/var/www/html/storefront` | The same directory inside the container |
| `medusa/storefront/region` | `gb` | Default region of the storefront |
| `medusa/storefront/git_url` | `https://github.com/medusajs/nextjs-starter-medusa.git` | Repository of the storefront; set it to use a fork of the Next.js starter |

## Saleor

| Key | Default | What it is |
|---|---|---|
| `saleor/dashboard/enabled` | `false` | Run Saleor Dashboard — see [Saleor](saleor.md) |
| `saleor/dashboard/repository` | `ghcr.io/saleor/saleor-dashboard` | Docker image of the service |
| `saleor/dashboard/version` | `3.23` | its tag |
| `saleor/dashboard/api_url` | `https://loc.local.test/graphql/` | GraphQL endpoint the dashboard talks to |
| `saleor/worker/enabled` | `false` | Run a Celery worker |

## Spree

| Key | Default | What it is |
|---|---|---|
| `spree/sidekiq/enabled` | `false` | Run a Sidekiq worker — see [Spree](spree.md) |
| `spree/storefront/enabled` | `true` | Run the Next.js storefront container |
| `spree/storefront/repository` | `node` | Docker image of the service |
| `spree/storefront/version` | `22.20.0` | its tag |
| `spree/storefront/path` | `storefront` | Storefront directory, relative to the project |
| `spree/storefront/workdir` | `/var/www/html/storefront` | The same directory inside the container |
| `spree/storefront/country` | `us` | Default country of the storefront |
| `spree/storefront/locale` | `en` | Default locale |
| `spree/storefront/store_name` | `Spree Store` | Store name shown by the storefront |
| `spree/storefront/git_url` | `https://github.com/spree/storefront.git` | Repository of the storefront; set it to use a fork |

## Sylius

| Key | Default | What it is |
|---|---|---|
| `sylius/messenger/enabled` | `false` | Run a `messenger:consume` worker container — see [Sylius](sylius.md) |
| `sylius/messenger/memory_limit` | `256M` | `--memory-limit` |
| `sylius/messenger/time_limit` | `3600` | `--time-limit`, seconds |
| `sylius/encore/enabled` | `false` | Run a Webpack Encore watcher container |

## The shared proxy

One proxy serves every project on the machine, so these are read from the installation's config only: set them with `madock config:set --global`, apply with `madock proxy:reload`. Without `--global` a `proxy/` key is written into the project and changes nothing.

| Key | Default | What it is |
|---|---|---|
| `proxy/enabled` | `true` | Start the shared proxy with the project. `false` leaves it alone |
| `proxy/nginx/repository` | `nginx` | Docker image of the shared proxy |
| `proxy/nginx/version` | `1.30.7` | its tag |
| `proxy/worker/processes` | `2` | `worker_processes` |
| `proxy/worker/rlimit_nofile` | `200000` | `worker_rlimit_nofile` |
| `proxy/worker/connections` | `4096` | `worker_connections` |
| `proxy/server_names_hash/bucket_size` | `128` | Raise it when nginx refuses a long host name |
| `proxy/server_names_hash/max_size` | `1024` | Raise it with many host names on one machine |
| `proxy/ssl/protocols` | `TLSv1.2 TLSv1.3` | `ssl_protocols` |
| `proxy/ssl/ciphers` | `ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256…` | `ssl_ciphers`, colon-separated |
| `proxy/timeout/connect` | `60` | `proxy_connect_timeout`, seconds |
| `proxy/timeout/send` | `300` | `proxy_send_timeout`, seconds |
| `proxy/timeout/read` | `300` | `proxy_read_timeout`, seconds: the longest a request through the proxy waits for an answer |
| `proxy/gzip/enabled` | `true` | Compress responses |
| `proxy/rate_limit/enabled` | `true` | Limit requests per client address |
| `proxy/rate_limit/rate` | `50` | Requests a second allowed per address |
| `proxy/rate_limit/burst` | `200` | Requests above the rate that are let through before the limit applies |
| `proxy/conn_limit/enabled` | `true` | Limit simultaneous connections per client address |
| `proxy/conn_limit/per_ip` | `100` | Connections allowed per address |
| `proxy/max_body_size` | `128M` | Largest request body the proxy accepts |
| `proxy/livereload/publish` | `true` | Publish the LiveReload port (35729) on the host — see [LiveReload](livereload.md) |
| `proxy/vite/publish` | `true` | Publish the Vite port (5173) on the host |
| `proxy/mailpit/enabled` | `true` | Run Mailpit, which catches the mail every project sends |
| `proxy/mailpit/interface_ip` | `127.0.0.1:` | Address Mailpit's web interface is published on. It has no login and shows every project's mail, so the default is loopback. Empty is every interface |
| `proxy/mailpit/repository` | `axllent/mailpit` | Docker image of Mailpit |
| `proxy/mailpit/version` | `v1.31.0` | its tag |

## Monitoring

| Key | Default | What it is |
|---|---|---|
| `grafana/enabled` | `false` | Run Grafana with Prometheus, Loki and Promtail, at `https://<host>/grafana` |
| `grafana/repository` | `grafana/grafana` | Docker image of the service |
| `grafana/version` | `11.1.5` | its tag |
| `grafana/loki/repository` | `grafana/loki` | Docker image of the service |
| `grafana/loki/version` | `2.9.10` | its tag |
| `grafana/promtail/repository` | `grafana/promtail` | Docker image of the service |
| `grafana/promtail/version` | `2.9.10` | its tag |
| `grafana/prometheus/repository` | `prom/prometheus` | Docker image of the service |
| `grafana/prometheus/version` | `v3.14.0` | its tag |
| `grafana/mysqld_exporter/repository` | `prom/mysqld-exporter` | Docker image of the service |
| `grafana/mysqld_exporter/version` | `v0.20.0` | its tag |
| `grafana/rabbitmq_exporter/repository` | `kbudde/rabbitmq-exporter` | Docker image of the service |
| `grafana/rabbitmq_exporter/version` | `1.0.0` | its tag |
| `grafana/auth/enabled` | `false` | Ask for a login. Off by default: anyone who reaches Grafana is an administrator |
| `grafana/auth/user` | *(empty)* | Grafana login |
| `grafana/auth/password` | *(empty)* | Its password |
| `grafana/plugins` | `grafana-clock-panel 3.2.4` | Plugins installed into the Grafana image, each with its version |
| `grafana/redis_plugins` | `redis-datasource 2.2.0` | Plugins added when Redis is enabled |
| `grafana/logs/paths/all` | `/var/log/*log` | Log files Promtail ships to Loki, per job. Add a path of your own by adding a key |
| `grafana/logs/paths/system` | `/var/log/system.log` | The `system` job |
| `grafana/logs/paths/exception` | `/var/log/exception.log` | The `exception` job |
| `grafana/logs/paths/debug` | `/var/log/debug.log` | The `debug` job |
| `grafana/logs/paths/web` | `/var/log/madock/*.log` | The `web` job |

## AI assistants

| Key | Default | What it is |
|---|---|---|
| `claude/enabled` | `false` | Add a container with Claude Code — see [AI assistants](ai_assistants.md) |
| `claude/nodejs_repository` | `node` | Image it is built from |
| `claude/nodejs_version` | `22.19.0` | its tag |
| `opencode/enabled` | `false` | Add the opencode sandbox — see [AI assistants](ai_assistants.md#opencode) |
| `opencode/version` | `2.2.5` | opencode version |
| `opencode/nodejs_repository` | `node` | Image it is built from |
| `opencode/nodejs_version` | `22.19.0` | its tag |
| `opencode/base_url` | `http://host.docker.internal:8080/v1` | OpenAI-compatible endpoint of the model |
| `opencode/model` | `gpt-oss-20b-64k` | Model name sent to the endpoint |
| `opencode/context` | `65536` | The model's context window, tokens |
| `opencode/output` | `8192` | The most tokens it may answer with |
| `opencode/agents_file` | *(empty)* | Your own instructions file for the model. Empty uses madock's default |

---

**Back:** [Commands](commands.md) · **Next:** [Version matrix](version_matrix.md)

**Related:** [Project configuration](config.md) · [Scopes](scopes.md) · [Customizing Docker files](customizations.md) · [All pages](README.md)
