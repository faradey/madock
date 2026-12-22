# Xdebug with PhpStorm

A debugger stops your code on a line you choose and shows every variable there. madock installs Xdebug into the project's PHP; you tell
PhpStorm to listen for it. The IDE part is done once per project.

## 1. Turn Xdebug on

```bash
madock debug:enable
```

It rebuilds the PHP container with Xdebug in it. PHP is slower while it is on, so turn it off when you are done:
`madock debug:disable`.

## 2. Tell PhpStorm where the code is

1. **Settings → PHP → Debug**: the Xdebug port list contains `9003`.
2. **Settings → PHP → Servers**: add a server.
   - **Name** and **Host**: the project's host name, `shop.test`.
   - **Port**: `443`. **Debugger**: Xdebug.
   - Turn on **Use path mappings** and map the project directory to `/var/www/html`.

The mapping matters most. Without it PhpStorm receives the connection but does not know which of your files the container is talking about.

## 3. Stop on a line

1. Turn on **Start Listening for PHP Debug Connections**, the telephone icon.
2. Click beside a line number to set a breakpoint.
3. Open the page. Xdebug connects on every request, so no browser extension is needed.

A console command stops as well: `madock m cache:flush` with a breakpoint in its code.

### Shopware, Sylius, Shopify and BigCommerce

These four need one more step before a page stops. The files named here go into the project's `.madock/docker/`, see
[Customizing Docker files](customizations.md).

- **Shopware and Sylius**: while debugging is on, pages are served by a second container, `php_without_xdebug`, so only console commands stop.
  Copy the platform's `nginx/conf/default.conf`, change its `fastcgi_pass` line to `fastcgi_pass fastcgi_backend_xdebug_false;` (that name
  points at the `php` container, the one with Xdebug) and run `madock rebuild`.
- **Shopify and BigCommerce, the PHP presets**: with Xdebug on the stack does not start, because nginx waits for a `php_without_xdebug`
  container that these platforms do not define. Before `madock debug:enable`, copy the platform's `docker-compose.yml` and add this line after
  the one with `php.yml`:

  ```
    {{{- template "snippets/docker-compose/php-xdebug.yml" .}}}
  ```

## If it does not stop

- The listener was started before the port was changed: switch it off and on.
- `madock status` says whether the debugger is enabled.
- The IDE key is `PHPSTORM`, the setting `php/xdebug/ide_key`, if your IDE filters by it.

## Find what is slow

The profiler is a mode of Xdebug, so Xdebug has to be on first:

```bash
madock debug:enable
madock debug:profile:enable
```

Now every request writes a `cachegrind.out.*` file into the project's `var/` directory. Create `var/` if there is none. Open the file
with **Tools → Analyze Xdebug Profiler Snapshot**. These files grow quickly: `madock debug:profile:disable` when you have what you need.

---

**Back:** [Media files](media.md) · **Next:** [Xdebug with VS Code](xdebug_vscode.md)

**Related:** [Commands](commands.md#debugenable) · [PHP settings](config_reference.md#php) · [Daily workflow](workflow.md) · [All pages](README.md)
