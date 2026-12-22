# Your first project

Start small: one PHP file, served by madock over HTTPS. It takes a few minutes, most of them the
first image build, and it shows every step a real shop goes through. The second half of the page
creates a real shop the same way.

**You need** madock installed ([Installation](installation.md)) and Docker running.

## 1. Make a directory with some code

The directory's name becomes the project's name, so no periods and no spaces.

```bash
mkdir -p ~/projects/hello/public
cd ~/projects/hello
echo '<?php echo "Hello from madock, PHP " . PHP_VERSION;' > public/index.php
```

`public/` is the web root of a custom project: what lies in it is what the browser can ask for.

## 2. Set it up

```bash
madock setup --platform custom --language php
```

madock asks for versions one by one, with a sensible one already highlighted. Press Enter to accept
it. Two questions deserve a look:

- **Search Engine** — choose **Do not use**. This project needs none, and a search engine is the
  heaviest container there is.
- **Hosts** — the name you will open in the browser. Accept `hello.test`.

The versions of Redis, Valkey and RabbitMQ are only noted down here. Those services stay off until you
turn them on with `madock service:enable`.

When the questions end, madock builds the images and starts the containers. **The project is already
running: there is no separate start step.** On the very first project it also creates its certificate
authority and asks for your system password once, to make the browser trust it.

```bash
madock status
```

shows `php`, `nginx` and `db` running.

## 3. Point the name at your machine

`hello.test` exists nowhere on the internet, so tell your system that it is here:

```bash
echo "127.0.0.1 hello.test" | sudo tee -a /etc/hosts
```

On Windows add the line `127.0.0.1 hello.test` to `C:\Windows\System32\drivers\etc\hosts` as
administrator: the browser runs on the Windows side.

## 4. Open it

```bash
madock open
```

The browser shows `Hello from madock, PHP 8.2…`. Change the text in `public/index.php` and reload: within a
couple of seconds the change is there, with nothing to rebuild.

If the page does not open, [Troubleshooting](troubleshooting.md#the-site-does-not-open) goes through the reasons
one by one.

## 5. Look around

```bash
madock bash                    # a shell inside the php container; exit leaves it
madock cli php -v              # one command, without the shell
madock db:info                 # how the application reaches the database
madock logs php                # what the container has printed
```

Now change something about the environment itself. Another PHP version, for example:

```bash
madock config:set --name=php/version --value=8.4
madock rebuild
```

Reload the page and it names the new version. That is the whole cycle: a setting, a rebuild.

## 6. Put it away

```bash
madock stop                    # the containers stop, nothing is lost
madock start                   # and they are back
```

When you are done with the experiment for good, `madock project:remove` deletes the containers, the
database **and the directory `~/projects/hello` with everything in it**. It asks first.

## A new shop instead

For a platform madock knows, it can download the code and run the platform's installer too. Make an
empty directory, and add `--download --install`:

```bash
mkdir ~/projects/shop && cd ~/projects/shop
madock setup --platform shopware --download --install
```

`madock matrix --platform magento2` lists the ready-made sets of versions, the presets, and
`--preset 2.4.8` uses one instead of asking.

Each platform has its own details: Magento needs access keys and, at present, a decision about Composer's
security advisories; Shopify and BigCommerce offer several kinds of project. Read your platform's page before
you run it:

[Magento 2](magento.md) · [Shopware](shopware.md) · [PrestaShop](prestashop.md) ·
[WooCommerce](woocommerce.md) · [Shopify](shopify.md) · [BigCommerce](bigcommerce.md) ·
[Medusa.js](medusa.md) · [Saleor](saleor.md) · [Spree Commerce](spree.md) · [Sylius](sylius.md)

---

**Back:** [Installation](installation.md) · **Next:** [Bring an existing project](deployment-guide.md)

**Related:** [How madock works](how_it_works.md) · [Troubleshooting](troubleshooting.md) · [All pages](README.md)
