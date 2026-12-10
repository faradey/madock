The functionality of scopes will assist you in utilizing multiple environments for a single project.  
For instance, suppose you have two branches, 'dev' and 'dev-upgrade'.  
The 'dev' branch is intended for delivering updates and fixes to the master branch, while the 'dev-upgrade' branch is used for upgrading your project to a new major version of your platform.
Consequently, these branches may have different versions of PHP, MySQL, Redis, Elasticsearch, etc.  
By employing two distinct scopes, you can configure two separate environments for one project.  
When switching branches, you can simply change the scope and execute the `madock rebuild` command to apply the new settings.  
The database for each scope will also be different.  
This functionality will be particularly useful in the case of a major platform update, such as upgrading Magento from version 2.3 to version 2.4

The default scope is "default"

```bash
madock scope:add dev-upgrade     # create a scope and make it the active one
madock scope:set default         # switch to a scope that already exists
madock scope:list                # the scopes of the project (--json for a program)
madock rebuild                   # apply the active scope's settings
```

`scope:set` only switches: for a name that is not a scope yet it answers
"There is no such scope" — create it with `scope:add` first. `scope:add` refuses
a name that already exists.

A scope is a second Docker Compose project, named `<project>-<scope>`, with its
own containers and volumes. That is why each scope has its own database, and
why `scope:add` refuses a name under which another project of this machine
already runs: the scope's first start would take over that project's containers
and volumes.

After `scope:add` or `scope:set`, `madock config:set` writes into the active
scope, so the two environments are configured separately:

```bash
madock scope:add dev-upgrade
madock config:set --name php/version --value 8.4
madock rebuild
```


Scope settings are inherited in this order  
madock/projects/{project_name}/config.xml {current scope} - the current scope you created  
madock/projects/{project_name}/config.xml {default scope}  
madock/projects/{project_name}/config.xml  
madock/projects/config.xml  
madock/config.xml