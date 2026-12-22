# Xdebug with VS Code

A debugger stops your code on a line you choose and shows every variable there. madock installs Xdebug into the project's PHP; VS Code
listens for it through an extension.

## 1. Turn Xdebug on

```bash
madock debug:enable
```

It rebuilds the PHP container with Xdebug in it. PHP is slower while it is on, so turn it off when you are done:
`madock debug:disable`.

## 2. Set VS Code up

1. Install the [PHP Debug](https://marketplace.visualstudio.com/items?itemName=xdebug.php-debug) extension.
2. Create `.vscode/launch.json` in the project:

   ```json
   {
     "version": "0.2.0",
     "configurations": [
       {
         "name": "Listen for Xdebug",
         "type": "php",
         "request": "launch",
         "port": 9003,
         "pathMappings": {
           "/var/www/html": "${workspaceFolder}"
         }
       }
     ]
   }
   ```

`pathMappings` says that `/var/www/html` in the container is the directory open in VS Code. If you opened a directory above the project, write
the rest of the path after `${workspaceFolder}`.

## 3. Stop on a line

1. In **Run and Debug** choose **Listen for Xdebug** and press F5.
2. Click beside a line number to set a breakpoint.
3. Open the page. Xdebug connects on every request, so no browser extension is needed.

If it does not stop, check that `madock status` shows the debugger enabled, and restart the listener after any change in `launch.json`.

On Shopware, Sylius and the PHP presets of Shopify and BigCommerce pages need [one more step](xdebug_phpstorm.md#shopware-sylius-shopify-and-bigcommerce).

## Find what is slow

The profiler is a mode of Xdebug, so Xdebug has to be on first:

```bash
madock debug:enable
madock debug:profile:enable
```

Now every request writes a `cachegrind.out.*` file into the project's `var/` directory. Create `var/` if there is none. Open the files with a
cachegrind viewer, and run `madock debug:profile:disable` when you have what you need: they grow quickly.

## Node.js

`madock debug:enable` turns on Node's inspector as well, when the project runs Node. Its port is `nodejs_debug` in `madock info:ports`; attach with
a configuration of type `node`, request `attach`, and that port. `nodejs/debug/break` makes the process wait for you before its first line.

A project started through `yarn dev` or `npm run dev` cannot be debugged that way: the package manager is a Node program too and would take the
inspector for itself. Set `nodejs/script_type` to `command` and name the command in `nodejs/script`, or put `--inspect` into the script.

---

**Back:** [Xdebug with PhpStorm](xdebug_phpstorm.md) · **Next:** [Project configuration](config.md)

**Related:** [Commands](commands.md#debugenable) · [What the Node container runs](config.md#what-the-node-container-runs) · [All pages](README.md)
