# Bring an existing project

You have a project that already lives somewhere: the code in a repository, a database on a server.
This page brings it to your machine. The steps are the same for every platform; only the last one, telling
the application its new address, differs.

**You need** madock [installed](installation.md) and, better, [your first project](first_project.md) behind you: it
explains what each step does.

## 1. The code

```bash
git clone <repository-url> shop
cd shop
```

The directory's name becomes the project's name. No periods, no spaces.

## 2. The environment

```bash
madock setup
```

madock looks at the code, says what it found (`Detected: magento2 2.4.8`) and proposes versions that suit
it. Compare them with the server's, the PHP and the database above all, and change what differs. `setup`
ends with the containers built and running.

If the repository already has a `.madock/config.xml`, somebody on the team has described the environment
there, and its settings win over what you answer. `setup` then says that `config.xml` already exists and asks
whether to continue: answer `y`, because Enter alone means no. See [Project configuration](config.md).

## 3. The host name

```bash
echo "127.0.0.1 shop.test" | sudo tee -a /etc/hosts
```

Use the name you gave in `setup`; `madock info` prints it. On Windows the file is
`C:\Windows\System32\drivers\etc\hosts`.

## 4. The dependencies

```bash
madock composer install
```

Composer runs inside the container, with the project's PHP. For a private repository it uses your own
`auth.json` and SSH keys.

## 5. The database

From a file, `.sql` or `.sql.gz`:

```bash
madock db:import path/to/dump.sql.gz
```

Or straight from the server, once it is described in the settings as
[Remote server over SSH](ssh_example.md) shows:

```bash
madock remote:sync:db
madock db:import
```

More in [Database](database.md); for product images and uploads see [Media files](media.md).

## 6. The new address

The dump still holds the server's address, and the code may hold the server's credentials.
**The database host is `db`**, and `madock db:info` prints the user, the password and the name.

### Magento 2

If `app/etc/env.php` did not come with the code, `madock setup:env` writes one. Then:

```bash
madock m setup:store-config:set --base-url="https://shop.test/"
madock m setup:store-config:set --base-url-secure="https://shop.test/"
madock m setup:upgrade
madock m indexer:reindex
madock m cache:flush
```

Next: [Magento 2](magento.md).

### Shopware

In `.env`:

```
APP_URL=https://shop.test
DATABASE_URL=mysql://db:db@db:3306/db
```

The address is stored in the database as well, in the sales channel's domains. Then:

```bash
madock sw cache:clear
madock sw theme:compile
madock sw assets:install
```

Next: [Shopware](shopware.md).

### WooCommerce

```bash
madock wp search-replace 'https://old.example.com' 'https://shop.test' --skip-columns=guid
madock wp cache flush
```

Next: [WooCommerce](woocommerce.md#an-existing-store).

### Another platform

Set the address and the database in the application's own configuration, usually `.env`, then read the
platform's page: [PrestaShop](prestashop.md), [Shopify](shopify.md), [BigCommerce](bigcommerce.md),
[Medusa.js](medusa.md), [Saleor](saleor.md), [Spree Commerce](spree.md), [Sylius](sylius.md).

## 7. Open it

```bash
madock open
```

If something is wrong, [Troubleshooting](troubleshooting.md) is arranged by what you see on the screen.

## Custom platform

Code of your own, or of a framework madock has no page for, is the platform `custom`. `setup` then asks for
the main language, which decides which container runs the code and where nginx sends requests:

| Language | Main container | nginx passes requests to |
|---|---|---|
| PHP | `php` (PHP-FPM) | `php:9000`, web root `public/` |
| Node.js | `nodejs` | `nodejs:3000` |
| Python | `python` | `python:3000` |
| Go | `golang` | `golang:3000` |
| Ruby | `ruby` | `ruby:3000` |
| none | `app`, bare Ubuntu | `app:3000` |

So a program that is not PHP has to listen on port 3000 and on `0.0.0.0`. On `127.0.0.1` it hears only its
own container, and the browser gets a 502. Another port is `nginx/upstream/port`, another web root for PHP is
`public_dir`.

`madock bash` opens a shell in the main container, `madock cli <command>` runs one command there. A Node.js
project's start command is described in
[What the Node container runs](config.md#what-the-node-container-runs), and a queue consumer or another
long-running process is a [worker](workers.md).

### PWA Studio

It is a custom project with the language `nodejs`. If its server listens on another port than 3000:

```bash
madock config:set --name=nginx/upstream/port --value=10000
madock rebuild
```

To let its container reach a Magento project on the same machine, add the name in a
[Compose override](docker_compose_override.md):

```yaml
services:
  nodejs:
    extra_hosts:
      - "magento.test:host-gateway"
```

---

**Back:** [Your first project](first_project.md) · **Next:** [Daily workflow](workflow.md), or your platform's page first

**Related:** [Database](database.md) · [Remote server over SSH](ssh_example.md) · [Media files](media.md) · [All pages](README.md)
