# Docker Compose override

Sometimes a container needs one more variable, one more volume, one more host name, and no setting exists for it. Add a small Compose file with just
that. madock lays it over the stack it generates, and your project keeps receiving every fix of the original.

If you need to change the insides of an image or a configuration file, that is [Customizing Docker files](customizations.md).

## Write one

The file's name says which system it is for:

| Your system | File |
|---|---|
| macOS | `docker-compose.darwin.yml` |
| Linux, WSL2 | `docker-compose.linux.yml` |

Put it into the project's `.madock/docker/`. For example `.madock/docker/docker-compose.darwin.yml`:

```yaml
services:
  php:
    environment:
      MY_CUSTOM_VAR: "value"
    volumes:
      - ./src/extra:/var/www/extra
```

Service names are the ones `madock status` prints. `./src` is the project's directory; other relative paths start from the directory madock generates the
stack in, so an absolute path is safer for anything outside the project.

Apply it:

```bash
madock rebuild
```

In a team with both systems, commit both files.

A new service in an [isolated](isolation.md) project needs one line more to be isolated too: [a service of your own](isolation.md#a-service-of-your-own).

## How it is combined

These are Docker Compose's own rules. A single value replaces the generated one. `environment`, `labels` and `volumes` are merged entry by entry. `ports`
are added to those already there. More in
[Docker's documentation](https://docs.docker.com/reference/compose-file/merge/).

## Where madock looks for it

The first one found is used:

1. `.madock/docker/` in the project;
2. `<installation>/projects/<project>/docker/`, for this machine only;
3. `<installation>/docker/<platform>/`;
4. `<installation>/docker/languages/<language>/`;
5. `<installation>/docker/general/service/`.

With no file anywhere the override is empty, and nothing changes.

---

**Back:** [Customizing Docker files](customizations.md) · **Next:** [Isolation](isolation.md)

**Related:** [Image packages](image_packages.md) · [Workers](workers.md) · [All pages](README.md)
