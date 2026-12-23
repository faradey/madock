# madock documentation

Read it in order the first time: each page ends with a link to the next one. Later, come back
here and jump straight to what you need.

## Start here

1. [How madock works](how_it_works.md) — the five things to know before the first command
2. [Installation](installation.md) — macOS, Linux, Windows through WSL2
3. [Your first project](first_project.md) — from an empty directory to a page in the browser
4. [Bring an existing project](deployment-guide.md) — code from a repository, a database from a dump

## Your platform

What differs from one platform to the next: how a new project is created, the platform's own
commands, its usual problems.

| Platform | Page |
|---|---|
| Magento 2 | [Magento 2](magento.md), then [store scopes](store_scopes.md) and [MFTF](mftf.md) |
| Shopware | [Shopware](shopware.md) |
| PrestaShop | [PrestaShop](prestashop.md) |
| WooCommerce | [WooCommerce](woocommerce.md) |
| Shopify | [Shopify](shopify.md) |
| BigCommerce | [BigCommerce](bigcommerce.md) |
| Medusa.js | [Medusa.js](medusa.md) |
| Saleor | [Saleor](saleor.md) |
| Spree Commerce | [Spree Commerce](spree.md) |
| Sylius | [Sylius](sylius.md) |
| Your own PHP, Node.js, Python, Go or Ruby code | [Bring an existing project](deployment-guide.md#custom-platform) |

## Every day

5. [Daily workflow](workflow.md) — start, run commands, read logs, stop
6. [LiveReload](livereload.md) and [file watching on macOS](macos-hmr.md) — front-end work without pressing F5
7. [Database](database.md) — engines, import, export, a copy of the remote one
8. [Remote server over SSH](ssh_example.md) and [media files](media.md) — bring the rest of the site home
9. Debugging: [Xdebug with PhpStorm](xdebug_phpstorm.md), [Xdebug with VS Code](xdebug_vscode.md)

## Make it yours

10. [Project configuration](config.md) — where settings live and which one wins
11. [Scopes](scopes.md) — two environments for one project
12. [Custom commands](custom_commands.md) — your own `madock …`
13. Services: [cron](cron.md), [workers](workers.md), [Varnish](varnish.md), [Memcached](memcached.md), [Kafka](kafka.md), [Manticore Search](manticore.md)
14. Images and containers: [image packages](image_packages.md), [customizing Docker files](customizations.md), [Compose override](docker_compose_override.md)
15. [Isolation](isolation.md) — run code you do not trust yet

## Many projects at once

16. [Snapshots](snapshot.md) — a state to come back to
17. [Clone a project](project_clone.md) — a second copy next to the first

## Scripts, CI and AI assistants

18. [Environment variables](env.md), [JSON output](json_output.md), [quiet mode](quiet_mode.md)
19. [MCP server](mcp.md) and [assistants in a container](ai_assistants.md)

## When something breaks

20. [Troubleshooting](troubleshooting.md) — by what you see on the screen

## Reference

- [Commands](commands.md) — every command and option
- [Configuration reference](config_reference.md) — every setting and its default
- [Version matrix](version_matrix.md) — which versions go with which platform release
- [Docker images](docker_images.md) — what madock runs
- [Testing madock itself](testing.md) — for contributors
