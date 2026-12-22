# Scopes

One project, two environments. Say the `dev` branch runs on Magento 2.4.7, and `dev-upgrade` moves the shop to 2.4.8 with a newer
PHP and a newer search engine. With two scopes each branch has its own versions, its own containers and **its own database**, and
switching a branch means switching a scope.

A project has one scope from the start, `default`.

## Make one and switch

```bash
madock stop                                              # the scope you are leaving; both use the same ports
madock scope:add dev-upgrade                             # create the new one and make it active
madock config:set --name php/version --value 8.4         # written into the active scope
madock rebuild                                           # its containers, with an empty database

madock stop
madock scope:set default                                 # back to the first one
madock rebuild

madock scope:list                                        # the scopes; --json for a program
```

**If the project has its own `.madock/config.xml`, name the scope there too.** That file decides which containers and which
database are used, and without the line below it means `default`: the new scope's settings would be applied to the old scope's
containers and database.

```xml
<config>
    <activeScope>dev-upgrade</activeScope>
    <scopes>
        ...
    </scopes>
</config>
```

Change it every time you switch, and check before an import: `madock config:list` prints the `activeScope` in force.

The new scope's database is empty: import a dump into it, `madock db:import`.

`scope:set` only switches: for a name that is not a scope yet it answers "There is no such scope", so create it with `scope:add`
first. `scope:add` refuses a name that already exists.

## What a scope is

It is a second Docker Compose project named `madock_<project>-<scope>`, with its own containers and volumes. That is why each scope has
a database of its own, and why `scope:add` refuses a name under which another project of this machine already runs: the scope's
first start would take over that project's containers and volumes.

After `scope:add` or `scope:set`, `madock config:set` writes into the active scope. What a scope does not set, it takes from
the places below it, in this order:

1. the active scope in `<installation>/projects/<project>/config.xml`;
2. the `default` scope in the same file;
3. `<installation>/projects/config.xml`;
4. `<installation>/config.xml`.

`.madock/config.xml` in the project wins over all of them, as
[Which setting wins](config.md#which-setting-wins) says.

## A scope or a clone

A scope shares the code: the project is one directory, and one environment is up at a time. When you need both at once, side by side,
[clone the project](project_clone.md).

---

**Back:** [Project configuration](config.md) · **Next:** [Custom commands](custom_commands.md)

**Related:** [Clone a project](project_clone.md) · [Database](database.md) · [Commands](commands.md#scopeadd) · [All pages](README.md)
