# Shopify

"A Shopify project" can mean a storefront, an app for the App Store or a script that talks to the API, and each needs different containers. So you begin by
choosing one of four presets; madock downloads the starter code and builds what it needs. `<host>` on this page is the host name you gave at `setup`.

| Preset            | Language    | Use case                                           | Stack                          |
|-------------------|-------------|----------------------------------------------------|--------------------------------|
| `hydrogen`        | Node + TS   | Headless storefront (deploys to Shopify Oxygen)    | Node 22 only                   |
| `app-remix`       | Node + TS   | Embedded Shopify App for App Store                 | Node 22 + Prisma/SQLite        |
| `api-php`         | PHP         | Backend integration via official shopify-api SDK   | PHP 8.3 + MariaDB + Redis      |
| `laravel-shopify` | PHP/Laravel | Full Shopify App on Laravel (Kyon147/laravel-shopify) | PHP 8.3 + Node + MariaDB + Redis |

## Quick start

One command downloads the code (`-d`), starts the containers and installs the dependencies (`-i`):

```bash
# In an empty project directory
madock setup -d -i --platform shopify --preset hydrogen          # Node storefront
madock setup -d -i --platform shopify --preset app-remix         # Node embedded app
madock setup -d -i --platform shopify --preset api-php           # PHP backend SDK
madock setup -d -i --platform shopify --preset laravel-shopify   # PHP/Laravel app
```

Without `--preset` the setup wizard pops a picker. Aliases work too: `--preset node`, `--preset storefront` → hydrogen; `--preset app`, `--preset remix` → app-remix; `--preset php`, `--preset api` → api-php; `--preset laravel` → laravel-shopify.

## Preset details

### `hydrogen` — Headless storefront

Scaffolds `npm create @shopify/hydrogen@latest` (Remix on Vite, TypeScript, Oxygen worker). Install runs `npm install` and:

* patches `package.json` to add `--host` to the `dev` script so the Hydrogen dev server binds `0.0.0.0` (default is 127.0.0.1)
* attempts to add `server.allowedHosts: true` to `vite.config.ts` (Hydrogen wraps Vite via the Oxygen plugin; if the dev server still returns `Blocked request. This host ... is not allowed.` add the project host manually — see gotchas below)

Wire it to a real store by setting in `.env`:

```env
PUBLIC_STORE_DOMAIN=your-store.myshopify.com
PUBLIC_STOREFRONT_API_TOKEN=...
SESSION_SECRET=...
```

Open `https://<host>` — Hydrogen serves the storefront via the nodejs container on port 3000.

### `app-remix` — Embedded Shopify App

Clones `Shopify/shopify-app-template-remix` (Remix + Prisma + App Bridge). Install runs `npm install` and `npx prisma generate && npx prisma migrate deploy` (Prisma uses SQLite locally — no DB container needed).

To start the Partner tunnel + Admin install flow:

```bash
madock bash -u node
npx shopify app dev
```

The Shopify CLI prompts for the Partner account + creates an ngrok-style tunnel. The local dev server itself runs on port 3000 inside the nodejs container.

### `api-php` — Backend integration SDK

Scaffolds a `composer init` project pinned to `shopify/shopify-api:^6.0` (current stable on Packagist). No framework — just the SDK. Install runs `composer install` (or `composer update` if no lock yet). Use case: cron jobs / ETL scripts that sync Shopify orders with an existing PHP backend.

Bootstrap your scripts with:

```php
use Shopify\Auth\FileSessionStorage;
use Shopify\Context;

Context::initialize(
    apiKey: getenv('SHOPIFY_API_KEY'),
    apiSecretKey: getenv('SHOPIFY_API_SECRET'),
    scopes: ['read_products'],
    hostName: '<host>',
    sessionStorage: new FileSessionStorage(),
    apiVersion: '2024-10',
);
```

### `laravel-shopify` — Full Laravel App

Scaffolds `composer create-project laravel/laravel` + adds `kyon147/laravel-shopify`. Install:

* rewrites `.env` (APP_URL, DB_CONNECTION=mysql, DB_HOST=db, DB credentials from project config)
* runs `composer install`, `composer require kyon147/laravel-shopify`
* `php artisan key:generate`, `migrate`, `vendor:publish --tag=shopify-config --tag=shopify-routes`

Edit `config/shopify-app.php` (API key/secret/scopes), then visit `/authenticate?shop=<your-store>.myshopify.com` to wire OAuth.

