# Customizing Docker files

madock writes the Compose file, the Dockerfiles and the nginx configuration from templates. A project can bring its own version of any of them. Before
you do, look for something smaller, because a copied template stops receiving madock's fixes on the day you copy it:

| You need | Use |
|---|---|
| another version, limit or port | a setting: [Configuration reference](config_reference.md) |
| a package or a PHP extension in an image | [Image packages](image_packages.md) |
| one more variable, volume or host name for a container | [Compose override](docker_compose_override.md) |
| one more nginx `location` | [a vhost snippet](#adding-to-the-nginx-vhost-without-copying-it) |
| something none of these can do | [your own template](#your-own-template) |

## Your own template

Copy the original into the project's `.madock/docker/`, keeping its relative path, change it, and run `madock rebuild`. For the nginx configuration of a
Magento project:

```bash
mkdir -p .madock/docker/nginx/conf
cp <installation>/docker/magento2/nginx/conf/default.conf .madock/docker/nginx/conf/default.conf
```

madock takes the first file it finds:

1. `.madock/docker/…` in the project, committed with it;
2. `<installation>/projects/<project>/docker/…`, for this machine only;
3. `<installation>/docker/<platform>/…`, the platform's original;
4. `<installation>/docker/languages/<language>/…`, the language's;
5. `<installation>/docker/general/service/…`, what everything shares.

`<installation>` is [the directory madock lies in](how_it_works.md#4-settings-are-files-and-the-project-has-the-last-word). Do not edit the files under its own
`docker/`: they are unpacked again with a new version.

In a template `{{{.php.version}}}` is a setting: `php/version` with dots instead of slashes. The list of them is the
[configuration reference](config_reference.md).

## Adding to the nginx vhost without copying it

A project that needs one `location` of its own does not have to copy the whole
`nginx/conf/default.conf` — a copy stops receiving the template's fixes from
the day it is made. Put a file in `.madock/docker/nginx/vhost.d/` instead:

```
.madock/docker/nginx/vhost.d/10-health.conf
```
```nginx
location = /healthz {
    alias {{{.workdir}}}/pub/health.txt;
}
```

Every `*.conf` there (or in `<installation>/projects/<project>/docker/nginx/vhost.d/`,
for a snippet that stays on one machine) is rendered with the same template
syntax as the vhost and included **inside the server block**, before the
platform's own rules. So a regex `location` of yours wins over the template's,
because nginx takes the first regex match in file order. A directive the
template already sets — `client_max_body_size`, `root` — cannot be repeated
here; nginx refuses a duplicate. Those come from the configuration
(`nginx/max_body_size`, `public_dir`).

A snippet removed from the project is removed from nginx on the next `start`
or `rebuild`, like any other rendered file.

## Template syntax

Every file under `docker/` is a Go [text/template](https://pkg.go.dev/text/template)
with the delimiters changed to `{{{` and `}}}`. The delimiters are three braces
rather than two because the templates are full of shell and nginx, which use
`{{ }}` and `${ }` of their own — and they are not `<<< >>>` because a Dockerfile
line like `read major minor patch <<< "$x"` is a bash here-string.

A setting is read by its path, with the slashes written as dots:

```
FROM php:{{{.php.version}}}-fpm
WORKDIR {{{.workdir}}}
```

The names are the ones `madock config:set` uses — `php/xdebug/enabled` is
`.php.xdebug.enabled`. A setting the project does not have reads as empty, so a
snippet may ask about a service the platform has never heard of.

Conditionals, with `and`, `or`, `not`, `eq` and `ne`:

```
{{{- if .php.xdebug.enabled}}}
RUN pecl install xdebug-{{{.php.xdebug.version}}}
{{{- end}}}

{{{- if and (eq .db.type "mysql") (versionLt .db.version "8.4")}}}
--default-authentication-plugin=mysql_native_password
{{{- end}}}
```

The `-` inside a delimiter deletes the whitespace on that side, which is what
keeps a switched-off block from leaving a blank line behind. Write conditionals
that own a line with `{{{-` on both the opening and the closing tag.

Loops, over the project's hosts:

```
    extra_hosts:
      {{{- range $host := .nginx.hosts}}}
      - "{{{$host.name}}}:host-gateway"
      {{{- end}}}
```

`.nginx.hosts` is ordered and never empty — a project with no host configured
gets `loc.<project>.com` — so `{{{(index .nginx.hosts 0).name}}}` is the first
host.

Another file is included by name, relative to `docker/`. The override chain
above applies to the snippet as well, so a project can replace one snippet and
keep the rest:

```
{{{template "snippets/docker-compose/php.yml" .}}}
```

Beyond the [built-in functions](https://pkg.go.dev/text/template#hdr-Functions),
madock adds:

| Function | What it does |
|---|---|
| `port "livereload"` | The host port published for a service. **Calling it allocates the port**, which is why it is a function and not a setting |
| `versionGte`, `versionGt`, `versionLte`, `versionLt` | Compare two dotted versions: `versionLt .db.version "8.4"` |
| `join`, `lower`, `upper` | As they read |

A template that does not parse stops the run and names the file and the line.

### The old `<<<if>>>` syntax

Before v3.9.1 madock read these files with an engine of its own:
`<<<if{{{php/enabled}}}>>>…<<<endif>>>`, `{{{include snippets/…}}}` and
`{{{php/version}}}` without the leading dot.

An override still written that way keeps working — it is converted as it is read
— but madock prints a warning naming the file, and the conversion will be removed
in a later release. To convert the files for good:

```bash
madock template:convert                 # the current project's .madock/docker/
madock template:convert --dry-run       # say what would change, write nothing
madock template:convert /some/other/dir # a copy kept somewhere else
```

It rewrites in place, reports every file it touched, and running it twice is a
no-op. It is the same conversion the renderer applies as it reads, so the result
cannot differ from what the warning was already producing.

To convert by hand instead, the table is:

| Old | New |
|---|---|
| `{{{php/version}}}` | `{{{.php.version}}}` |
| `{{{include snippets/x}}}` | `{{{template "snippets/x" .}}}` |
| `{{{port/nginx}}}` | `{{{port "nginx"}}}` |
| `<<<if{{{a}}}{{{b}}}>>>` | `{{{- if and .a .b}}}` |
| `<<<else>>>` / `<<<endif>>>` | `{{{- else}}}` / `{{{- end}}}` |
| `{{{nginx/host_gateways}}}` | a `range` over `.nginx.hosts` |
| `{{{db/type_is_mysql}}}` | `(eq .db.type "mysql")` |
| `{{{db/use_default_auth_plugin}}}` | `(not (and (eq (lower .db.repository) "mysql") (versionGte .db.version "8.4")))` |

---

**Back:** [Image packages](image_packages.md) · **Next:** [Docker Compose override](docker_compose_override.md)

**Related:** [Configuration reference](config_reference.md) · [Commands](commands.md#templateconvert) · [All pages](README.md)