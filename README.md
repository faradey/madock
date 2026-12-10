<img alt="Local development environment based on Docker" src="media/madock-logo.png" title="Madock" width="150"/>

# madock
Local development environment based on Docker

Supported platforms: Magento2, Shopify, BigCommerce, Shopware, PrestaShop, WooCommerce, Medusa.js, Saleor, Spree Commerce, Sylius, Custom projects (PHP, Node.js, Python, Go, Ruby).

[![GoDoc](https://godoc.org/github.com/faradey/madock?status.svg)](https://godoc.org/github.com/faradey/madock)
[![Go Report Card](https://goreportcard.com/badge/github.com/faradey/madock)](https://goreportcard.com/report/github.com/faradey/madock)
[![GitHub release](https://img.shields.io/github/release/faradey/madock.svg)](https://github.com/faradey/madock/releases)
[![GitHub license](https://img.shields.io/github/license/faradey/madock.svg)](https://opensource.org/license/mit/)
[![GitHub issues](https://img.shields.io/github/issues/faradey/madock.svg)](https://github.com/faradey/madock/issues)

## Description
`madock` is a Docker-based local development environment for web projects across many languages and stacks — PHP, Node.js, Python, Go and Ruby. It ships first-class support for popular e-commerce and CMS platforms (Magento 2, Shopify, BigCommerce, Shopware, PrestaShop, WooCommerce, Medusa.js, Saleor, Spree Commerce, Sylius) and handles any custom project just as well.
This project is written in Golang and distributed under the MIT License.

## Key Features
* Automatic project setup
* Two or more projects can work simultaneously
* **Magento** as a separate service. Works by default. Learn [more](docs/magento.md)
* **Shopify** as a separate service. Learn [more](docs/shopify.md)
* **Custom project** as a separate service (PHP, Node.js, Python, Go, Ruby)
* **Shopware** as a separate service. Learn [more](docs/shopware.md)
* **PrestaShop** as a separate service. Learn [more](docs/prestashop.md)
* **WooCommerce** as a separate service (WordPress + WooCommerce + WP-CLI). Learn [more](docs/woocommerce.md)
* **Medusa.js** as a separate service (Node.js backend + auto-provisioned Next.js storefront + PostgreSQL + Redis, optional Meilisearch). Learn [more](docs/medusa.md)
* **Saleor** as a separate service (Python 3.12 + PostgreSQL + Redis + uvicorn, optional Celery worker and Saleor Dashboard). Learn [more](docs/saleor.md)
* **Spree Commerce** as a separate service (Ruby on Rails admin + auto-provisioned Next.js storefront + PostgreSQL + Redis, optional Sidekiq worker). Learn [more](docs/spree.md)
* **Sylius** as a separate service (PHP 8.3 / Symfony + MariaDB + Redis + Webpack Encore frontend pipeline, optional RabbitMQ for Messenger). Learn [more](docs/sylius.md)
* **BigCommerce** as a separate service with 4 SDK presets (Catalyst Next.js storefront, Stencil theme dev, PHP bigcommerce/api SDK, Node embedded app). Learn [more](docs/bigcommerce.md)
* Cron support
* Flexible configuration for each project
* Database import and export in two clicks
* Simple viewing of logs with one command
* Debug support
* Synchronization of the local database and media files with the dev site
* Multiple database engines: MariaDB, MySQL, PostgreSQL, MongoDB
* Admin UI: phpMyAdmin, pgAdmin, Mongo Express
* Additional services: redis, valkey, memcached, rabbitMQ, elasticsearch, Kibana, ioncube, xdebug, cron
* LiveReload. Learn [more](docs/livereload.md)
* HMR / file watching on macOS (Next.js, Chokidar, nodemon, vite, …). Learn [more](docs/macos-hmr.md)
* Mailpit (email testing tool for developers)
* Magento Cloud
* Composer patches in two clicks
* Magento Functional Testing Framework (MFTF). Learn [more](docs/mftf.md)
* Scopes. Learn [more](docs/scopes.md)
* Configuration in a project. Learn [more](docs/config.md)
* Snapshots. Learn [more](docs/snapshot.md)
* Isolation mode [more](docs/isolation.md)
* Varnish Cache [more](docs/varnish.md)
* Memcached [more](docs/memcached.md)
* Apache Kafka (KRaft, optional Kafbat UI) on the custom platform [more](docs/kafka.md)
* Custom commands [more](docs/custom_commands.md)
* Clone a project, from its current state or from a snapshot [more](docs/project_clone.md)
* MCP Server for AI assistants (Claude Code, Cursor, VS Code) [more](docs/mcp.md)
* A coding assistant in a container of its own: Claude Code, or opencode with a model you run yourself, sandboxed [more](docs/ai_assistants.md)
* Quiet mode for AI agents and scripts: Docker's progress output stays out of the agent's context; a failure shows its error, with a long log's bulk in a file (`-q`, or `output/quiet` as the default) [more](docs/quiet_mode.md)

## IDE Plugins

* [Madock Integration for JetBrains](https://plugins.jetbrains.com/plugin/31208-madock-integration) — PhpStorm / IntelliJ plugin for managing madock projects directly from the IDE

## Tested on
* Linux (Ubuntu 20.04)
* macOS (Monterey, Sonoma)
* Windows (10, 11) — via WSL2

## Installation

You need 5 things on your local machine: `git`, `docker`, `docker-compose`, `golang` and `madock`

_The new version 2 is not backwards compatible with version 1. 
If you have problems with version 2, you can use version 1.x temporarily as it is more stable. 
Version 1 does not receive any more improvements. 
To use version 1 you should switch to [master-1.x.x](https://github.com/faradey/madock/tree/master-1.x.x) branch_

### Option A — Download a prebuilt binary (recommended)

Each release ships a single self-contained binary on the [Releases page](https://github.com/faradey/madock/releases). Pick the one for your platform — no Go toolchain required.

| Platform | Asset |
|----------|-------|
| Mac (Apple Silicon, M1+) | `madock-darwin-arm64` |
| Mac (Intel) | `madock-darwin-amd64` |
| Linux x86_64 | `madock-linux-amd64` |
| Linux ARM | `madock-linux-arm64` |
| Windows (via WSL2) | `madock-linux-amd64` |

Every release also ships `SHA256SUMS`. To check the file you downloaded is the file that was published:

```shell
# from the directory holding the binary and SHA256SUMS
shasum -a 256 --ignore-missing -c SHA256SUMS
```

It answers "is this the published file", not "who built it" — the second question needs a signature, which these binaries do not yet carry.

> **Important:** the binary keeps its working data (`docker/`, `scripts/`, `projects/`, `aruntime/`) **next to itself** — these are auto-extracted on first run. Put the binary in a **dedicated, writable folder** (e.g. `~/.madock/`) and add it to your `PATH` via a symlink. Do **not** drop the real file straight into a system directory like `/opt/homebrew/bin` or `/usr/local/bin` — only the symlink goes there.

<details>
<summary>Mac — install the downloaded binary</summary>

```shell
# 1. Put the binary in a dedicated, writable folder
mkdir -p ~/.madock
mv ~/Downloads/madock-darwin-arm64 ~/.madock/madock     # Apple Silicon
# mv ~/Downloads/madock-darwin-amd64 ~/.madock/madock   # Intel

# 2. Make it executable
chmod +x ~/.madock/madock

# 3. Symlink into your $PATH (the real file stays in ~/.madock)
sudo ln -s ~/.madock/madock /opt/homebrew/bin/madock    # Apple Silicon
# sudo ln -s ~/.madock/madock /usr/local/bin/madock      # Intel

# 4. Check it works (first run auto-extracts docker/ and scripts/ into ~/.madock)
madock
```

Since v4.1.25 the macOS binaries are signed with our Developer ID and notarised by Apple, so they run without stripping the quarantine flag. Gatekeeper resolves the notarisation **online**: on a machine with no network, use the `.dmg` for your architecture instead — the ticket is stapled to it and verifies offline.

If macOS still blocks it: **System Settings → Privacy & Security → "Open Anyway"**.
</details>

<details>
<summary>Linux — install the downloaded binary</summary>

```shell
mkdir -p ~/.madock
mv ~/Downloads/madock-linux-amd64 ~/.madock/madock      # or madock-linux-arm64
chmod +x ~/.madock/madock
sudo ln -s ~/.madock/madock /usr/local/bin/madock       # real file stays in ~/.madock
madock                                                   # first run auto-extracts assets
```
</details>

<details>
<summary>Windows — install the downloaded binary</summary>

**madock on Windows runs inside WSL2.** Install
[WSL2](https://learn.microsoft.com/windows/wsl/install) and
[Docker Desktop](https://docs.docker.com/desktop/install/windows-install/) with the
WSL2 backend, then use the Linux binary `madock-linux-amd64` exactly as in the Linux
instructions above — inside WSL2 madock is a Linux program and behaves like one.

Keep your projects on the **Linux side** of WSL2 (`~/projects`, not `/mnt/c/...`).
Across the `/mnt/c` boundary file access is slow and file-change events do not
arrive, so watchers and rebuilds behave differently from everywhere else.

> A `madock-windows-amd64.exe` is published with each release, but running madock
> natively on Windows is **not supported and not tested**: it creates symlinks,
> which Windows permits only in Developer Mode or as administrator, and it renders
> the container user from the host account id, which on Windows is a SID rather
> than a number. Use WSL2.
</details>

### Option B — Build from source

> **Working on madock itself?** Turn on the repository's git hooks once:
> `git config core.hooksPath .githooks`. Before every push they build the code
> and run the test suite — about two seconds, no Docker needed. The end-to-end
> suite is separate and runs in a VM of its own; see [docs/testing.md](docs/testing.md).

Follow the installation steps for your system.
<details>
<summary>Mac</summary>

1. Install [Docker](https://docs.docker.com/docker-for-mac/install/)
2. Install [Golang](https://go.dev/doc/install)
3. Clone this repo and follow into folder "madock"
```
git clone git@github.com:faradey/madock.git
```
If you got error "git@github.com: Permission denied (publickey)." see [solution](https://docs.github.com/en/authentication/troubleshooting-ssh/error-permission-denied-publickey#verify-the-public-key-is-attached-to-your-account)

4. Go to the cloned directory
```shell
cd madock
```
5. Compile
```
Run command below for Apple M1

GOARCH=arm64 go build -o madock
```
```
Run command below for Apple Intel

go build -o madock
```
6. Add `madock` bin into your `$PATH`
```shell
Run command below for Apple M1

sudo ln -s absolute_path_to_your_madock_dir/madock /opt/homebrew/bin/
```
```shell
Run command below for Apple Intel

sudo ln -s absolute_path_to_your_madock_dir/madock /usr/local/bin/
```
7. Open a new terminal tab/window and check that `madock` works
```
which madock
madock
```
8. Optionally you can also apply these performance tweaks
    * [http://markshust.com/2018/01/30/performance-tuning-docker-mac](http://markshust.com/2018/01/30/performance-tuning-docker-mac)
</details>

<details>
<summary>Linux</summary>

1. Install docker
   * Install Docker on [Debian](https://docs.docker.com/engine/installation/linux/docker-ce/debian/)
   * Install Docker on [Ubuntu](https://docs.docker.com/engine/installation/linux/docker-ce/ubuntu/)
   * Install Docker on [CentOS](https://docs.docker.com/engine/installation/linux/docker-ce/centos/)
2. Configure permissions
   * [Manage Docker as a non-root user](https://docs.docker.com/install/linux/linux-postinstall/)
3. Install [Docker-compose](https://docs.docker.com/compose/install/)
4. Install [Golang](https://go.dev/doc/install)
5. Clone this repo and follow into folder "madock"
```
git clone git@github.com:faradey/madock.git
```
If you got error "git@github.com: Permission denied (publickey)." see [solution](https://docs.github.com/en/authentication/troubleshooting-ssh/error-permission-denied-publickey#verify-the-public-key-is-attached-to-your-account)

6. Compile
```
go build -o madock
```
7. Add `madock` bin into your `$PATH`
```
ln -s absolute_path_to_your_madock_dir/madock /usr/local/bin/
```
8. Open a new terminal tab/window and check that `madock` works
```
which madock
madock
```
</details>

## Project Setup
```shell
cd <your_project>
madock setup --download --install # for a new empty project with the clean Magento
madock setup # for an existing project
```

## Usage
### Start Application
```
madock start
madock composer install
sudo vim /etc/hosts
// Add -> 127.0.0.1 <your-domain>
```
### Workflow
See detailed documentation about development workflow with madock
IMPORTANT: Please, read all items before starting work.
* [Development Workflow](docs/workflow.md)

## More Documentation

* [Commands](docs/commands.md) — every command, with its options
* [Configuration reference](docs/config_reference.md) — every setting, with its default
* [Version matrix](docs/version_matrix.md) — which PHP, database and search engine go with which platform version (`madock matrix`)
* [Deployment Guide](docs/deployment-guide.md) (Setup existing projects on macOS, Linux, Windows)
* [JSON Output](docs/json_output.md)
* [VSCODE + Xdebug Setup](docs/xdebug_vscode.md)
* [PHPStorm + Xdebug Setup](docs/xdebug_phpstorm.md)
* [Docker images list](docs/docker_images.md)
* [Image packages](docs/image_packages.md) — add tools to an image, or own its package list
* [Customizations](docs/customizations.md)
* [Docker Compose override](docs/docker_compose_override.md)
* [Database import, export, synchronization, phpmyadmin](docs/database.md)
* [Media synchronization](docs/media.md)
* [Remote server (SSH) settings](docs/ssh_example.md) for database, media and file synchronization
* [Cron](docs/cron.md)
* [Workers](docs/workers.md) — long-running processes as services, any platform
* [ENV variables](docs/env.md)
* [Memcached](docs/memcached.md)
* [Apache Kafka](docs/kafka.md) — enabling it, connecting from the project and the host, topics, clients
* Kibana. URL http://{you_domain_name}/kibana
* Mailpit. Default URL http://localhost:8025
* [Store scopes](docs/store_scopes.md): website vs store
* [MCP Server](docs/mcp.md) (AI integration for Claude Code, Cursor, VS Code)

## Donations
If you find it useful and want to invite us for a beer, just click on the donation button. Thanks!

[!["Buy Me A Coffee"](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/faradey)

## Resources
This project has been possible thanks to the following resources:

* [docker-magento](https://github.com/markoshust/docker-magento)
* [dockergento](https://github.com/ModestCoders/magento2-dockergento)

## License

* [The MIT License](https://opensource.org/licenses/MIT)

## Copyright
(c) faradey