## Services per preset

| Service       | hydrogen | app-remix | api-php | laravel-shopify |
|---------------|:--------:|:---------:|:-------:|:---------------:|
| nodejs (Node 22) | ✓     | ✓         | —       | —               |
| php (PHP 8.3)    | —     | —         | ✓       | ✓               |
| nginx            | ✓     | ✓         | ✓       | ✓               |
| MariaDB          | —     | —         | ✓       | ✓               |
| Redis            | —     | —         | ✓       | ✓               |
| Node inside PHP  | —     | —         | ✓       | ✓ (asset pipeline) |

`madock service:enable phpmyadmin / pgadmin / rabbitmq / grafana` works on PHP-stack presets like for any other PHP platform.

## Switching presets

The preset is applied by `setup`, so changing `shopify/preset` by hand does not switch the stack. Run `madock setup --platform shopify --preset <preset>` again, it rebuilds the containers too (you'll likely want to start in a fresh directory — the scaffolded project layout differs significantly between presets).

## Commands

* `madock shopify <command>` — runs `<command>` as you typed it inside the PHP container, in the project root (api-php / laravel-shopify only), e.g. `madock shopify php artisan migrate`.
* The Shopify CLI on the Node presets:
  * Hydrogen: `madock bash -u node` then `npx shopify hydrogen dev`
  * Remix app: `madock bash -u node` then `npx shopify app dev`
* `madock composer <command>` — Composer inside the PHP container (api-php / laravel-shopify only).
* `madock install` — re-run install. Hydrogen/Remix install is idempotent (npm install + patches are no-op on second run). Laravel install also re-runs migrations safely.
* `madock start` / `madock stop` / `madock restart` — standard.
* `madock db:export` / `madock db:import` — DB dumps (PHP-stack presets only).

## Common gotchas

### Hydrogen returns "Blocked request. This host ... is not allowed."

Hydrogen wraps Vite via the Oxygen plugin and overrides the `server` config. madock attempts to inject `server.allowedHosts: true` into `vite.config.ts`, but if Oxygen's wrapper clobbers it, edit `vite.config.ts` manually:

```ts
export default defineConfig({
  server: {
    host: true,
    allowedHosts: ['<host>', '.test'],
  },
  plugins: [hydrogen(), oxygen(), reactRouter()],
  // ...
});
```

Restart with `madock restart`.

### Remix app: "Partner authentication required"

`npx shopify app dev` needs a Shopify Partner account. Sign in once at https://partners.shopify.com, then `madock bash -u node` + `npx shopify app dev` to spin up the tunnel.

### Laravel app: routes return 404

`Kyon147/laravel-shopify` ships its own routes; if `php artisan vendor:publish --tag=shopify-routes` didn't run, do it manually: `madock bash -u www-data` + `php artisan vendor:publish --tag=shopify-routes`.

### Hydrogen dev server returns 502 right after install

The default `dev` script in package.json binds to 127.0.0.1, so nginx can't reach it. madock appends `--host` to the script during install (`shopify hydrogen dev --host` is a boolean flag that switches to 0.0.0.0). If you regenerate the project from upstream, re-run `madock install` to re-apply the patch.

### Legacy: previous madock Shopify defaults

Older madock versions used the `shopify/shopify-app-template-php` Laravel template (with `web/` + `web/frontend/` subdirs) as the default. The `madock shopify:web` / `madock shopify:web:frontend` shortcuts still target those subdirectories — they're useful only if your project still follows that layout. For fresh projects, the new presets place files at the project root (no `web/` subdir):

* If your existing project has `web/composer.json`, your config.xml already has `composer_dir=web` + `public_dir=web/public` set, and the env writer preserves them.
* For fresh installs, defaults are `composer_dir=""` + `public_dir=public`. Override in config.xml if you want the old layout.

## Tips

* `madock bash` enters the main service container as root. To work on the project's files, enter as the project user: `madock bash -u node` for hydrogen/app-remix, `madock bash -u www-data` for api-php/laravel-shopify.
* For Hydrogen + Remix: don't run `npm install` on the host (host Node may differ from container Node 22) — always inside `madock bash -u node`.

---

**Back:** [Bring an existing project](deployment-guide.md) · **Next:** [Daily workflow](workflow.md)

**Related:** [File watching on macOS](macos-hmr.md) · [Database](database.md) · [Commands](commands.md#other-platforms) · [All pages](README.md)
