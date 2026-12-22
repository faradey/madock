# Media files

With the database from the server come links to thousands of product images that your machine does not have.
`remote:sync:media` downloads them.

**You need** the server described in the project's settings: [Remote server over SSH](ssh_example.md).

```bash
madock remote:sync:media
```

It copies the `media` directory of the web root, `pub/media` on Magento, into the same place in your project. On a large shop that takes long. Images only, with the
JPEG files compressed, are usually enough for development:

```bash
madock remote:sync:media --images-only --compress
```

| Option | Short | What it does |
|---|---|---|
| `--images-only` | `-i` | JPEG, PNG and WebP only: no GIF, no SVG, no PDFs, no videos |
| `--compress` | `-c` | Save JPEG files at quality 30. PNG and WebP are copied as they are |
| `--ssh-type <type>` | `-s` | Another server: the settings block `ssh_<type>` |

From the dev server, for example:

```bash
madock remote:sync:media --images-only --ssh-type dev
```

---

**Back:** [Remote server over SSH](ssh_example.md) · **Next:** [Xdebug with PhpStorm](xdebug_phpstorm.md)

**Related:** [Database](database.md) · [Commands](commands.md#remotesyncmedia) · [All pages](README.md)
