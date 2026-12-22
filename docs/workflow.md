# Workflow

The following guide shows you the normal development workflow using Madock.

IMPORTANT: After changing any option in the following files, you should run `madock rebuild`
madock/projects/config.xml
madock/projects/{project name}/config.xml

#### 1. Start containers

`madock setup` ends by building and starting them, so straight after setup there is nothing to start — the project is already up, and `madock status` says so.

`start` is what brings a project back later: after `madock stop`, after a reboot, or in the morning.

```
madock start
```

#### 2. Composer commands

```
madock composer <command>
```

#### 3. Magento commands

```
madock magento <command>
```

#### 4. Working on frontend

```
madock node <command>
madock node grunt exec:<theme>
madock node grunt watch
```

**IMPORTANT:** For the Chrome browser, you can download the LiveReload plugin specifically for Madock from the link [Google Chrome plugin](https://chrome.google.com/webstore/detail/livereload-for-madock/cmablbpbnbbgmakinefjgmgpolfahdbo). Then install it and enable it for the site you need.

**NOTE:** You might also need to disable your browser cache. For example in Chrome:

* `Open inspector > Settings > Network > Disable cache (while DevTools is open)`

#### 5. xdebug

* Enable xdebug

  ```
  madock debug:enable
  ```

* Configure xdebug in PHPStorm (Only first time)

    * [PHPStorm + Xdebug Setup](./xdebug_phpstorm.md)

* Disable xdebug when finish

  ```
  madock debug:disable
  ```

#### 6. SSL certificates

If you want to manually add an ssl certificate to the browser, you can find it at [path to Madock folder]/aruntime/ctx/madockCA.pem
If the SSL certificates do not work, run the `madock ssl:rebuild` command and restart your browser.

#### 7. auth.json

If your project does not have an auth.json file, then when executing `composer` commands, the global auth.json file will be used.

#### 8. Multistores and website codes

Magento uses "base" as the store code by default.
But if you are using multistore, then you need to specify the code of each website along with the website host in the madock configuration. One command per website, the code is part of the setting's name: `madock config:set --name=nginx/hosts/base/name --value=website1.test`, then `madock config:set --name=nginx/hosts/websitecode/name --value=website2.test`, then `madock rebuild`. You can see site codes in the database table store_website. Or by querying the database `SELECT * FROM store_website`.

#### 9. help
```
  madock help
 ```

This command shows you the following items:

* `bash`    Connect into container using bash

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--service-name, -s` Name of container. Optional. Default container: php. For example: php, node, db, db2, nginx

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--user, -u` User
  
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--shell` Shell. Example: bash, sh. Default: bash

* `c:f`  Cleaning up static and generated files


* `cli`  Execute any commands inside php container. If you want to run several commands you can cover them in the quotes. For example: `madock cli "php bin/magento setup:upgrade && php bin/magento setup:di:compile"`


* `cloud`  Executing commands to work with Magento Cloud. Also, can be used the long command: magento-cloud)


* `composer`  Execute composer inside php container. For example: `madock composer install`
            
            
* `compress`  Compress a project to archive
 

* `config:cache:clean`  Clearing internal Madock cache
* `c:c:c`  The short alias of `config:cache:clean` command


* `config:list`  List all project environment settings

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--json, -j`     Output in JSON format


* `config:set`  Set a new value for parameter. For example: `madock config:set --name=php/version --value=8.4`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`     Parameter name

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--value, -v`     Parameter value
               
         
* `cron:enable`    Enable cron


* `cron:disable`    Disable cron
              
          
* `db:import`      Import database. For example: `madock db:import path/to/dump.sql.gz`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[file]`  Path to database file (optional). If not specified, interactive file selector is shown

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`-f`  Force mode

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--service, -s`  DB container name. Optional. Default container: db. Example: db2


* `db:export`      Export database. For example: `madock db:export --name=fromdevsite`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`  Name of the DB export file

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--service-name, -s`  DB container name. Optional. Default container: db. Example: db2

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ignore-table, -i`  Ignore the table when exporting. The specified table will not be included in the backup file. To specify multiple tables, specify this option multiple times.


* `db:execute` or `db:e`      Execute SQL query in the database container. For example: `madock db:e "SELECT 1"`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[query]`  SQL query to execute (required)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--service, -s`  DB container name. Optional. Default container: db. Example: db2

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--user, -u`  User


* `db:info`      Information about credentials and remote host and port

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--json, -j`     Output in JSON format
 
   
* `debug:enable`   Enable the debugger for every runtime the project has — PHP (xdebug) and Node (`--inspect`). The Node debugger listens, so it is published on a port from the registry; `madock info:ports` shows it as `nodejs_debug`. `nodejs/debug/break` makes the process wait for the IDE before the first line. A project started through `yarn dev` / `npm run dev` cannot be debugged this way — the package manager is a Node program and would take the inspector port itself, so the container says so and starts without it; set `nodejs/script_type=command`, or put `--inspect` in the script


* `debug:disable`   Disable it again
                     

* `debug:profile:enable`   Enable xdebug profiling


* `debug:profile:disable`   Disable xdebug profiling


* `diff`   Generate code diffs between two versions or paths for a platform. For example: `madock diff --platform magento --old 2.4.8-p1 --new 2.4.8-p2 --path diffs`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--platform`   Target platform (currently supports: magento)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--old, -o`   OLD version or path

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--new, -n`   NEW version or path

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--path, -p`   Public output directory relative to site root (default: diffs)
                     
   
* `info`   Show the project: hosts, database, enabled services, scopes, and on Magento the edition plus every third-party module (name, composer package, installed version, latest version, status). `--format=text|json|md|xml` picks the output; `--json` (-j) is the same as `--format=json`. Latest versions come from one `composer outdated --all` call, so the Magento half takes as long as composer needs to ask the repositories — about half a minute on a large project

* `info:ports`   Show allocated ports for the current project. Supports --json (-j) output


* `install`   Install Magento, Shopware, etc.            
    
    
* `help`    Displays help for commands
                      
  
* `logs`    View logs of the container. For example: `madock logs php`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[name of container]`     Container name. Optional. Default container: php. Example: php
                        

* `magento` or `m`   Execute Magento command inside php container. For example: `madock m setup:upgrade`
        
                
* `mftf`   Execute MFTF command inside php container. For example: `madock mftf generate:tests`
                        

* `mftf:init`   Init MFTF configuration. For example: `madock mftf:init`
                        

* `n98`   Execute n98 command inside php container. For example: `madock n98 sys:info`
                        
                        

* `node`    Execute NodeJs command inside php container. For example: `madock node grunt exec:<theme>`
                        

* `open`    Open project in browser

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--service, -s`     Open a specific project service in the browser. For example: phpmyadmin                   


* `patch:create`   Create patch. The patch can be used with the composer plugin cweagans/composer-patches. For example: `madock patch:create --file=vendor/magento/module-analytics/Cron/CollectData.php --name=collect-data-cron.patch --title="Collect data cron patch" --force`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--file`     Path of changed file. For example: vendor/magento/module-analytics/Cron/CollectData.php

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`     Name of the patch file

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--title, -t`     Title of the patch

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--force, -f`     Replace patch if it already exists


* `prestashop` or `ps`   Execute PrestaShop command inside php container. For example: `madock ps about`


* `project:clone`   Clone project. For example: `madock project:clone --name=project_name`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`  Name of the new project


* `project:remove`   Remove project (project folder, madock project configuration, volumes, images, containers)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--registry-only`  Remove only what the installation holds for the project — its
registry entry, generated runtime, block in the shared proxy, port reservation and containers.
The project directory is never touched. Requires `--name`, and the name is never taken from the
working directory: this is how an entry that was registered inside somebody else's directory is
removed without deleting that directory

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;Without `--registry-only` the command ends with a recursive delete of the
directory it is run in — and that is `os.Getwd()`, which keeps whatever symlinks the shell walked
through, so `cd release/current` and `cd -P release/current` destroy different things. The
confirmation now says which directory the delete will actually be given

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--registry-only` runs on an installation that forbids this command when the
entry named is not a project of its own — source gone, link broken, or path inside another project.
It leaves volumes and images alone, so the exemption cannot destroy data

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;An installation can forbid this command, and `prune --with-volumes` with it —
see `allow_destructive_commands` in [config.md](config.md).

* `proxy:start`   Start a proxy server


* `proxy:stop`   Stop a proxy server


* `proxy:restart`   Restart a proxy server


* `proxy:rebuild`   Rebuild a proxy server


* `proxy:reload`   Regenerate the proxy configuration from every project and the general settings, and reload nginx in place without downtime. Runs anywhere: inside a project it renders on that project's behalf, outside one on behalf of a running project. Use it after changing a general proxy setting (rate or connection limits, worker settings); `proxy:rebuild` applies the same and takes the proxy down meanwhile. With `--json` stdout carries one document: `{"success": true, "data": {"reloaded": true, "project": "<name>"}}`, or `{"success": false, "error": "…", "data": {"reloaded": false, "reason": "…"}}` with exit 1. `data.reason` is meant for programs and is never renamed: `no_project_running` (nothing to render on behalf of), `proxy_disabled` (run in a project whose proxy is off), `proxy_not_running` (the proxy container is down), `reload_refused` (nginx rejected the configuration and keeps serving the previous one)


* `proxy:prune`   Prune a proxy server
                        

* `prune`   Stop and delete running project containers. For example: `madock prune --with-volumes`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--with-volumes, -v`   Remove volumes, too

* `rebuild` Recreation of all containers in the project. All containers are re-created and the images from the Dockerfile are rebuilt
                        

* `remote:sync:media`  Synchronization media files from remote host. For example: `madock remote:sync:media --images-only --compress`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--images-only, -i`   Synchronization images only

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--compress, -c`      Apply lossy compression. Images will have weight equals 30% of original

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ssh-type, -s`   SSH type (dev, stage, prod)

* `remote:sync:db`  Create and download dump of DB from remote host. For example: `madock remote:sync:db --name=local`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`  Name of the DB export file

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ignore-table, -i`  Ignore the table when exporting. The specified table will not be included in the backup file. To specify multiple tables, specify this option multiple times.

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ssh-type, -s`   SSH type (dev, stage, prod)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db-host (optional)`   DB host

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db-port (optional)`   DB port

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db-name (optional)`   DB name

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db-user (optional)`   DB user

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db-password (optional)`   DB password


* `remote:sync:file`  Create and download dump of DB from remote host

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--path`   Path to file on server (from Magento root)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ssh-type, -s`   SSH type (dev, stage, prod)
                        

* `restart` Restarting all containers and services. Stop all containers and start them again


* `scope:add`   Add and activate a new config scope

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[scope name]`  Scope name


* `scope:list`   Show all config scopes

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--json, -j`     Output in JSON format


* `scope:set`   Set config scope

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[scope name]`  Scope name


* `service:list`   Show all services

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--json, -j`     Output in JSON format


* `service:enable`   Enable the service. For example: `madock service:enable phpmyadmin`

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[service name]`  Service name
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--global, -g`  Enable the service globally


* `service:disable`   Disable the service. For example: `madock service:disable phpmyadmin` 

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`[service name]`  Service name
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--global, -g`  Disable the service globally
                        

* `setup`   Initial the project setup

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--download, -d`   Download the specific Magento, Shopware, etc. to the container

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--install, -i`   Install Magento, Shopware, etc. from the source code

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--sample-data, -s`   Install Sample Data for Magento, Shopware, etc.

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--yes, -y`   Skip confirmation prompts

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--preset`   Use a preset of the platform, by its version or name (e.g. '2.4.8', 'lts'); `madock matrix --platform <platform>` lists them. One that matches none is refused

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--allow-advisory`   Magento download only: security advisory ids Composer may install past for this project (see [Magento and Composer's security advisories](magento.md#magento-and-composers-security-advisories))

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--platform`   Platform (magento2, shopify, custom, etc.)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--platform-edition`   Platform edition (community or enterprise for Magento 2)                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--platform-version`   Platform version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--php`   PHP version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--python`   Python version (custom platform)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--ruby`   Ruby version (custom platform)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--go`   Go version (custom platform)

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--db`   DB version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--composer`   Composer version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--search-engine`   Search Engine                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--search-engine-version`   Search Engine version                        

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--redis`   Redis version

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--valkey`   Valkey version

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--rabbitmq`   RabbitMQ version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--hosts`   Hosts                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--nodejs`   Node.js version                            

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--yarn`   Yarn version                            

* `setup:env`   Generate app/etc/env.php

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`-f`   Force re-create the file

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--host, -h`   Default host


* `shopify` or `sy`   Execute the Shopify command inside the php container. For example: `madock shopify yarn create @shopify/app --template php`


* `shopify:web` or `sy:w`   Execute the Shopify command inside the php container in 'web' folder. For example: `madock shopify:web composer install`


* `shopify:web:frontend` or `sy:w:f`   Execute the Shopify command inside the php container in 'web/frontend' folder. For example: `madock shopify:web:frontend SHOPIFY_API_KEY=REPLACE_ME yarn build`


* `shopware` or `sw`   Execute the Shopware command inside the php container. For example: `madock shopware es:index`


* `snapshot:create`   To create a snapshot of the project. The snapshot will include databases and project files

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`  Name of the snapshot


* `snapshot:list`   List the project's snapshots, oldest first. Supports --json (-j) output


* `snapshot:restore`   To restore a project of the snapshot. The databases and project files will be restored

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--name, -n`  Snapshot to restore, without the prompt


* `ssl:rebuild`   Rebuild SSL Certificates  
                        

* `start`   Starting all containers and services
                        

* `status`   Display the status of the project

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;`--json, -j`     Output in JSON format
                        

* `stop`    Stopping all containers and services
                        

* `uncompress`  Uncompress the project from archive