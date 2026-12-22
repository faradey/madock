# Remote server over SSH

madock can bring the database, the media files or a single file from the project's server to your machine. For that it has to
know how to reach the server. You describe it once, and the `remote:sync:*` commands use it. They change nothing in the site;
`remote:sync:db` writes a temporary dump on the server and deletes it after the download.

## Describe the server

The settings go into this machine's copy of the project's configuration,
`<installation>/projects/<project>/config.xml`, where `<installation>` is [the directory madock lies in](how_it_works.md#4-settings-are-files-and-the-project-has-the-last-word).
The command line writes them there:

```bash
madock config:set --name=ssh/host --value=203.0.113.10
madock config:set --name=ssh/port --value=22
madock config:set --name=ssh/username --value=deploy
madock config:set --name=ssh/key_path --value=/home/me/.ssh/id_ed25519
madock config:set --name=ssh/site_root_path --value=/var/www/site.com/public_html
```

The same as XML, for editing by hand:

```xml
<config>
    <scopes>
        <default>
            <ssh>
                <auth_type>key</auth_type>
                <host>203.0.113.10</host>
                <port>22</port>
                <username>deploy</username>
                <key_path>/home/me/.ssh/id_ed25519</key_path>
                <site_root_path>/var/www/site.com/public_html</site_root_path>
            </ssh>
        </default>
    </scopes>
</config>
```

`site_root_path` is the project's root on the server, the directory with `composer.json`, not its web root.

For a password instead of a key set `auth_type` to `password` and fill in `password`. **Do not put a password into
`.madock/config.xml`: that file is committed.**

## Several servers

A block named `ssh_<type>` describes another server, and `--ssh-type <type>` chooses it. The type is a word of your own:
`dev`, `stage`, `live`. It is written by hand, next to `<ssh>`:

```xml
<ssh_dev>
    <auth_type>key</auth_type>
    <host>203.0.113.20</host>
    <port>22</port>
    <username>deploy</username>
    <key_path>/home/me/.ssh/id_ed25519</key_path>
    <site_root_path>/var/www/dev.site.com/public_html</site_root_path>
</ssh_dev>
```

## Use it

```bash
madock remote:sync:db                                # the database, as a dump on your machine
madock remote:sync:db --ssh-type dev                 # the same from the dev server
madock remote:sync:media --images-only               # product images
madock remote:sync:file --path app/etc/config.php    # one file
```

What happens to the dump next is on the [Database](database.md#from-the-remote-server) page.

---

**Back:** [Database](database.md) · **Next:** [Media files](media.md)

**Related:** [Project configuration](config.md) · [Bring an existing project](deployment-guide.md) · [All pages](README.md)
