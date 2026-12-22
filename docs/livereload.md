# LiveReload

With LiveReload the browser refreshes itself when a watcher rebuilds your styles, so you do not press F5 after every
change. madock already routes its port, 35729, to the project.

**You need** Node.js inside the application container and a project whose watcher starts a LiveReload server, as
Magento's Grunt setup does:

```bash
madock service:enable nodejs/embedded
madock cli npm install
```

1. Install the [LiveReload for madock](https://chrome.google.com/webstore/detail/livereload-for-madock/cmablbpbnbbgmakinefjgmgpolfahdbo)
   extension for Chrome and turn it on for your site.
2. Start the watcher and leave it running:

   ```bash
   madock cli grunt watch
   ```

3. Change a `.less` file. The page updates when the build ends.

If the page still shows old styles, turn the browser's cache off while the developer tools are open:
**DevTools → Settings → Preferences → Network → Disable cache**. If the watcher itself does not react to your edits, the reason is
usually [file watching on macOS](macos-hmr.md).

---

**Back:** [Daily workflow](workflow.md) · **Next:** [File watching on macOS](macos-hmr.md)

**Related:** [Magento 2](magento.md#frontend-development) · [Shopware hot reload](shopware.md#hot-reload-watch-mode) · [All pages](README.md)
