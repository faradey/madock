# File watching on macOS

You save a file, and the dev server in the container does not notice. On a Mac this is common, it is not your project's fault, and one environment variable
usually fixes it. The page applies to **any** madock project on macOS: Magento, Medusa, Shopware, custom Node, Python, Go or Ruby. On Linux the problem does
not exist.

## The problem

Docker Desktop on macOS bind-mounts host directories into Linux containers through a virtualisation layer (gRPC FUSE / VirtioFS). The layer **does not forward filesystem events** from the host's FSEvents API into the container's `inotify` subsystem. Files appear in the container with up-to-date contents, but tools subscribed to `inotify` watch handles never see change notifications.

Anything relying on filesystem events to detect edits is affected:

* `next dev`, `webpack --watch`, `vite`, `astro dev` — frontend HMR
* `nodemon`, `ts-node-dev`, `nest start --watch` — backend auto-restart
* `tsc --watch`, `tsup --watch` — incremental builds
* `gulp watch`, `grunt watch` — task runners
* Symfony / Laravel queue workers running with file-watch based reload

You edit a file, save, and **nothing rebuilds**. Hard refresh in the browser shows the old code.

## The fix: polling

Polling tells the watcher to `stat()` the watched files every N milliseconds instead of relying on kernel events. CPU cost is low (a few percent for small projects, more for monorepos with 10k+ files). It works on every OS and is harmless on Linux.

Each tool reads its own env var or config key:

| Tool                              | Env / config to enable polling                                                  |
|-----------------------------------|---------------------------------------------------------------------------------|
| Next.js / webpack 5               | `WATCHPACK_POLLING=true` (`WATCHPACK_POLLING_INTERVAL=1000` to tune)             |
| Chokidar (vite, nuxt, …)          | `CHOKIDAR_USEPOLLING=true` (`CHOKIDAR_INTERVAL=1000` to tune)                    |
| Nodemon                           | `--legacy-watch` flag, or `"legacyWatch": true` in `nodemon.json`                |
| ts-node-dev                       | `--poll` flag                                                                   |
| TypeScript `tsc --watch`          | `TSC_WATCHFILE=PriorityPollingInterval` env var                                  |
| Vite (without Chokidar wrapper)   | `server.watch.usePolling = true` in `vite.config.ts`                            |
| esbuild watch                     | No polling option — fall back to a wrapping process manager (nodemon, etc.)     |
| Gulp / Grunt                      | `gulp.watch(..., { usePolling: true })` / `options: { interval: 1000 }`         |

## Setting env vars in madock

madock containers read environment from the `environment:` section of the relevant compose snippet. Three places to set them, in order of preference:

1. **`package.json` scripts** — works without touching Docker. Example: `"dev": "WATCHPACK_POLLING=true next dev"`.
2. **A Compose override** — a few lines of `environment:` for the service, kept in the project. See [Docker Compose override](docker_compose_override.md).
3. **Your own copy of the service's snippet** — when you already maintain one. See [Customizing Docker files](customizations.md).

Every Node.js container madock runs already has `WATCHPACK_POLLING` and `CHOKIDAR_USEPOLLING` set: the `nodejs` service on any platform, the Medusa and Spree storefronts, and Sylius's `encore`. Tools that read these two work on macOS out of the box.

Node inside the application container (`nodejs/embedded/enabled`) does not get them. There, and for a tool that reads another variable, set it in the script:

```json
{
  "scripts": {
    "watch": "CHOKIDAR_USEPOLLING=true vite build --watch"
  }
}
```

## Verifying

If you set the variable for the service, open a shell in it and look:

```bash
madock bash --service nodejs
env | grep POLLING
```

Then edit a watched source file on the host and follow the log with `madock logs nodejs`: the build should run again within about a second.

If polling is on and still nothing happens, check that the container sees your edit at all: `ls -la <file>` in the same shell should show the new time.

## Why not just use `:delegated`?

The `consistent` / `cached` / `delegated` flags control **consistency direction** (host vs. container as authority for write conflicts), not event forwarding. None of them turns inotify back on. The bundled snippets use `:cached` because source code is host-authoritative and Linux read-path is faster that way, but `:delegated` would not improve HMR.

---

**Back:** [LiveReload](livereload.md) · **Next:** [Database](database.md)

**Related:** [Troubleshooting](troubleshooting.md) · [Docker Compose override](docker_compose_override.md) · [Medusa](medusa.md) · [All pages](README.md)
