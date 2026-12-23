<img alt="Local development environment based on Docker" src="media/madock-logo.png" title="Madock" width="150"/>

# madock

A local development environment for web projects, built on Docker. Go to your project, answer a few questions, and it runs in the browser over HTTPS, with
its own PHP or Node.js version, its own database and its own settings. The next project runs beside it with different ones.

[![GoDoc](https://godoc.org/github.com/faradey/madock?status.svg)](https://godoc.org/github.com/faradey/madock)
[![Go Report Card](https://goreportcard.com/badge/github.com/faradey/madock)](https://goreportcard.com/report/github.com/faradey/madock)
[![GitHub release](https://img.shields.io/github/release/faradey/madock.svg)](https://github.com/faradey/madock/releases)
[![GitHub license](https://img.shields.io/github/license/faradey/madock.svg)](https://opensource.org/license/mit/)
[![GitHub issues](https://img.shields.io/github/issues/faradey/madock.svg)](https://github.com/faradey/madock/issues)

## Start in four steps

1. Install Docker and madock: [Installation](docs/installation.md) for macOS, Linux and Windows through WSL2.
2. Set up the project. This also starts it:

   ```shell
   cd <your_project>
   madock setup
   ```

3. Add its host name to `/etc/hosts`:

   ```
   127.0.0.1 <your_project>.test
   ```

4. Open it:

   ```shell
   madock open
   ```

New to madock? [How madock works](docs/how_it_works.md) takes a few minutes, and [Your first project](docs/first_project.md) goes from an empty directory
to a page in the browser.

## Documentation

**[All pages, in reading order](docs/README.md)**. The usual doors in:

| You want to | Read |
|---|---|
| run a site you already have | [Bring an existing project](docs/deployment-guide.md) |
| know the commands of every day | [Daily workflow](docs/workflow.md) |
| import a database | [Database](docs/database.md) |
| change a version or a setting | [Project configuration](docs/config.md) |
| debug | Xdebug with [PhpStorm](docs/xdebug_phpstorm.md) or [VS Code](docs/xdebug_vscode.md) |
| fix something that broke | [Troubleshooting](docs/troubleshooting.md) |
| look up a command or a setting | [Commands](docs/commands.md), [Configuration reference](docs/config_reference.md) |

## Supported platforms

[Magento 2](docs/magento.md), [Shopware](docs/shopware.md), [PrestaShop](docs/prestashop.md), [WooCommerce](docs/woocommerce.md),
[Shopify](docs/shopify.md), [BigCommerce](docs/bigcommerce.md), [Medusa.js](docs/medusa.md), [Saleor](docs/saleor.md),
[Spree Commerce](docs/spree.md), [Sylius](docs/sylius.md), and [any project of your own](docs/deployment-guide.md#custom-platform) in PHP, Node.js,
Python, Go or Ruby.

## What it does

- Runs several projects at once, each with its own versions, on one machine
- Keeps the settings [in the project](docs/config.md), so the whole team gets the same environment
- Offers MariaDB, MySQL, PostgreSQL and MongoDB, with phpMyAdmin, pgAdmin or Mongo Express
- Adds Redis, Valkey, [Memcached](docs/memcached.md), RabbitMQ, [Kafka](docs/kafka.md), Elasticsearch, OpenSearch,
  [Manticore Search](docs/manticore.md), Kibana and [Varnish](docs/varnish.md) by one command each
- Brings the [database](docs/database.md) and [media files](docs/media.md) from a remote server over SSH
- Takes [snapshots](docs/snapshot.md) of a project and [clones](docs/project_clone.md) it
- Runs [cron](docs/cron.md) and [background workers](docs/workers.md), and catches outgoing mail in Mailpit
- Reloads the browser as you save, [on macOS too](docs/macos-hmr.md)
- Cuts a project off from the internet with [isolation](docs/isolation.md)
- Works with scripts and AI assistants: [JSON output](docs/json_output.md), [quiet mode](docs/quiet_mode.md), an [MCP server](docs/mcp.md), and
  [an assistant in a container of its own](docs/ai_assistants.md)

## IDE plugin

[Madock Integration for JetBrains](https://plugins.jetbrains.com/plugin/31208-madock-integration) manages madock projects from PhpStorm and IntelliJ.

## Contributing

madock is written in Go. Build it from source as in [Installation](docs/installation.md), and turn on the repository's git hooks once:
`git config core.hooksPath .githooks`. They build the code and run the test suite before every push. The end-to-end suite is separate; see
[Testing madock](docs/testing.md).

## Donations

If you find it useful and want to invite us for a beer, just click on the donation button. Thanks!

[!["Buy Me A Coffee"](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/faradey)

## Resources

This project has been possible thanks to the following resources:

* [docker-magento](https://github.com/markoshust/docker-magento)
* [dockergento](https://github.com/ModestCoders/magento2-dockergento)

## License

[The MIT License](https://opensource.org/licenses/MIT), (c) faradey
