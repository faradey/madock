# Varnish

Varnish keeps ready pages in memory and answers without starting PHP. Many Magento shops run it in production, and a page that is right without the
cache can be wrong with it. Turn it on locally to see the difference before your customers do.

Once enabled it stands between the shared proxy and the project's nginx: the browser → the proxy → Varnish → nginx → PHP.

## 1. Put the VCL file into the project

Varnish starts from a VCL file, and madock takes it from the project: `default.vcl` in the project's root. **Do this first**: without the file the
container has nothing to start from.

Magento writes the file for you. In **Stores → Configuration → Advanced → System → Full Page Cache** choose **Varnish Cache** and set:

- **Backend host**: `nginx`;
- **Backend port**: `80`.

Then export the VCL, or do the same from the command line:

```bash
madock m varnish:vcl:generate --backend-host=nginx --backend-port=80 --output-file=default.vcl
```

A file by another name, or in a subdirectory, is a setting. The path is from the project's root, with no slash in front:

```bash
madock config:set --name varnish/config_file --value etc/varnish.vcl
```

## 2. Turn it on

```bash
madock service:enable varnish
```

`madock service:disable varnish` takes it away again. After a change in the VCL file run `madock rebuild`.

## Version and size

```bash
madock config:set --name varnish/version --value 7.5.0
madock rebuild
```

Another image is `varnish/repository`, the size of the cache is `varnish/size`:
[Memory of the services](config.md#memory-of-the-services).

---

**Back:** [Workers](workers.md) · **Next:** [Memcached](memcached.md)

**Related:** [Magento 2](magento.md) · [Project configuration](config.md) · [All pages](README.md)
