# Custom commands

A command you type every day deserves a short name. You can teach madock your own, for one project or for all of them.

They are written in a `config.xml`: in `<installation>/projects/<project>/config.xml` for one project, in the project's
`.madock/config.xml` for everybody who works on it, or in `<installation>/projects/config.xml` for all projects of this machine
([where these files are](config.md#where-settings-live)):

```xml
<config>
    <scopes>
        <default>
            <custom_commands>
                <ci>
                    <alias>c:i</alias>
                    <origin>madock composer install _args_</origin>
                </ci>
                <ls>
                    <alias>ls</alias>
                    <origin>madock cli ls</origin>
                </ls>
            </custom_commands>
        </default>
    </scopes>
</config>
```

- `alias` is what you type: `madock c:i`. Write it in lower case, and choose a name madock does not have yet: its own command would run instead.
- `origin` is what runs instead. It runs on your machine, so it starts with `madock` when it has to reach a container.
- `_args_` stands for whatever you add on the command line. `madock c:i --no-dev` runs `madock composer install --no-dev`.

The element's own name, `ci` or `ls` here, only has to be different for each command.

---

**Back:** [Scopes](scopes.md) · **Next:** [Cron](cron.md)

**Related:** [Commands](commands.md) · [Project configuration](config.md) · [All pages](README.md)
