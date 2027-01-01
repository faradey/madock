**v4.8.9**

Upgrading:
- **A Shopware project set up before this version has Node 18 in its configuration**, and Shopware 6.6 and later build on 20 or later. If you build the administration or the storefront in the container, set the version once: `madock config:set --name=nodejs/version --value=24.24.0` for 6.7, `22.24.0` for 6.6.10, `20.20.2` for 6.6 before that, then `madock rebuild`.

Changed:
- **A new Shopware project gets MariaDB 11.4** from 6.6 on, which Shopware recommends, where it got 10.11. Existing projects keep the version in their configuration.

Fixed:
- **`start` and `rebuild` warned that MariaDB after 10.11 was newer than Shopware supports** on 6.6 and later. The line is 11.8 now, and 12.3 from 6.7.14.0, as in Shopware's own tests.
- **A new Shopware project got Node 18 whatever its release.** `setup` wrote the installation's default and did not ask the matrix. It gets the release's own now: 24 for 6.7, 22 from 6.6.10, 20 for 6.6 before that, 18 for 6.5 and 16 for 6.4.
- **The warning about a newer version compares Node by its major**, on every platform: Node 22.22 was named as newer than 22.20. On Shopware 6.7.6 and later it also accepts Redis 8.2 and Valkey 9.0, which Shopware tests.

**v4.8.8**

Changed:
- **A new Shopware project gets PHP 8.4** from 6.6.10.0 and from 6.7.0.0 on, where it got 8.3, **and OpenSearch 2.17.1** from 6.6 on, where it got 2.8.0. Existing projects keep the versions in their configuration.

Fixed:
- **`start` and `rebuild` warned that PHP 8.4 was newer than Shopware supports.** The matrix held PHP 8.3 for everything from 6.6 on. It follows the requirement of `shopware/core` now: 8.4 from 6.6.10.0 and 6.7.0.0, 8.5 from 6.6.10.11 and 6.7.6.0.
- **The same warning for OpenSearch after 2.8** on Shopware 6.6 and later. Shopware recommends 2.17.1 there and supports 3.1 from 6.7.3.1; before that the line is 2.19.

Added:
- **`<newest>` in a [version matrix](docs/version_matrix.md) rule**: the newest version a release supports, where a new project should get an older one. The warning counts from it, and `madock matrix` shows it, in the text and as `newest` in the JSON. Shopware uses it for PHP 8.5: supported, but Shopware 6.7.17.1 raises a deprecation there for each product it reads, and `bin/console` keeps them in memory (272 MB against 88 MB over 5,800 products).

**v4.8.7**

Fixed:
- **Removing an isolated project took the nginx base image with it** (4.8.6). `project:remove` and `prune --with-volumes` remove every image the compose file names, and `tool-ports` named the one all projects build nginx from. The next build of any project had to fetch it again, and failed without a connection to Docker Hub. `tool-ports` has an image of the project's own now, as nginx has. Found by a test that builds with the network closed right after an isolated project was removed.

**v4.8.6**

Upgrading:
- **An isolated project with a tool on gets one more container, `tool-ports`**, after `madock rebuild`. The tools keep their ports and pages.
- **A port that a service of your own declares may open.** In an isolated project, a service in your [override file](docs/docker_compose_override.md) that is on the `isolated` network only had its `ports:` ignored by docker. They work now. Remove the ones you do not want, or write them as `127.0.0.1:8085:80`.
- A service of your own with no `networks:` in an isolated project is on docker's ordinary network and has a way out, as before. Give it `networks: [isolated]` to take that away.

Fixed:
- **The tools of an isolated project could reach the internet.** With `isolation/enabled`, Grafana and what it collects with, phpMyAdmin, pgAdmin, Mongo Express, Kibana, OpenSearch Dashboards, RabbitMQ, Artemis, Kafka, Kafka UI and Selenium were on the ordinary network beside the internal one. [docs/isolation.md](docs/isolation.md) said that only nginx had one. Code in the project could send data out through any of them: a query given to Grafana leaves from Grafana. Measured on 2026-12-31: RabbitMQ and every container of the Grafana stack opened a connection to a public address. They are on the internal network only now. Docker publishes no port of such a container, so `tool-ports` holds the tools' ports and passes connections in to them, and to nothing else. It finds them by what the compose files declare, so a service of your own works the same way with no setting: [docs/isolation.md](docs/isolation.md#a-service-of-your-own). Varnish keeps an ordinary network, as nginx does, because the site is served through it.
- **`claude/enabled` with `isolation/enabled` made a compose file docker refused**, and the project did not start. It starts now; the assistant has no network there, so it cannot reach its API. [docs/ai_assistants.md](docs/ai_assistants.md).
- **`php/xdebug/enabled` on an isolated project without PHP made a compose file docker refused** as well.

Tests, proven by breaking the code:
- `TestAnIsolatedProjectHasOneWayIn` renders every platform isolated with every service on, and fails for a service on any other network, for a file that is not valid YAML and for a port forwarded to a service that is not on its list. It fails on the old templates for each of the tools.
- The forwarder's unit tests cover a service of the project's own in each form of `ports:`, and check that a database's port stays closed.

New end-to-end tests:
- `TestAToolOfAnIsolatedProjectOpensAndHasNoWayOut` opens RabbitMQ's page, its AMQP port and a page of a service from the override file, and looks for a route out of each container. On 4.8.5 it finds one.
- `TestAnIsolatedProjectBehindVarnishOpens` asks for the site through the shared proxy and varnish.

**v4.8.5**

Upgrading:
- **Check the MySQL and MariaDB dumps you keep.** A dump made by `db:export` or `remote:sync:db` before this version may be missing rows (see below). It has no stored procedures, functions or events, and its `SQL SECURITY INVOKER` views come back as `DEFINER`. Take a new dump of any database that is still there.

Fixed:
- **`db:export` and `remote:sync:db` lost table rows on MySQL and MariaDB, and exited 0.** The filter that takes `DEFINER` out of the dump ran over the data too, from "DEFINER =" up to the next `*`. mysqldump writes all the rows of an INSERT on one line, so a value with the first and a later value with the second took every row between them out of the dump. mariadb-dump writes a row per line, and there a value lost its middle. Measured on 2026-12-30 on MySQL 8.4 and MariaDB 11.4: of four rows one was gone and another cut. The filter now takes out only the definer account, and only at the start of a line, where the dump tools write it.
- **The same filter turned `SQL SECURITY INVOKER` views into `DEFINER` ones.** A view keeps its security type now.
- **`db:export` left stored procedures, functions and events out of the dump.** They are in it now. From a database the project shares with other projects they are still left out, because the project's account may not read them, and `db:export` says so. `remote:sync:db` does not add them: the account on the remote server may not have the rights. [docs/database.md](docs/database.md#export).
- **`db:export` could report success over a cut file.** The end of the gzip stream is written when the file is closed, and an error there went unseen: on a full disk the file was cut and the command said "Database export completed successfully". Read from the code, not reproduced. The error is reported now, and the cut file is removed. The same for PostgreSQL and MongoDB dumps.

Tests, proven by breaking the code:
- The filter runs over real dumps of MySQL 8.4 and MariaDB 11.4. With the old filter put back, rows 2 and 3 do not come through and the `INVOKER` view loses its type.
- A gzip stream whose last flush fails must give an error and leave no file. With the error dropped, the test fails.

New end-to-end tests:
- `TestDumpKeepsRowsAndStoredObjects` and `TestDumpKeepsRowsAndStoredObjectsOnMySQL` take a dump of rows, a trigger, a procedure, a function, an event and two views, empty the database, import the dump and look for each.

**v4.8.4**

Upgrading:
- **`db:import` into PostgreSQL fails where it used to print errors and go on.** That includes a dump that names a role or a setting your server does not have, and a dump of `db:export` over tables that are already there. `--force` keeps the old way.

Fixed:
- **`db:import` into PostgreSQL reported success over a dump that failed.** `psql` goes on past an error and exits 0, so a database that held a part of the dump ended in "Database import completed successfully". Measured on 2026-12-29 with a dump that has one bad statement. The import stops at the first error now, rolls back what the dump had done, and exits with an error. With `--force` it goes on, and says how many errors it went past. MySQL and MariaDB already stopped. [docs/database.md](docs/database.md#import).
- **`db:execute --json` on PostgreSQL failed for a query with a column called `t`**: "function row_to_json(...) does not exist". The wrapper around the query used the same name.
- **`rebuild --no-cache` could leave the containers on the old packages and report success.** The build took its base image from the registry, and the machine kept its own older copy of the same tag. The `up --build` that starts the containers begins from that copy, and under it the cache still held every old layer. Measured on 2026-12-28: the build installed PHP 8.5.14, the containers ran 8.5.13. The base images are pulled first now, so both builds start from the same one, and a later plain `rebuild` keeps the new packages too. If you ran `rebuild --no-cache` for a security fix, check the version inside the container (`madock cli "php -v"`) and run it again after the update. Where a Dockerfile of your own takes the name of its base from an `ARG` or sets `--platform`, madock cannot pull it by name and says so.

Tests, proven by breaking the code:
- `TestPostgresImportStopsAtTheFirstError` imports a broken dump into a real PostgreSQL, with `--force` and without, and looks at what is left. The unit tests fail on each of nine breakages.
- `TestRebuildNoCacheRunsTheImageItBuilt` makes the machine's copy of the base image an old one and asks the container which image it runs. It fails with the old order.
- `TestTheBaseImagesArePulledBeforeABuildWithoutCache` checks the order of the docker calls.

**v4.8.3**

Upgrading:
- **Dumps and snapshots can be read by their owner only.** If another account of the machine collects them (rsync or a backup agent that is not root), run it as the account that owns madock, or as root.

Fixed:
- **`db:export`, `remote:sync:db` and `snapshot:create` left the whole database readable to every account of the machine.** The files got the umask's mode, which on a usual server is `0644` in a directory anybody may enter. They are `0600` now, and `projects/<project>/backup/db` and `backup/snapshot` are `0700`. The first dump or snapshot after the update closes its directory, and with it what earlier versions left there. To close both at once: `chmod 700 <installation>/projects/*/backup`.
- `remote:sync:db` makes its temporary dump in `/tmp` of the remote server. That file is closed to the server's other accounts too, for the time until it is downloaded and removed. Where the remote server has madock of its own, its version decides.

Tests, proven by breaking the code:
- The tests take the umask away and check the mode of a dump of each engine, of a snapshot's archive, of a downloaded dump and of the file on the remote side. The dump and snapshot end-to-end tests check the modes on a real machine.

**v4.8.2**

Fixed:
- **The flag that setup gave for Magento 2.4.9 no longer got past Composer.** Setup printed `--allow-advisory` with two predis ids. On 2026-12-25 two new advisories, `PKSA-9dc3-9gw5-3ypy` and `PKSA-hqv4-17sz-1xjt`, covered every `predis/predis` 2.x that 2.4.9 needs, and a download with that flag failed. Setup names no ids now: it says to accept the ones Composer names when it refuses, as it did for older releases. Measured with Composer 2.10.3: with `PKSA-b567-hr8h-6y87` and the two new ids 2.4.9 resolves. A store that is already installed is not affected. [docs/magento.md](docs/magento.md#magento-and-composers-security-advisories).

Added:
- **`service:enable manticore` runs Manticore Search**, off by default, wherever OpenSearch can run: the custom, Magento 2, Shopware, PrestaShop, WooCommerce and Sylius platforms. The image is `manticoresearch/manticore`, 32.1.3 by default; the menu offers 32.1.3, 29.9.0, 28.6.6 and 27.1.5. Containers reach it at `manticore:9308` (HTTP) and `manticore:9306` (MySQL protocol). It asks for no password, so both ports are published on `127.0.0.1` only; `info:ports` lists them as `manticore` and `manticore_mysql`. The data is in the `manticore_vlm_<version>` volume, which snapshots and clones carry. The container has a health check that sends a query. Settings: `search/manticore/enabled`, `repository` and `version`. [docs/manticore.md](docs/manticore.md).

Tests, proven by breaking the code:
- `TestTheHintedFlagNamesNoAdvisory` fails when the hint gives an id in the flag again.
- The Magento platform test accepts the three ids that 2.4.9 needs now.

**v4.8.1**

Fixed:
- **An interrupted `project:clone` could leave the clone's directory as a link to code that was gone, and the next clone of that name was refused** with "is a symlink to …, which does not exist". It concerns clones whose snapshot engine keeps the code; a clone made from archives has no such link. A signal's undo runs beside the command. The command waited for the undo to finish and then made the link, with nothing left to take it away. Once the undo has run, the command makes nothing more, and an engine does not start on a clone already taken back. Measured on zfs with SIGTERM within 0.3 s of the clone's dataset appearing: 15 of 60 clones left the link before, 0 of 60 after. A link left earlier has to be removed by hand.

Changed:
- **The documentation reads as one route, from the first command to the reference.** `docs/` has an index in reading order, with new pages on how madock works, installation, the first project and troubleshooting. Every page links back and on. Commands and settings that the pages had wrong are corrected.

Tests, proven by breaking the code:
- `TestNoLinkIsMadeOnceTheUndoHasRun`, `TestTheEngineDoesNotStartOnceTheUndoHasRun` and `TestAStoppedStepDoesNotHoldUpTheSweep` fail when a step goes on after the undo, when the link or the engine is outside a step, and when a stopped step keeps the lock.
- `src/controller/all/docs_test.go` fails on a dead link or heading, a command that does not exist, and a page outside the route.

**v4.8.0**

Upgrading:
- **The default Elasticsearch is 8.11.4 instead of 8.4.3.** A project that states `search/elasticsearch/version` keeps its version; `setup` writes it there. A project that has Elasticsearch enabled and states no version takes the new one at its next rebuild, with an empty data volume, because the volume's name carries the version: reindex it, or set `search/elasticsearch/version` to `8.4.3` first to stay.

Fixed:
- **Elasticsearch 7.16.3, 7.17.5 and 8.4.3 do not start on a kernel whose `/proc/cgroups` has no `memory` line, which is what Ubuntu 26.04 runs.** The JDK bundled with them fails with a NullPointerException in `CgroupV2Subsystem` (JDK-8287073). The version matrix gave them to Magento 2.4.4, 2.4.5 and 2.4.6, to Shopware 6.4 and to custom projects. Magento 2.4.4 to 2.4.6 and Shopware 6.4 now get 7.17.28, custom projects and the default configuration 8.11.4. Measured 2026-12-19 on Ubuntu 26.04.1, kernel 7.0.0-44, arm64, with the official images: the three old versions exit with that error, both new ones start, and so do 7.10.1 and 7.9.3, which Magento 2.4.3, 2.4.2 and 2.3.7 get. A project set up earlier with one of the three keeps it; on such a kernel change `search/elasticsearch/version` by hand, rebuild and reindex.
- **The matrix named an Elasticsearch that was never published.** 8.11.14 is not on Docker Hub, so a project set up with it could not build the service. It was the choice for Magento 2.4.7, Shopware 6.5 and later, PrestaShop and WooCommerce. It is 8.11.4 now. A project that already states 8.11.14 has to be changed by hand.

**v4.7.20**

Changed:
- **The debug log says what the container saw and how the nginx reload ended.** When a container sees an older version of a generated file, madock writes the file from inside the container and then reloads nginx. The log named that file and nothing else, and it did so for the usual lag of a second or two after a rewrite as well. The line now has the size the container saw and the size on the host, whether the content or only the size was old, and the time since the host's write. Minutes there mean a bind mount that is stuck, which was measured on OrbStack 2.2.5.
- A failed nginx reload is in the debug log too, for the shared proxy and for a project; it was only printed. A successful one is logged only after a write from inside. What is written and when nginx is reloaded did not change.

Tests, proven by breaking the code:
- `TestAnInsideWriteSaysWhatTheContainerSawAndForHowLong` fails when the age is lost and when a stale size is called old content.
- `TestTheLogSaysHowTheReloadEnded` fails when a failure or a success after a write from inside is left out.

**v4.7.19**

Fixed:
- **The first project of a new installation had its application container rebuilt at its first `start`.** `setup` wrote the project's build context before madock's CA existed, so the image was built with an empty one. The first `start` found the CA there, took it for a changed definition and built the image again. With the registry unreachable that `start` could fail, and until it ran the container did not trust `https://*.test`. The certificate is now made before the build context is written. Since 4.5.19; projects set up later on the same installation were not affected, and nothing is rebuilt by this upgrade.

Tests, proven by breaking the code:
- End to end, `TestTheFirstStartAfterSetupRebuildsNothing` fails on 4.7.18: no CA in the container after `setup`, and another container after `start`.
- `TestTheFirstProjectsBuildContextCarriesTheCA` fails when the project is rendered before the certificate is made. `TestWhenACertificateIsIssued` fails when a proxy's first start, a running proxy or a project outside the proxy is treated as another of them.

**v4.7.18**

Fixed:
- **`start` said the containers were up and exited 0 with the database in a crash loop.** It looked twice, a second apart, for a container in docker's `restarting` state. A database that lives some seconds before it dies is `running` at both looks: MySQL or MariaDB refusing its data files does that. A database's container that came up less than 30 seconds ago now has to say in its log that it takes connections. `start` waits for that, up to the same 30 seconds it already gave a restarting container, and exits 1 when the database restarted meanwhile. One that only takes long, recovering after a crash, is not a failure: `start` says it does not take connections yet, names the log, and exits 0. One preparing its data directory for the first time is not waited for, as before. `restart` and `rebuild` start the project the same way. With a healthy database `start` took 4 to 8 s in the tests, on MySQL, PostgreSQL 16 and 18 and MongoDB.

Tests, proven by breaking the code:
- End to end, `TestStartDoesNotPassADatabaseThatDiesAfterSomeSeconds` runs a database that lives five seconds. On 4.7.17 `start` exits 0 there.
- `TestADatabaseThatDiesAfterSomeSecondsIsNotUp`, `TestADatabaseIsWaitedForUntilItTakesConnections`, `TestASlowDatabaseIsNotAFailure`, `TestADatabaseThatComesUpAtLastIsUp` and `TestWhatADatabaseIsNotWaitedFor` fail when the log is not read, when the wait is left out, and when a slow database is taken for a dead one.

**v4.7.17**

Fixed:
- **The first clone after a snapshot rebuilt the PHP image from nothing.** The container that copies a snapshot's data ran on the project's operating system image, `ubuntu:26.04`, and pulled it. In docker's classic image store that changes what a `FROM ubuntu:26.04` is: one that is not on the machine by name is resolved at the registry, to a digest, and one that is there is taken without it, which is another cache key. The classic store is what every engine upgraded from before 29 keeps, and what the overlay2, zfs and btrfs storage drivers are. Measured 2026-12-15 on docker 29.10.1 with overlay2 and the Magento image: the first `project:clone` ran all 30 steps in 4m14s, the second 25 s. With the fix the first clone runs none of them, on overlay2 and on the zfs driver. The helper now has an image of its own, `madock/helper:ubuntu-26.04`, built once from the same base, and the base's name never appears on the machine. The containerd store was not affected.
- A machine where an earlier version has already pulled the base keeps it, and its images have been built against it since. Nothing is rebuilt there by this upgrade.

Tests, proven by breaking the code:
- End to end, `TestASnapshotLeavesNoBaseImageBehind` fails when the helper runs on the base image by its own name: `ubuntu:24.04` is then on the machine after `snapshot:create`.
- `TestTheSnapshotComposeTakesTheHelperImage` fails when the compose file names the base again.
- `TestTheHelperImageIsOnTheMachineWhateverBuildsIt` fails without `--load`: a builder that runs in a container of its own reports success and leaves no image.

**v4.7.16**

Fixed:
- **Setup's hint for Magento 2.4.9 named a predis release that is no longer clean.** It said the first fixed predis was 3.7.1. On 2026-12-14 `PKSA-2579-w4mt-p2q2` flagged predis 3.0.0-alpha1 up to 3.8.0, so 3.7.1 now fails Composer's audit as well, and 3.8.1 is the first clean release. The hint now says only that the fixed releases are all 3.x, so it cannot go stale the same way. The two ids it names for 2.4.9 are unchanged: the new advisory does not cover 2.x.

**v4.7.15**

Added:
- **`memory`** reports a container's memory from its cgroup: usage now, the kernel's peak since the container started, the limit and the OOM kills. Nothing in madock reported memory, and `docker stats` has no peak at all. An OpenSearch container was OOM-killed at a 4g limit by a spike shorter than two seconds that no poller saw. The peak here is `memory.peak`, which the kernel keeps for every cgroup: the highest charge it ever made, exact rather than sampled. `madock memory` lists every running service of the project, `madock memory <service>` one of them, and `--container <name>` any container, inside a project or not. `--watch` samples usage every `--interval` ms (default 500) for `--duration` seconds (default 60), and its summary says whether the kernel's peak rose during the window. Measured on a sandbox: a 300 MiB spike lasting 0.14 s, sampled every second, peaked at 4.5 MiB in the samples and at 304.8 MiB in `memory.peak`. Both answer `--json`. It reads cgroup v2 only, from inside the container, and needs `sh` there.
- `GlobalWith` also takes a long flag with its value attached, so `--container=name` runs outside a project as `--container name` does.

Fixed before release: killing `docker exec` does not stop what it started. The sampling loop went on in the container after the client took SIGINT. The loop now says its pid first, and an interrupted watch kills it by that pid; its count still bounds it if that kill never arrives.

Tests, proven by breaking the code:
- `TestSummarizeCatchesASpikeBetweenSamples` fails when the new-peak verdict is taken from the samples instead of the kernel's peak.
- `TestProbeScriptIsBounded` fails when the loop no longer breaks on its count.
- `TestParseReadingUnlimitedIsNoLimitNotZero` fails when `max` in `memory.max` is read as a zero limit.

**v4.7.14**

Added:
- **`mail:list` and `mail:show <id>`** read the mail Mailpit caught, from the terminal. Every project on the machine sends to the one Mailpit the proxy runs, and until now the only way to read a message was its web page: a browser, and on a server an ssh tunnel to one. A check that has to look inside a message could see that it had been sent, not what it said. Seen on a Magento stand: whether a second website's order confirmation links to that website's base URL or to the default one. `mail:list` shows the newest messages (`--limit`, `--start`, `--search` in Mailpit's own syntax). `mail:show` prints the headers and the text body; a message with no text part prints its HTML and says so on stderr. `--html` prints the HTML body alone, `--raw` the source as it arrived. Both answer `--json`. They read the API at the address `proxy/mailpit/interface_ip` publishes port 8025 on, and run anywhere: what they show belongs to no one project. With Mailpit disabled they say so rather than report a port nobody serves.

Tests, proven by breaking the code:
- `TestBaseURLFollowsThePublishedInterface` fails when an every-interface address (`0.0.0.0:`) is used as the address to connect to rather than loopback.
- `TestShowFallsBackToHTMLAndSaysSoOnTheSide` fails when a message without a text part prints only its headers, which is how a Magento mail would look.

**v4.7.13**

Added:
- **`project:hosts --name <project> --set <old>=<new>`** renames a registered project's host names from anywhere and applies them to the shared proxy in place, certificate included. It is meant for a copy restored or cloned next to its original with a domain suffix, taking the original's names back once the original is removed. `config:set` could write the same key, but only from inside the project and without asking whether the name was free. The proxy render refuses a domain two projects claim, and it runs on every start of every project. So a clash written that way stopped every project on the machine from starting until somebody edited a file. This command asks the render's own question first, of every registered project, running or not, and writes nothing on a clash. It also refuses a name that comes from the project's committed `.madock/config.xml`, which would win over what it writes. The project's own containers take the new names on its next `restart`. Addresses an application stores itself (a Magento base URL) are not changed.

Tests, proven by breaking the code:
- `TestARestoredCopyTakesItsNameBackOnlyOnceTheOriginalIsGone` is refused while the original routes the name and passes once it is gone. It fails with the clash check off. It also fails when only running projects are asked: the original in the test has never started.
- `TestANameFromTheProjectsOwnFileIsRefused` fails when the committed file is not consulted.
- End to end, `TestProjectHostsRenamesAndTheRunningProxyServesIt` runs against two running projects. It checks the refusal, then that the new name reaches `proxy.conf` and the certificate the running proxy offers, and that the project's restart still serves it.

The duplicate-domain check moved out of the proxy render into one function that both use.

The end-to-end certificate check now asks again until its deadline when it is offered another host's certificate, as it already did when nothing answered. `nginx -s reload` returns once the signal is sent, and an old worker answers with the old certificate for a moment. Measured on `project:hosts` in the VM: the old certificate right after the command, the new one three seconds later, with the certificate's names already rewritten.

**v4.7.12**

Fixed:
- **`project:remove --registry-only` said it removed what it keeps.** Before you confirm, the command lists what it will remove, and it read "containers, images and volumes of the project". It removes only the containers: volumes and images stay on purpose, because this removal is allowed even where destructive commands are switched off. Seen on a server: the project's database volume was still on the disk afterwards, and `project:orphans` listed it. The line now says the volumes and images stay and that `project:orphans` lists them. All three removals now print that line from the same flag they pass to `docker compose down`. The `--registry-only` help says the same.
- **`project:orphans --json` exited 0 when a source could not be read.** The text listing exits non-zero in that case, as the docs say. A check that only read the exit status took "could not tell" for "nothing left". `--json` now exits 1 when `unknown` is not empty. When orphans are found it still exits 0, as before.

Tests, proven by breaking the code:
- `TestEveryRemovalSaysWhatItsDockerDownTakes` parses `remove.go` and holds each removal's printed line to the flag of its `removeRegistered` call. It fails with the registry-only removal printing the volumes line: "removeRegistryOnly: prints dockerTargetLine(true) and removes with withVolumes=false".
- `TestJSONExitsNonZeroWhenASourceCouldNotTell` fails when `unknown` exits 0.

**v4.7.11**

Fixed:
- **An interrupted `project:clone` could still leave its snapshot engine storage behind.** SIGTERM starts the undo on one goroutine while the clone keeps writing its runtime files on another. When the undo removed the runtime directory first, the writer failed and ended the process through the standard library's `log.Fatalf`, which exits on the spot. It did not wait for the undo, so the clone's storage stayed. Measured on a zfs machine: 2 interrupted clones out of 5 left the dataset behind, both stopped at the runtime writer. Eleven calls to the standard `log.Fatal`, `Fatalf` and `Fatalln` outside the logger now go through `logger.Fatal` or the new `logger.Fatalf`. These run the exit hooks and wait for a signal's undo to finish. The calls were in the runtime writers (project, nginx), the config loader, `remote_sync`, `uncompress` and a v240 migration.

Tests, proven by breaking the code:
- `TestEveryFatalRunsTheHooks` now covers `Fatalf`. It fails when `Fatalf` skips the hooks.
- `TestNothingEndsThroughTheStandardLogFatal` parses every Go file under `src` and fails on a standard `log.Fatal*` call outside the logger. With the runtime writer's two calls put back, it names both lines.

**v4.7.10**

Fixed:
- **An interrupted `project:clone` into a directory that already existed left a broken link there.** When a snapshot engine keeps the code in its storage, the clone's directory becomes a link to the code. The undo removes that storage, but the link stayed. Because the directory was there before, the undo treated it as somebody else's and left it alone. The next clone of the same name was refused with "is a symlink to …, which does not exist". Found by an end-to-end test of an interrupted zfs clone. The undo now removes the link and puts the directory back, empty and with its old mode. A directory created by the run goes away entirely, as before.

Tests, proven by breaking the code:
- `TestTheUndoPutsBackADirectoryThatWasThereBefore` fails when the undo does not remove the link ("still a link"). It also fails when the link is removed but the directory is not put back ("the clone's directory is gone").
- `TestTheUndoRemovesALinkInADirectoryItCreated` checks that a directory the run created leaves nothing behind.

**v4.7.9**

Fixed:
- **An interrupted `project:clone` left the clone's snapshot engine storage behind.** The undo removed the clone's containers, project directory, runtime and registry entry, but not the zfs dataset, btrfs subvolume or reflinked directory an engine had made for it. Measured on a zfs machine: 5 SIGTERMs out of 5 left the dataset, `project:orphans` listed it, and the next clone of the same name was refused with "dataset … already exists". Snapshot engines can now implement `snapshotengine.CloneDiscarder`. The undo calls it after the containers are gone, and only for storage that did not exist when the clone began; storage that was already there is left alone. If the removal fails, the undo warns and carries on.

Tests, proven by breaking the code:
- `TestTheUndoTakesBackTheClonesStorage` fails when the undo does not call the engine.
- `TestTheUndoLeavesStorageThatWasThereBefore` fails when storage that existed before the clone is removed as well.
- `TestAKeptCloneKeepsItsStorage` checks that a finished clone keeps its storage after a later undo and sweep.
- Not covered: the two calls in `Execute` that arm the undo before the engine clones, since `Execute` needs a project.

**v4.7.8**

Fixed:
- **`project:orphans --remove` could not clean up a project whose run was killed.** When a run dies after the project's directory and registry entry are gone — a full disk, a killed process — its stopped containers stay behind. `project:remove` no longer knows the project, and `project:orphans --remove` refused while any container carried its label, so no madock command could remove them. Now stopped containers that this installation made (their compose working directory is under its `aruntime/projects`) are removed first, followed by volumes, networks and images. A running, paused or restarting container still refuses the whole removal. So does a stopped container made by another madock installation on the same docker, because that installation may still know the project. Containers are removed without `--force`, and if docker refuses one, nothing else is touched.

Tests, proven by breaking the code:
- A running, paused, restarting or removing container among stopped ones refuses the removal. Broken by treating every state as stopped: the refusal test and the plan test fail.
- A stopped container whose working directory lies outside this installation's runtime, or which has none, refuses the removal. Broken by skipping that check: the test fails for all four directories.
- A registered project's containers are never planned, even with the refusal taken out. Broken by planning containers regardless of the registry: the plan test fails.
- The e2e test `TestOrphansRemoveTakesOnlyAForgottenProject` now also removes a killed run's stopped container and its volume, and still refuses a container that carries no working directory of this installation.

**v4.7.7**

Fixed:
- **Setup told a Magento 2.4.9 download nothing, and Composer refuses it.** 2.4.9 requires `predis/predis ^2.0`, and two advisories, `PKSA-f9j7-4qg7-xnh7` and `PKSA-b567-hr8h-6y87`, now cover every 2.x release; the first fixed one is 3.7.1. As of 2026-12-10 (Composer 2.10.3) no released Magento installs as it is. Setup now warns for 2.4.9 too, names predis and both ids, and gives the exact `--allow-advisory` value — with those two accepted 2.4.9 resolves. 2.4.10, which requires predis `^3.5`, is not warned about.
- The warning for releases below 2.4.9 no longer sends the reader to "2.4.9 or later", which Composer refuses as well.

Tests, proven by breaking the code:
- 2.4.9 and 2.4.9-p1 are warned about, 2.4.10 is not. Broken by moving the boundary back to 2.4.9: four tests fail.
- No warning recommends a release that is blocked too. Broken by restoring "choose 2.4.9 or later": the test fails for 2.4.8 and 2.4.7.
- The 2.4.9 hint is the whole flag. Broken by printing one id: "the hinted value does not parse as two ids".
- An edition that refuses `--allow-advisory` is not offered it for 2.4.9 either. Broken by skipping that check: the test fails.
- The Magento platform test installs 2.4.9 through `--allow-advisory` with the two predis ids and checks they land in the project's `audit.ignore`; it installed 2.4.8, which eighteen jwt-framework advisories block. Green on a test VM (2.4.9 installed, the storefront answered 200). Broken by not writing the ids into the project's composer.json: Composer refuses on predis and the test fails.

Documentation:
- `docs/magento.md`: the section is now "Magento and Composer's security advisories" (it covered releases below 2.4.9 only) and gives the 2.4.9 command.

Tests:
- **The Shopware platform test is removed.** It installed a pinned Shopware release from public packages, and Composer stops installing a release the day a security advisory names it: the pin was moved four times between August and December 2026, the test was skipped once, and it failed the full run behind 4.7.6 on advisory data alone. Nothing it failed on was madock's. Installing Shopware (`setup --download --install`) is no longer proven by any run; the Shopware CLI tests in the suite stay.

**v4.7.6**

Fixed:
- **`madock compress` deleted the project's files even when the archive had not been written.** It archives the project directory into `madock_compressed_project.zip` and then removes everything else. Every error on the way — the archive that could not be created, a file that could not be read, a write that failed on a full disk — was printed and stepped over, and the files were removed all the same. Now the archive is written under a temporary name, read back, and compared with what was walked; only then is anything deleted. Any failure ends the command with exit 1 and the files untouched.
- **A project restored with `uncompress` had lost its permissions and its symbolic links.** An executable came back as a plain file, a link to a file as a copy of it, a link to a directory not at all. The archive now keeps modes and links, and `uncompress` restores them; an archive made by an earlier version still restores as before.
- `compress` refuses a project that is already compressed instead of writing an archive of the archive over it, and refuses a socket, device or pipe it could not archive.
- `uncompress` keeps the archive when it fails, as it always removed it only on success, and now says so and exits 1.

Tests, proven by breaking the code:
- Nothing is deleted when a file cannot be archived. Broken by going on to the delete after a failed write, as the old code did: the test fails with "compress reported success with a file it could not read".
- A compressed project comes back as it was — modes, links, an empty directory. Broken by writing entries without their file mode: the test fails on the first restored directory.
- A second `compress` is refused, and an entry named `../x` is refused by `uncompress`. Broken by removing each check: "a second compress wrote over the archive", "an entry named ../escaped.txt was accepted".

Documentation:
- **Every command is documented.** `docs/commands.md` lists all 90 with their options, taken from what `madock help` and `madock <command> --help` print. Seven had no mention anywhere: `claude`, `opencode`, `open`, `compress`, `uncompress`, `project:orphans`, `wp`. `compress` now says what it does before anybody runs it: it archives the project directory and then deletes the files.
- **Every setting is documented.** `docs/config_reference.md` lists the 291 keys of the default configuration with their defaults, read from the config the binary carries; 158 of them were in no document.
- New pages: `docs/woocommerce.md` (the one platform that had none) and `docs/ai_assistants.md` (`claude`, and the `opencode` sandbox: what it can and cannot reach).
- `docs/scopes.md` said `scope:set` creates a scope. It only switches — a new name is answered "There is no such scope" — and `scope:add` creates one.
- `llms.txt` named settings and a command that do not exist (`nginx/ssl`, `search/engine`, `db/phpmyadmin`, `magento/cloud`, `cron/jobs/d0`, `remote_sync`) and missed six platforms. Rewritten from the command list and the default configuration.
- README links the pages nothing led to: the version matrix, cloning a project, the remote server settings.

**v4.7.5**

Fixed:
- **A project's first registry config took the umask's permissions, not the ones madock writes configs with.** The first time madock runs in a project whose repository carries `.madock/config.xml`, it copies that file into `projects/<name>/config.xml`. The copy was made with the process umask, and every later write keeps the mode a file already has, so where configs are meant to be owner-only the registry config stayed readable by the group or by everyone. The same copy wrote `project-config-snapshot.xml`. Both now get the configured config mode; a snapshot left loose by an earlier version is narrowed the next time it is refreshed. A registry config already registered keeps its mode: `chmod` it by hand.

Tests, proven by breaking the code:
- A first registration and the config snapshot are written with the configured mode. Broken by going back to the plain copy: both fail with `644`, and a loose snapshot stays `664`.
- The copy helper sets the mode on a new file and narrows an existing one. Broken by dropping its `chmod`: the existing file stays `664`.

**v4.7.4**

Fixed:
- **`project:clone` opened owner-only files to others.** It copied the source project's registry directory with the process umask, so a file only its owner could read arrived in the clone readable by the group or by everyone: the registry config and any key or credentials file kept beside it. Each file now keeps the source's permissions, and the clone's registry config is never looser than madock itself writes one. Clones made earlier keep what they got: `chmod 600` the files in `projects/<clone>/` whose originals are owner-only.

Tests, proven by breaking the code:
- Copying a registry directory keeps each file's permissions and holds the config to the configured limit. Broken by ignoring the source's permissions: every case fails. Broken by dropping the limit: the loose config stays loose.

**v4.7.3**

Fixed:
- **The 4.7.0 migration that keeps existing projects on Ubuntu 22.04 wrote encrypted passwords back in plain text.** It read each registry config with the parser, which decrypts, and wrote the result without encrypting it again, so on an installation with a secrets provider every encrypted value of every project it pinned landed in that project's registry config in plain text. Found on a live server on 2026-12-08. The 3.9.8 key renames wrote the same way, and so did `scope:set` and `scope:add`. All three now encrypt secrets before writing. Without a provider nothing is encrypted and nothing changes.
- An installation already on 4.7.0–4.7.2 with a provider keeps whatever the migration wrote: the migration does not run again. Re-encrypt a registry config by setting any value in it with `madock config:set`, which writes it back through the encrypting path.

Tests, each proven by breaking the code:
- The os/version pin and the key renames, run against a config holding an encrypted password with a provider installed, leave it encrypted in the file and readable through the parser. Broken by writing the parsed values as read: both fail with the password in plain text.
- `scope:set` and `scope:add` leave an encrypted password encrypted. Broken the same way: both fail.

**v4.7.2**

Changed:
- **Changelog entries and code comments say what was found and when, not who reported it.** No behaviour changes. A test reads every tracked file and keeps it that way; proven by putting a reporter's name back into a comment.

**v4.7.1**

Upgrading:
- **Coming from 4.7.0, a project that was rebuilt on Ubuntu 26.04 by mistake goes back to 22.04 at its next rebuild.** That is a project which stated `os/version` only for a scope that is not active, or one whose registry records no path; the 4.7.0 migration skipped both. Set `os/version` to `26.04` to keep it. Every other project keeps what it runs.

Fixed:
- **The 4.7.0 migration that keeps existing projects on Ubuntu 22.04 skipped two kinds of project, which then moved to 26.04 at their next rebuild:** a project that stated `os/version` only for a scope that is not active, and a project whose registry records no path.
- The migration was written as if the registry config overrode the project's own `.madock/config.xml`. It is the other way round: each layer only fills what the layers before it left unset, and the project's own file comes first. The 4.7.0 notes repeat the mistake ("a registry value would override it").
- What it does now: it writes `22.04` into the registry's default scope of every project, unless that scope already states `os/version` or the installation decides it (`projects/config.xml`, or an installation `config.xml` that differs from the shipped default). A value written there only stands in for the defaults, so it cannot override anything a project states for itself.
- It runs again on installations already on 4.7.0, and a project it pinned is left alone the second time. A project of the two kinds above that was rebuilt on 26.04 under 4.7.0 goes back to 22.04 at its next rebuild; set `os/version` to `26.04` to keep it.

Tests, each proven by breaking the code. Every one reads the outcome through the project config madock builds, not through which file was written:
- The two cases above build on 22.04. Run against the 4.7.0 logic, both fail and report 26.04.
- A project relying on the default is pinned, and its own file is untouched. Broken by never writing the pin.
- A value already in the registry is kept, with no diff. Broken by ignoring it.
- `projects/config.xml` still decides. Broken by ignoring it.
- The installation's `config.xml` decides only when it differs from the shipped default. Broken by letting any value decide.
- A second run changes nothing. A control test checks that, without the migration, a project builds on the shipped default.

Changed:
- **Messages, help texts and the docs describe what madock does.** Seven messages and the help of `config:unset --machine`, `config:list --origin` and `setup --allow-advisory` now say what happens here; where a feature is not part of madock, the message says it is not available in this edition. A test over every string literal, struct tag, the changelog, the README and the docs keeps it so; proven by breaking a help text and a docs heading.

**v4.7.0**

Changed:
- **New projects are built on Ubuntu 26.04.** `os/version` defaults to `26.04` instead of `22.04`. It is the base of every image madock builds itself: php, python, ruby and none.
  - Measured on a clean VM before the change, with each image built by `madock setup`:
    - every PHP version madock offers (8.6, 8.5, 8.4, 8.3, 8.2, 8.1, 8.0, 7.4) builds and runs `php -v`;
    - python, ruby and none build;
    - so does a php image with Node from NodeSource and the headless-browser libraries.
- **The custom python and ruby images install the version the project names.** Until now `python/version` and `ruby/version` were asked by setup, written into the config and read by nothing: the image got the distribution's interpreter, Python 3.10 and Ruby 3.0 on 22.04.
  - Python comes from uv (pinned 0.13.13) as a prebuilt CPython; `python3`, `python` and `pip` point at it, and `venv` works.
  - Ruby is compiled by ruby-build (pinned v20261204.1). A series such as `3.3` takes its newest stable release; an exact `3.3.8` is taken as given.
  - Each build checks that it got the version asked for and fails with both versions named if not.
  - A project with no `python/version` or `ruby/version` keeps the distribution's interpreter, as before.
  - **An existing custom python or ruby project changes interpreter at its next rebuild** if setup wrote a version for it — every one set up by madock has one, 3.12 or 3.3 unless chosen otherwise. A virtualenv made with the old interpreter has to be recreated.
  - Measured on 26.04, each built by `madock setup` on a clean VM: Python 3.14, 3.13, 3.12 and 3.11 in 28–41 s each, `pip` and `venv` working; Ruby 3.4, 3.3, 3.2 and 3.1 in 169–300 s each, bundler installed (2.6.9 on 3.1, 4.1.1 on the others). The compile is paid once per version: the layer is cached.
- **`proxy:reload` inside a project whose proxy is disabled exits 1.** It used to warn and exit 0, so a reload that did not happen read as one that did.

Added:
- **Existing projects stay on the Ubuntu they were built on.** On the first run of 4.7.0 a migration writes `os/version` `22.04` into the registry config of every project that relied on the old default. Their next rebuild produces the same operating system as the last one. To move a project, set `os/version`.
  - A project is left alone when something already states its `os/version`:
    - `projects/config.xml` (`config:set --global`);
    - the installation's `config.xml`, when it says something other than the new default;
    - the project's registry config or its own `.madock/config.xml`, in any scope.
  - A project whose registry records no path is left alone too: its own file cannot be read, and a registry value would override it.
  - The project's own `.madock/config.xml` is never written.
- **`setup --python`, `--ruby` and `--go`**, like `--php`: a custom project in one line, without the prompt. `setup -y` used to write the default every time.
- **`proxy:reload --json`.** stdout carries one document, with the exit status agreeing with `success`, like the other commands that take `--json`.
  - On success: `data.reloaded` is `true`, and `data.project` names the project the render ran on behalf of.
  - On failure: `data.reloaded` is `false` and `data.reason` says which failure it was: `no_project_running`, `proxy_disabled`, `proxy_not_running` or `reload_refused`. These values are for programs and are never renamed; a new failure gets a new value. The sentences printed for people may be reworded.
  - The reason for it: a tool that runs the reload on a server before any project has started has to tell "nothing to apply yet" from a failed reload. Without `--json` the only way was to match the English sentence in stdout.

Fixed:
- **madock run from `/` took the filesystem root for a registered project.** The base name of `/` is `/`, so the project's config path came out as `projects/config.xml` — the installation's own settings, present on every installation. Every command run from `/` acted on a project called `/`: `proxy:reload` created a CA, asked certutil a question, and answered "the proxy is not running" instead of "no project is running". Seen on a server running 4.6.13. The root is now never a project; run from `/`, `proxy:reload --json` answers `no_project_running`, and with a project running, reloads it.
- `proxy:reload` with the proxy stopped printed `the proxy container is not running (<nil>)` on stderr.

Tests, each proven by breaking the code:
- The migration: an unpinned project is pinned and its own file is untouched (broken by not writing the pin); a value in a scope that is not active stops the pin (broken by checking only the default scope); `projects/config.xml` stops it (broken by ignoring it); the installation's `config.xml` stops it only when it disagrees with the shipped default (broken by letting any value stop it); a project with no recorded path is left alone (broken by dropping that case).
- `proxy:reload --json`: every outcome has its own reason (renaming `no_project_running`, giving a stopped proxy `reload_refused`, and dropping the disabled-proxy check each fail it); the JSON field names are fixed.
- Rendered images for a project naming Python 3.12 and one naming Ruby 3.3 are pinned as golden files. Broken by installing a fixed 3.14 and by never taking the Ruby branch: both fail.
- `setup --python`, `--ruby` and `--go` write the version given. Broken by ignoring `--python`.
- The filesystem root is not a project, and asking from it creates nothing in the installation. Broken by dropping the check: the test reports project name `/`, exactly as on the server.

**v4.6.13**

Changed:
- **Magento setup warns that Composer refuses every release below 2.4.9, not only below 2.4.8.**
  - Every 2.4.8 release, 2.4.8 to 2.4.8-p5, requires `web-token/jwt-framework ^3.4`, and packagist's security advisories now cover every 3.x up to 3.4.13, so Composer refuses to resolve it. Setup said nothing for 2.4.8, and the download failed on Composer's error.
  - Below 2.4.8 the warning named two flysystem advisory ids to accept. They no longer suffice: once they are accepted, jwt-framework blocks the same way. The warning now names jwt-framework for every release below 2.4.9 and flysystem additionally below 2.4.8, and lists no ids, since the set grew from two to twenty in six weeks. Composer names the current ones when it refuses.
  - `--allow-advisory` is offered only where it is taken. A layer built on madock can refuse the flag; there the warning ends with "choose 2.4.9 or later".
  - Measured 2026-12-06 with Composer 2.10.3 at PHP 8.4 (8.3 for 2.4.7-p8), dry-run update of a fresh create-project. 2.4.9 resolves.
  - [docs/magento.md](docs/magento.md) says the same, and its examples take the ids Composer lists.

Tests, each proven by breaking the code:
- Every release below 2.4.9 is warned about, 2.4.9 and later are not. Broken by moving the boundary back to 2.4.8: all three tests fail.
- jwt-framework is named below 2.4.9, flysystem only below 2.4.8. Broken by naming flysystem for every release.
- `--allow-advisory` is offered only when the build takes it. Broken by dropping the refusal check.

**v4.6.12**

Changed:
- **`proxy:reload` regenerates the proxy configuration before it reloads, and runs outside a project.**
  - It used to run `nginx -s reload` over the `proxy.conf` already on disk, from inside a project only. A changed general setting reached that file only when a project started, and only for that project's server block: a start re-renders its own block and reuses the cached blocks of the others, and the rate and connection limits are written into every block. The one way to apply it to all projects at once was `proxy:rebuild`, which runs compose down and up and takes every project offline meanwhile.
  - Now it renders the whole file from scratch — every project's block and the preamble that extensions write into, such as realip directives — refreshes the certificate when the host set changed, and reloads nginx in place. No container is stopped or recreated.
  - Inside a project it renders on that project's behalf. Anywhere else it uses the first project with running containers. With none running it refuses with exit 1.
  - A failed reload exits 1 as before, and the configuration is not recorded as applied, so the next start reloads it again.
  - Checked on a development machine: run from a directory that is not a project, exit 0, the recorded applied hash equals the new `proxy.conf`, and a running project still answers through the proxy.

Tests, each proven by breaking the code:
- A general setting changed after two projects started reaches both server blocks. Broken by leaving the per-project caches in place: the second block kept the old burst.
- A failed reload is not recorded as applied. Broken by writing the hash before the reload.
- Inside a project the reload renders for that project and does not ask docker what runs; outside it takes a running project; with none it refuses. Broken by ignoring the current project.
- `proxy:reload` is in the list of global commands.

**v4.6.11**

Added:
- **Apache Kafka on the custom platform.** `madock service:enable kafka [--service-version 4.4.0]`, off by default. Details in [docs/kafka.md](docs/kafka.md).
  - One node in KRaft mode, broker and controller together, no ZooKeeper. Image `apache/kafka`; the picker offers 4.4.0, 4.3.2, 4.2.2 and 3.9.2.
  - The project's containers reach it at `kafka:9092`. The host reaches it at `localhost` on the port `info:ports` lists as `kafka`: the broker has a second listener and advertises that address to host clients. With `ports/publish` off, the host listener is not configured.
  - Replication factors are 1, so consumer groups and transactions work on one broker.
  - Plaintext, no authentication. `kafka/heap` sets the JVM heap (512m by default). `kafka/auto_create_topics` (default `true`) turns topic auto-creation on or off.
  - Data is kept in the `kafkadata` volume. Snapshots and clones carry it.
  - While the service is on, the PHP image is built with `php{version}-rdkafka`. The install does not fail the build when the package is missing, as with memcached.
  - `service:enable kafka_ui` adds Kafbat UI (`kafbat/kafka-ui:v1.5.1`) on the port listed as `kafka_ui`.
  - Checked on a local custom PHP 8.4 project:
    - produce and consume from the broker's own CLI, from PHP (rdkafka 6.0.5), and from a host client through the published port;
    - messages survive a `rebuild`;
    - the UI sees the cluster;
    - 3.9.2 starts on a fresh volume. Over a 4.4.0 volume it refuses to start (`Can't read version 4 of BrokerEndpoint`), as the docs say.

**v4.6.10**

Fixed:
- **The port registry no longer ends the process in the middle of an undo.**
  - `ports.Registry.RemoveProject` called `logger.Fatal` when `aruntime/ports.conf` could not be written. Undos call it: `project:clone`'s and an extension's `snapshot:import`'s. A write error there ended the process half way through the undo, before the command answered. Now it returns the error.
  - `project:remove` still fails loudly on that error.
  - `project:clone`'s undo carries on to the end, as it already does with its other removals.
- **`ForgetApplied` says what it could not remove.** It returns the error of a record it could not delete, so that an extension's `snapshot:import` can report what its undo left.
  - A record that is not there is not an error.
  - It no longer creates the cache directory just to forget nothing in it.
  - `project:remove` fails on the error.

Tests, each proven by breaking the code:
- `TestRemoveProjectSaysWhenTheRegistryCannotBeWritten` ends the test binary (`ports.conf: is a directory`) when `RemoveProject` goes back to `save`'s Fatal.
- `TestForgetAppliedSaysWhatItCouldNotRemove` has two failure modes:
  - it fails when the error is dropped;
  - it fails when forgetting makes the cache directory.

Removed:
- **`ssl` no longer writes `certutil_db_passwd.txt` or carries a `certutil -N` branch.** The password file was written first and `certutil -N` ran only when that write failed, so on every machine the branch never ran; `certutil -A` creates the `sql:` database in `~/.pki/nssdb` on its own. The empty `certutil_db_passwd.txt` left in the runtime by earlier versions is harmless and can be deleted.

**v4.6.9**

Fixed:
- **A `project:clone` ended by a signal takes the half-made clone back, as one a docker failure ended does.** The undo ran only from `logger.Fatal`, and SIGTERM is not Fatal. A client that runs madock over ssh sends SIGTERM when its own deadline passes, then closes the session. The clone's registry entry, runtime and directory stayed, and the next clone of that name was refused as existing. An extension's `snapshot:import` has the same undo and the same gap; found reading its code while reviewing such a client.
  - Registering an undo with `logger.OnFatal` now also catches SIGTERM, SIGINT and SIGHUP. Each runs the same hooks Fatal runs and ends with 128 plus the signal's number (143 for SIGTERM), as a shell reports a process the signal killed.
  - SIGPIPE is ignored from then on, as an extension's `backup:create` already did. A write to a stdout whose reader has gone used to be a silent exit; now the command carries on to its own end.
  - When madock leads its own process group (as the command of an ssh session, or a shell's job), the processes it started (docker, tar) are stopped first.
  - Ending the process is claimed by one goroutine (`logger.ClaimExit`, `logger.Exit`). The main goroutine reaching Fatal because the signal killed its docker used to end the process half way through the undo. Now it waits.
  - The main goroutine can still go on while the undo runs: `GetActiveProjects` swallows the failure of a killed `docker ps`. On the test VM the undo took 0.4 s. So after a signal the clone is removed a second time (`sweep`).
  - A clone the undo took back is not reported as made.

Tests, each proven by breaking the code:
- `TestASignalRunsTheUndoAndEndsWithItsCode` runs the test binary in its own process group, with a child it waits on and a slow undo, and sends SIGTERM. It fails without `signal.Notify` (killed, no undo), without the exit claim in `runFatalHooks` (exit status 1, the undo cut short), and without stopping the children (the child is left running).
- `TestAClosedStdoutDoesNotEndACommandWithAnUndo` fails (`signal: broken pipe`) without ignoring SIGPIPE.
- `TestACloneTheUndoTookIsNotKept` fails when `keep` does not look at the undo.
- `TestTheSweepTakesWhatWasWrittenDuringTheUndo` fails with an empty sweep, and when the sweep removes a clone that was made.
- `TestASignalTakesAHalfMadeCloneBack` (end to end) sends SIGTERM to a real `project:clone` once its registry entry exists. It checks exit status 143, no registry entry, no runtime, no containers, and that the name can be cloned again. It failed with `signal.Notify` taken out.

**v4.6.8**

Added:
- **Quiet mode is for agents: progress held back, the error printed, a long output's bulk in a file; `output/quiet` makes it the default.** An AI agent or a script reading madock's output pays for every line, and a rebuild's build and pull progress is most of them. Under `-q` nothing Docker prints reaches the screen while a step succeeds.
  - **When a step fails, its error is printed, never only a path to it.** The agent needs the error nearly every time. Reading it from a file is one more tool call, which resends the whole conversation and costs far more than the error's few hundred characters.
  - **An output of up to 20 lines and 2000 characters is printed whole**, and no file is written.
  - **A longer one is printed as its end** (up to 20 lines and 2000 characters, where Docker states the error). If an earlier line reads as an error, it comes first. The report closes with `Full output, <N> lines: <path>`; the file is in `aruntime/output/` beside `debug.log`.
  - The newest 20 files are kept. On the screen, a line is cut at 500 characters and blank lines are dropped (BuildKit puts one between every two lines of its error block).
  - Measured on a test VM with a build on a base image that does not exist: the report is Docker's error block whole, `1 | >>> FROM ubuntu:99.04` included.
  - Before, quiet mode discarded the output outright, so a build that failed under `-q` ended with `exit status 1` and nothing about why. `output/quiet` (default `false`, so nothing changes until it is set) makes quiet mode the default for a project or, with `config:set --global`, for the installation. `--verbose` prints everything for one run, and `-q` with `--verbose` is refused. The non-interactive steps madock runs inside containers for these commands are held back too: cron on start and rebuild, chown, the volume restore of `project:clone` and `snapshot:restore`. Interactive commands keep the terminal. `madock mcp` already ran start, stop, restart and rebuild with `--quiet`; its instructions and those tools' descriptions now describe the report and say to read the file only for what the error on screen does not say. Documented in `docs/quiet_mode.md`.

Changed:
- **`-q` is listed only by the commands it does something for.** It was part of every command's arguments, so most commands took it, did nothing with it, and promised in `--help` to "suppress Docker build/pull output". It now belongs to start, stop, restart, rebuild, setup, prune, `proxy:*`, `service:enable/disable/restart`, `debug:*`, `snapshot:create/restore` and `project:clone/remove`. Every other command still accepts `-q` and `--quiet` and drops them before parsing, so a script or the MCP server that passes them everywhere keeps working. Those commands' help no longer lists the flag.
- **`stop` has a quiet mode.** It parsed no arguments, so `stop -q` printed everything; the MCP server's `madock_stop` passed `--quiet` to it for nothing.

Tests, each proven by breaking the code:
- `TestALargeFailureShowsTheErrorAndKeepsTheBulkInAFile` fails when only the last line is printed, and when the earlier first error is left out.
- `TestASmallFailureIsPrintedWholeWithoutAFile` fails when a short failure is put in a file as well, and when blank lines reach the screen.
- `TestTheEndShownIsBoundedInBytes`, `TestAVeryLongLineIsCut` and `TestOnlyTheNewestOutputsAreKept` cover the bounds.
- `TestQuietComesFromTheFlagsThenTheConfiguration` fails when `--verbose` does not override `output/quiet`.
- `TestACommandWithoutQuietModeDropsTheFlag` fails (`unknown argument -q`) when the flag is not dropped.
- `TestHelpListsQuietOnlyWhereItWorks` checks the help.
- `TestQuietModeHoldsDockerBackAndKeepsAFailureInAFile` (end to end) runs start, `stop -q`, `status -q`, `output/quiet`, `--verbose`, and a rebuild on a base image that does not exist (`os/version` 99.04). It then checks that Docker's error is on the screen, and reads the file when the report names one. It failed with `stop`'s argument parsing taken out, and with the held output printed whole when the report was one line.

**v4.6.7**

Added:
- **A project left down says so: `aruntime/projects/<name>/down`.** `stop` writes it, and so does `project:clone` — with or without `--no-start` a clone ends with nothing running. `start` and `rebuild` remove it. Nothing recorded that answer before, and the boot script an extension installs with `service:install` brought every project up after a reboot: on a server holding a stopped template and its clones, a reboot started the template and every clone that was never meant to run. It is a different file from `stopped`, which takes a project out of the shared proxy; a project stopped with `stop` keeps its route, as before. A marker that cannot be written is a warning, not a failure of the command. `TestDownMarkerIsWrittenAndCleared` fails when `MarkDown` writes nothing and when `ClearDown` removes another file; `TestProjectLifecycle` (end to end) checks the marker after `stop` and its absence after `start`, and fails with the call in `stop` taken out.

**v4.6.6**

Fixed:
- **`logger.Fatalln` runs the hooks `logger.OnFatal` registered, as `logger.Fatal` does.** A command that undoes its half-made work through such a hook — `project:clone`, and an import in an extension — left that work behind whenever a helper it called ended with `Fatalln`. The shared proxy render does, on a domain two projects claim: an import that made a project carrying another project's domain kept the project's registry entry and its data after the render ended the process. `TestEveryFatalRunsTheHooks` runs the test binary again to end through each of the two and fails for `Fatalln` without the change.

**v4.6.5**

Added:
- **An extension can add a line to the Tools block of `madock status`, in the text and in `--json`.** The block knew cron and the debugger. An extension runs queue workers under supervisord, and after a server reboot on 2026-12-01 supervisord stayed down while `madock status` said nothing; only `supervisor:status` showed it. A line printed by a hook after status would have broken `--json`, which must stay one document, so `statustools.Register` takes a tool with a key, a label and a check of the project, and status asks it with its own: `<key>_enabled` and `<key>_running` in `tools` of `--json`, and "<Label> is running" or "<Label> is enabled but not running" (a warning) in the text, nothing when the configuration does not enable it. Without a registered tool the output is byte for byte what it was. `TestAnEnabledToolThatIsNotRunningIsAWarning` fails when that line is dropped, `TestARegisteredToolIsInTheJSON` when the fields are left out of `--json`, `TestWithoutToolsTheJSONIsUnchanged` when the output changes for nobody.

**v4.6.4**

Fixed:
- **`project:remove` takes the images an earlier build left untagged.** Changing `db/version` builds the db image again under the same tag, and the old one stays as `<none>:<none>` on Docker's classic overlay2 image store. `compose down --rmi all` removes only the images the compose file names, and the sweep by the project's compose label behind it asked `docker images`, which leaves untagged images out unless given `-a` (Docker 29.8.2). So the database image of every earlier version outlived the project, and `project:orphans`, which does ask with `-a`, then listed it as a project with no entry. Reported on 4.6.3 after PostgreSQL 17 → 19. The sweep now lists with `docker image ls -a`; `project:clone`'s undo of a clone that failed half way uses the same sweep. Measured on a Mac with OrbStack (Docker 29.8.2, overlay2): PostgreSQL 17, `db/version` 19, `start`, `project:remove` — 4.6.3 left the PostgreSQL 17 image, this build left nothing. An image store with the containerd snapshotter deletes the old image when its tag moves, so nothing is left there either way. `TestProjectRemoveTakesTheImagesAnEarlierBuildLeftUntagged` (end to end) checks it where the store keeps such images, and skips where it does not, which includes this suite's own VM.

**v4.6.3**

Fixed:
- **The shared proxy and a project's nginx reload the configuration madock has just written, not an older view of it.** On a Mac running OrbStack 2.2.5, a bind-mounted file rewritten in place on the host was measured on 2026-11-29 to stay behind inside the container: the content arrived within a second or two and the size up to a second later, and after the file had sat unchanged for some minutes the container kept the old size for 40 s, for 52 s, and once for more than two and a half minutes, through a `touch` and through a smaller rewrite. nginx reads its configuration up to the size it is told, so a reload in that state failed with "unexpected end of file" or loaded a file cut short, and a project just added by `project:clone` got no route. `:delegated`, no flag and `:ro` behaved the same. The mounts are unchanged. Before the proxy reloads, and before a project's nginx reloads or one of its services restarts because its mounted files changed, madock compares the size and the SHA-256 of each generated file inside the container with the host's, in one `docker exec`; only a file that differs is written from inside the container, through its own mount (`sh -c 'cat > path'`), and compared again. A file that still differs after that stops the reload or the restart with the file named, and the old configuration keeps serving. A file mounted read-only cannot be written from inside: it is waited for up to 10 s and then named. A container without `sh`, `stat` or `sha256sum` is not compared, as before. On Linux the two always agree and nothing is written. Each write from inside is recorded in `debug.log` as `written into the container from inside`, one line with no stack trace and nothing on the screen; `logger.Note` writes such lines. Not yet seen against a container caught in the stuck state: one could not be produced on demand afterwards. `TestSyncWritesAFileWhoseContentIsNewButSizeIsOld` fails when only the content is compared, `TestSyncFailsWhenTheWriteFromInsideDoesNotTake` when the check after the write is skipped, `TestSyncWaitsForAReadOnlyFileAndNeverWritesIt` and `TestSyncNamesAReadOnlyFileThatNeverCatchesUp` when a read-only file is written, `TestSyncLeavesAContainerItCannotCompareAlone` when that case is passed over in silence, `TestGeneratedFileMountsListsOnlyWhatMakeConfWrote` when a mounted directory is not expanded into its files, `TestNoteWritesOneLineWithoutAStack` when a note carries the stack.

Added:
- **`project:orphans` lists `projects/<name>/` directories that have no registry entry.** The entry is that directory's `config.xml`; `project:remove` ends with `RemoveAll` on the directory, and a file it cannot delete keeps the directory after `config.xml` is gone. Nothing named it after that. A directory without `config.xml` whose name the registry does not hold is now listed as kind `directory`, with its path; `bin`, `docker` and `assets`, which `projects/` holds beside the projects, are not. Listed only: `--remove` still takes docker volumes, networks and images and nothing else, and the text says so when a directory is listed. `docker.RegisterOrphanSource` lets an extension add what it keeps outside docker (zfs datasets, for example). A source that cannot answer is named under `unknown` in `--json` (always a list) and as an error line in the text, with a non-zero exit, never as "nothing left"; `orphans` is `[]` rather than `null` when empty. `TestAProjectDirectoryWithNoRegistryEntryIsListed` fails without the `config.xml` check and without the registry check, `TestAFailingSourceIsUnknownNotNothing` when a failing source is dropped.

**v4.6.1**

Upgrading:
- **PHP is installed from packages.sury.org instead of `ppa:ondrej/php`.** The PPA is frozen: on 2026-11-20 its Label became "PPA for PHP (deprecated)", and its page says it no longer receives updates and that the Ubuntu packages are published at packages.sury.org/php. Measured on 2026-11-24 from both indexes: sury has PHP 5.6 through 8.6 for Ubuntu 22.04 and 24.04, amd64 and arm64, with builds newer than the PPA's, so no version is lost. Both php images (with and without Xdebug) now install `debsuryorg-archive-keyring.deb` and add `https://packages.sury.org/php/ <codename> main` signed by its keyring; `curl` and `ca-certificates` from `php/packages/default` do it, and `software-properties-common` is no longer used, though it stays in the list. The first layer of the image changed, so the next `rebuild` of every PHP project builds its php image from the start. Ubuntu 20.04 has PHP in neither place — sury answers 404 for focal and the PPA's focal index lists no PHP package — so a project with `os/version` 20.04 could not build its php image without the cache before this change and cannot after it; moving it to 22.04 is the way out. Measured on a new custom PHP project built from nothing: on 8.5 `php -v` gives 8.5.13 with the same modules as before, on 8.6 it gives 8.6.0 with `imagick`, `redis` and `ssh2`, which the PPA did not have for 8.6 on 2026-11-23. The golden fixtures carry the new lines.

Fixed:
- **An image that embeds Node gets the Node `nodejs/version` asks for, or its build fails.** A project with `nodejs/embedded/enabled` and Node 22 had Node 12.22.9 in its php container, and `rebuild` did not change it. NodeSource's setup script exits 0 when it fails — each step is `if ! cmd; then handle_error "$?"`, and after the `!` `$?` is 0 — so `apt-get install nodejs` took Ubuntu 22.04's own Node 12, `npm` came from apt beside it, the build stayed green, and the cached layer was reused by every rebuild after. What failed inside the script, measured on 2026-11-24: its plain `apt update` refused the ondrej/php PPA, whose Label changed to "PPA for PHP (deprecated)" after the cached layers fetched their index (`E: Repository ... changed its 'Label' value`, then `Error: Failed to run 'apt update' (Exit Code: 0)`). The snippet now refreshes the index with `--allow-releaseinfo-change` before the script runs, fails the build when the script left no NodeSource key behind, and fails it when `node -v` is not the major asked for, saying which one it got. Measured on a reference project's clone: with the two checks alone the build stopped at the script's error line; with the refresh added it built and `node -v` gave v22.23.5. The `RUN` line changed, so the next `rebuild` reinstalls Node without `--no-cache`. Applies to every image that embeds Node: PHP's, Python's, Go's, Ruby's. The golden fixtures carry the new line.

**v4.6.0**

Upgrading:
- **PHP's `sendmail_path` is the last step of the php image, so projects that differ only in where mail goes share every layer but that one.** The line used to be written in the middle of the image (the `ini` snippet), which made it the first difference between projects built from one template: a muted clone sends to its own envelope address, so it rebuilt the 14 layers after it — 6-12 s and about 2 GiB at peak per copy, measured on 2026-11-20 — and no two clones shared them. It is now at the end of the `footer` snippet, after the entrypoint script; only `ENTRYPOINT` and `CMD` follow, and they make no layer. Shopware's entrypoint and opencode's sshd still come after the footer, so those images rebuild one or two more layers. The value is msmtp with `php/sendmail/host`, `port` and `from`, or `/usr/sbin/sendmail -t -i` (PHP's own default, spelled out) with `php/sendmail/enabled` false. `php/sendmail/host` must be a host name, `port` a number from 1 to 65535 and `from` a plain address: the three are pasted into a `RUN` line and become a command PHP runs through `/bin/sh` on every `mail()`, so anything else is refused before the image is written, with the key named; the build also fails if the line did not land in both php.ini files. 4.5.68 (tagged, never released) kept the value in the container's environment instead (`sendmail_path = "${MADOCK_SENDMAIL_PATH}"`): php-fpm and `docker exec` saw it, but cron starts its jobs with an environment of its own, so every `mail()` from cron — Magento's queued mail among them — returned false. Measured before it reached any machine; this version takes the variable out of the compose file again. Takes effect on the project's `rebuild`. A project's own `.madock/docker/php/Dockerfile` that includes the `footer` snippet gets the line; one that does not keeps PHP's default. The golden fixtures carry it; `TestTheMailSettingsChangeOnlyTheLastLayerOfThePhpImage` fails when a layer follows the line, when the Dockerfiles differ anywhere else, or when the compose file carries a sendmail value; `TestSendmailRefusesWhatIsNotAHostAPortOrAnAddress` fails with the host check reduced to "not empty", `TestMutedCloneSendmailPathIsTheMutedOne` with the value computed before the muted-clone rule. The e2e `TestTheMailSettingsChangeOnlyTheLastLayerAndReachCron` checks that two projects with different mail share all layers but the last, that the CLI and php-fpm each read their own project's value, that a `mail()` arrives in the proxy's mailpit from `docker exec` and from a cron job, and that a new sender after `rebuild` changes the last layer alone.
- **The shared proxy no longer names its nginx version.** nginx defaults to `server_tokens on`, so every response and error page from the proxy said `Server: nginx/1.30.7` — on a live machine that is what a scan for one vulnerable release looks for. The proxy's `http` block now sets `server_tokens off`; responses say `Server: nginx`. Projects' own nginx sit behind the proxy, and `proxy_pass` does not pass their `Server` header on, so the one line covers every site. Takes effect on `madock proxy:rebuild`. Each project's nginx image gets the same line in `/etc/nginx/conf.d/00-server-tokens.conf`: the proxy drops their `Server` header, but the body of nginx's own error page passes through and carried the version too; that takes effect on the project's `rebuild`. There is no setting to turn it back on. The golden proxy and project fixtures carry the lines and fail without them.
- **nginx 1.30.7, for the shared proxy and for each project's nginx.** Both ran 1.28, and five nginx CVEs disclosed on 2026-11-18 are fixed only in 1.30.7 / 1.31.9: CVE-2026-123007 (HTTP/2 flow control, memory corruption reaching code execution as the worker), CVE-2026-123633 (HTTP/2 use-after-free), CVE-2026-121810 (HTTP/3 use-after-free), CVE-2026-123634 (resolver use-after-free; needs `proxy_pass` with a variable, `resolver` and `mirror` — the proxy has the first two, not `mirror`) and CVE-2026-113425 (mail). The proxy serves 443 with `http2 on`, so the first two were reachable from the internet. `proxy/nginx/version` and `nginx/version` now default to `1.30.7`, pinned to the patch so a machine cannot keep an older 1.30.x it pulled first. The proxy is rebuilt by `madock proxy:rebuild` (or any `rebuild`), a project's nginx by that project's `rebuild`; a version set in an installation's or project's `config.xml` still wins and has to be moved by hand.
- **`rebuild` builds the images before it takes the containers down.** It used to stop the project and only then build, inside `up --build`, so the project was down for the whole build: on 2026-11-17 a live Laravel project did not answer for about eleven minutes while its php image was rebuilt from a slow package mirror. The images are now built with `docker compose build` while the old containers still run, and `up --build` afterwards finds every layer built; the outage is the recreate. A build that fails now stops nothing, says `Build failed, nothing was stopped`, and exits 1 — before, the project was already down when the build failed. `--no-cache` builds without the cache at the same point, as it did. `rebuild --changed` and `setup` go through the same step. `TestWithoutNoCacheTheImagesAreStillBuiltFirst` fails with the build taken out of the preparation, `TestBuildImagesIsTheBuildUpWouldRun` with `--pull` added; the e2e `TestAFailedBuildLeavesTheProjectRunning` breaks the build through `.madock/docker/Dockerfile` and fails on the old order, where the app container is gone after the rebuild.
- **A php-fpm reload lets running requests finish.** The php image left `process_control_timeout` at php-fpm's default of 0, so on a reload (USR2) every request in progress was ended at once and its client got a 502. That reload is what is sent after a deploy on a server, in place of a container restart that refused every request for up to 16 seconds on a live Laravel project on 2026-11-17. The image now sets `process_control_timeout = 10s`: a request running when the reload starts gets up to ten seconds to finish on the old worker. Both php Dockerfiles carry it, with and without Xdebug; it takes effect on `rebuild`. The golden fixtures carry the line.
- **Grafana's plugins are installed into its image when it is built, not fetched from grafana.com on every start.** `GF_INSTALL_PLUGINS` made each start download `grafana-clock-panel` and, with redis, `redis-datasource`. A start with grafana.com slow or unreachable came up without the Redis datasource ("plugin not registered") or exited ("failed to download plugin archive ... i/o timeout"): three of four full end-to-end runs on 2026-11-09/10 failed that way, while the same test alone passed every time. Grafana is now built from `ctx/grafana.Dockerfile`, which installs `grafana/plugins` (and `grafana/redis_plugins` where redis runs) into `/usr/share/grafana/madock-plugins` and points `GF_PATHS_PLUGINS` there; the layer is cached, and a start needs no network. The first `rebuild` of a project with Grafana builds the image once and needs grafana.com then. Plugins installed by hand into the `grafanadata` volume are no longer loaded: add them to `grafana/plugins`. `TestGrafanaPluginsAreBuiltIntoTheImage` fails with the Dockerfile not rendered and with the redis plugin installed where redis does not run; `TestGrafanaPluginsCarryVersions` now reads the Dockerfile.
- **A changed Grafana datasource reaches Grafana again: the provisioned datasources no longer say `version: 1`.** Grafana keeps a version of its own, and once it had written a datasource twice it held 2 and took nothing more from a file saying 1. Measured in the VM: a Redis password set after that left the datasource without secure fields, every query answered `NOAUTH Authentication required`, and a restart changed nothing; with the lines removed the same container took the password at once. It surfaced with the plugins built in — the first start no longer comes up without the plugin, so the datasource is written one time more — and could happen on any project whose Grafana had started twice. `TestGrafanaDatasourcesCarryNoVersion` fails with the line put back.
- **A scope counts as a name too: `setup`, `project:clone` and `scope:add` refuse a Compose name another project already runs under in one of its scopes.** A project runs as `<name>-<scope>` in each scope other than default, so `shop` with a scope `staging` holds `madock_shop-staging`. On a VM with 4.5.57 a project called `shop-staging` was set up and started over the containers and database volume of `shop` in staging. Now its setup is refused with `shop in scope staging` named, `scope:add QA` in `blog` beside a project `blog-qa` is refused and exits 1, and a clone is refused when one of the scopes it inherits would collide. Scopes are read from each project's registry config; a config that does not parse gives no scopes and does not stop the check. `TestAScopeHoldsItsComposeNameToo` fails with scopes left out of the comparison, `TestScopesInSkipsDefault` with default counted as a scope; the e2e `TestAScopeAndAProjectComposeWouldShareAreRefused` fails on 4.5.57 at the setup of `e2escope-staging`, and with only the `scope:add` check taken out at `scope:add QA`. For an extension that removes everything a project runs under, `configs.ComposeNamesTakenAmong` names another project sharing any of its Compose names, its scopes' included, and `configs.RegisteredScopes` lists a project's scopes; `TestComposeNamesTakenAmongCoversBothSidesScopes` fails with the project's own scopes skipped.
- **`setup` and `project:clone` refuse a name Docker Compose would run as an existing project's, and `setup` refused for its directory name exits 1.** Compose lower-cases a project name and drops every character outside a-z, 0-9, `_` and `-`, so `ShopU` and `shopu`, or `Shop:V2` and `shopv2`, are one Compose project. madock took both, and the second one's `start` recreated the first one's containers on the first one's database volume, while the first one's `status` still said running. The second is now refused with the first one named. Projects already set up that way are not touched; one of the pair has to be renamed by hand. The refusal for a period or space in the directory name used to exit 0, so a script took it for a setup made.

- **A container can no longer write the `.madock` control files the host reads.** A project's `src` is a symlink to the project root, so every service that mounts the code at `/var/www/html` — `php`, `nginx`, the workers and the language runtimes — mounts `.madock` with it. A process in one of those containers could write `.madock/docker/docker-compose.<os>.yml`, and the host's next `start` or `rebuild` read it and launched whatever it named: a container-to-host escalation on a binary that runs on servers. Each of those services now mounts `.madock` read-only over the code — the code stays writable, the control plane does not. The snapshot helper is left writable on purpose: it runs no project code, and `snapshot:restore` untars `.madock` back through it. The ownership-reclaim chown (`start --with-chown` and the platform's own) now steps around the read-only `.madock` instead of stopping on it. `TestEverySrcMountMasksMadock` fails if a service mounts the code without the read-only `.madock`; `TestStartWithChownTakesOwnershipBack` covers the chown.
- **A service still restarting counts as dead.** With `restart_policy=unless-stopped`, which an extension's `health:enable` sets, a service that keeps dying is `restarting` and never `exited`: `start` exited 0 and said "Containers started" over an nginx in `Restarting (1)`, with the page answering 502, and `status` listed neither that nginx nor a problem. `start` and `rebuild` now give a restarting service up to 30 s and exit 1 if it has not come up, and `status` lists it. Only a project with a service restarting waits; `restart_policy=no`, the default, never does. A service that needs longer than that to come up is reported as failed. A process that lives for some seconds between deaths is `running` in nearly every sample and is still not caught. `TestARestartingServiceIsSeenAndARecoveringOneIsNot` fails with restarting counted as alive, and with the wait taken out
- **`start` and `rebuild` exit 1 when a service is seen dead or the shared proxy is down, and an unknown command exits 1 with its message on stderr.** All three used to exit 0. They finish first, after-hooks included, and a caller in the same process goes on; only the exit status changes. A script that ran `madock start` and went on regardless now stops there. A service that ended by itself with status 0, a one-shot in an override, is still only reported. `rebuild --changed` does not look when it applies one service's change; when it hands over to the full rebuild it does, and exits 1 the same way. A deployer built on madock reads that status: a dead service now stops a deploy before `dep deploy`, on purpose, since a deploy onto a stack known to be incomplete is worse, and the rebuild after a deploy does not record the hash of the change. `snapshot:restore` runs the rebuild in its own process, so with a dead service it prints success, `--json` included, and exits 1: the restore has happened, and a script that repeats it on that status restores twice.
- **A reload nginx refuses makes `start` and `rebuild` exit 1, `rebuild --changed` on its narrow path too.** Through a deployer built on madock that can stop a deploy over a proxy configuration the release did not touch, since `proxy.conf` holds every project's hosts. `madock proxy:reload` says it was refused.
- **`db:import` without a terminal stops where it used to answer a prompt by itself.** A dump with a duplicate row exits 1 instead of being retried with errors skipped; `--force` asks for that. A GTID conflict exits 1 instead of running `RESET MASTER`; `--strip-gtid` or `--reset-gtid` says which. No file named exits 1 instead of importing the first dump found. A script that relied on any of these now names it.
- **A project with `ports/publish false` takes the new proxy block at its next `start`, and the proxy takes `tcp_tw_reuse` when it is next created: `madock proxy:rebuild`.** Until the first, that project keeps the behaviour of the fix below. A project with its own copy of `default-proxy.conf` keeps its `upstream` block and has to change it. No other project is touched
- **`search/engine` is gone from the defaults, and `config:set search/engine` is refused.** madock stopped reading it on 2026-03-20 — the engine is whichever of `search/opensearch/enabled` and `search/elasticsearch/enabled` is true — and it came back as a default of `elasticsearch` when the two default files were made one, so `config:list` reported elasticsearch on projects running OpenSearch. A project whose `.madock/config.xml` still sets it is warned on `start`: committed there it looks like the project's choice of engine and chooses nothing. The machine's copies left by older setups are inert and stay. `TestARetiredKeyIsNotADefault` and `TestRetiredInNamesSearchEngineInEveryScope` fail with the default put back or the scope ignored
- **`config:unset --global` also removes the value from `projects/config.xml`**, the file `config:set --global` writes. Before, a value set that way could not be taken out with the command. Without `--global` the shared file is still left alone, and the command says where the value is
- **A group that a removal empties is removed from the file with its last child.** `config:unset` of every key under `varnish/` used to leave `<varnish></varnish>` in `config.xml`; it is gone now, along with any other group emptied the same way
- **`redis/auth/*`, `valkey/auth/*`, `search/elasticsearch/auth/*` and `search/opensearch/auth/*` are gone from the defaults.** They came in 3.3.0 and no template ever read them: a password set there was stored, encrypted by an extension, and never applied, so the service ran without one. Service passwords are not part of madock; an extension that adds them declares these keys itself. In madock `config:set` on one of them now says the option does not exist, where it used to accept a value that did nothing. A project file that still holds them is read as before and the values stay where they are, unused as they always were. No rendered file changes: the golden files of every platform are byte-for-byte the same. `grafana/auth/*` and the RabbitMQ credentials stay; both are applied.

Added:
- **PHP 8.6: `setup` offers it, its image builds, and Xdebug works on it.** The menu listed 8.5 as the newest. On 2026-11-23, four days after 8.6.0, the ondrej PPA had `php8.6` for jammy (8.6.0-2) but not `php8.6-imagick`, `-redis` or `-ssh2`, and the php image installs its extensions in one `apt-get install`, which fails outright on a name it does not know. From 8.6 on, each extension is looked up in the index first: what it has is installed in one go, what it lacks is named in the build output (`madock: php8.6-imagick is not available in this index`) and left out, and a later `rebuild` takes it once the PPA has it. Xdebug for 8.6 is 3.6.0alpha1, the first release that builds against it, and it comes from xdebug.org: PECL's newest is 3.5.3, and asked for 3.6.0alpha1 pecl fetched 3.5.3 instead, whose configure says `Need a PHP version >= 8.0.0 and < 8.6.0`. 8.5 and older keep both lines as they were, byte for byte, so no existing image rebuilds: every golden file but the new one is unchanged. Measured on a custom PHP project with this build: `php -v` gives PHP 8.6.0, then `with Xdebug v3.6.0alpha1` after `debug:enable`; `imagick`, `redis` and `ssh2` are absent and `apt-get install -s` in the container answers `Unable to locate package`. A project moved to 8.6 with `config:set php/version` keeps its `php/xdebug/version`, which has to be set to 3.6.0alpha1 by hand before `debug:enable`. The golden case `custom-php86` fails with either threshold moved to 8.7, `TestXdebugForPhp86` with 8.6 given 3.5.0.
- **`MADOCK_BUILD_CACHE=gha` puts a shared BuildKit cache on every image build of a generated compose file**, for CI. Each `build:` block gets `cache_from`/`cache_to` on GitHub's cache, scoped by its Dockerfile's content, so the same image built by another test or another runner is taken from the cache. It needs a `docker-container` buildx builder (`BUILDX_BUILDER`) and GitHub's runtime token. Unset, which is everywhere but CI, the compose file is not touched. Measured before: a CI shard's first setup built every layer from nothing — 113 s for `language=none`, 276 s for php against 11–14 s with a warm cache, about 39 of the 95 minutes of tests in a run. `TestScopeFollowsTheContent` fails with the content left out of the scope, `TestApplyIsIdempotent` with a second pass allowed to add a second cache.
- **`install.RegisterSearchInstallArgs` lets an extension add arguments to Magento's `setup:install` for the search engine.** The install is one shell line in the php container, so the login of a search engine that asks for one (`--opensearch-username`, `--elasticsearch-password` and the rest, which `setup:install` accepts) cannot be added after it. A provider learns the flag family the line uses and the service behind it — Magento before 2.4.6 reaches OpenSearch through the elasticsearch flags — and every argument it returns is shell-quoted. With nothing registered, which is madock on its own, the install line is the one run before, character for character: `TestMagentoInstallLineIsUnchangedWithoutAProvider` compares it with the old line written out for OpenSearch on 2.4.8 and 2.4.5, Elasticsearch, and no engine, and fails with a single stray space. `TestSearchInstallArgsFollowTheEngineFlagsQuoted` runs the line through bash and fails with the quoting dropped or the flag family of the 2.4.5 branch swapped. The line is now built by `magentoInstallCommand`, the way the Shopware one already was.
- **`install.RegisterRedisURLRewriter` lets an extension change the Redis address `install` writes into a platform's `.env`.** Medusa, Saleor and Spree get `REDIS_URL` (Saleor also `CACHE_URL` and `CELERY_BROKER_URL`) from `install`, written in the same shell chain that installs and migrates the platform, so no hook after `install` could reach them in time. With nothing registered, which is madock on its own, every address is the one written before, character for character. An extension can register a rewriter to put a Redis password in. `TestRedisURLIsUnchangedWithoutARewriter` fails with the address changed, `TestRegisteredRewritersShapeTheAddressInOrder` with a rewriter's result dropped, and `TestInstallSpellsOutNoRedisAddress` with an address written out in `install.go` again.
- **`redis/maxmemory` and `redis/maxmemory_policy` cap the redis service's memory and choose what it evicts.** Neither could be set before: the redis image ran its own command, and the compose service had none. Both are empty by default, and while they are, the service has no `command:` and runs exactly as before — the golden files of every platform with redis are unchanged. When one is set, the service runs `redis-server` with `--maxmemory` and/or `--maxmemory-policy`. Values are checked before they reach the compose file. A size must be a whole number with an optional b, k, kb, m, mb, g or gb; a policy must be one of the eight redis knows. Anything else, including a quote or a newline that would break the YAML, stops the render with the setting named, instead of producing a container that exits at start with "Bad directive". The golden case `magento2-redis-maxmemory` shows the rendered service. The platform golden files fail if the command is written when nothing is set, and `TestRedisSettingsAreCheckedBeforeTheyReachCompose` fails with the check taken out.
- **`status --all` lists stopped services too, with how they ended, and the proxy's.** Plain `status` lists a stopped service only when it is a worker, so once `start` had named a dead one, nothing in madock named it again. `--json` carries the same. `docs/json_output.md` recommended a `jq` check over plain `status`, which a dead database passes; it now uses `--all`. `TestStartExitStatusFollowsWhatItReports` fails with the flag ignored
- **`db:import --strip-gtid` imports without the dump's GTID statements, with no prompt.** The prompt's second option had no flag, and it is the one that works on a default project, where binary logging is off and `--reset-gtid` cannot.
- **`nginx/upstream/service` names the service the front door proxies to.** Empty, which is the default, is `main_service`, so every project renders the same proxy it did. A project of language golang that serves its API from another container sets it there; `proxy_pass` in `docker/snippets/nginx/proxy.conf` takes it for both locations. The name is not checked against the stack; an unknown one answers 502 to every request, with "could not be resolved" in `madock logs nginx`. `custom-golang` and `custom-golang-upstream` in the golden files show the two renders
- **`nginx/upstream/port` is the port of that service.** Empty is `main_service_port`, as before. `custom-golang-upstream-port` in the golden files shows an upstream on another port
- **`nodejs/embedded/browser_libs` installs a headless browser's libraries in an application container of any language.** The snippet is in every image that embeds Node, and it read `php/browser_libs`, so a Go project with PHP disabled had to set a PHP key. `php/browser_libs` is still read, so a project that sets it changes nothing. `TestEmbeddedNodeBrowserLibs` fails with either key taken out of the snippet
- **`project:orphans --remove <name>` removes what is left of one forgotten project: its volumes, networks and images.** Before, the list ended with `docker volume rm` advice, and on a server, where the project's directory is gone and `project:remove` has no entry to work from, removing by hand was the only way. One name per call, written as the list prints it. Without `--force` it only lists what would go. It needs `allow_destructive_commands`, like `project:remove`, and checks that before anything is read. It refuses a name a registered project runs under in any scope (also a `<name>-<anything>` of a project whose registry config cannot be read), a name any container still carries, running or stopped, and a docker that cannot be asked. What it removes is chosen by the same rule the list uses, so a registered name yields nothing even if a refusal were taken out. What docker refuses, such as an image another one is built on, is reported and not forced, with exit 1. `TestOrphanRemovalRefusesARegisteredProject`, `…RegisteredProjectsScope`, `…AScopeOfAnUnreadableProject`, `…WhileAContainerCarriesTheLabel`, `…WhenDockerCannotBeAsked`, `…ANameNotAsPrinted` and `TestOrphanRemovalPlanTakesOneProjectOnly` each fail with their check taken out. The e2e `TestOrphansRemoveTakesOnlyAForgottenProject` is in the smoke set.

Fixed:
- **`project:orphans` listed the live resources of a project's scopes as orphans.** A project runs as `<name>-<scope>` in every scope but default, and the list compared labels only with registered names, so the database of `shop` in scope `staging` showed up as orphan project `shop-staging`, with `docker volume rm` suggested. Scopes from the registry config now count as known. A config that does not parse gives no scopes, and that case got the same wrong answer, so for such a project every `madock_<name>-<anything>` counts as its own; the nearest registered name decides, so `shop-x` still judges `madock_shop-x-gone` by its own scopes. `TestOrphansOfKnowsAProjectInItsScopes` and `TestOrphansOfKnowsAProjectWhoseScopesCannotBeRead` fail with either taken out.
- **Every lookup of a project's containers, volumes and label goes by the name Compose gives it.** madock looked them up by its own spelling of the name, only lower-cased or not even that, while Compose runs `ShopU` as `madock_shopu` and `shop+1` as `madock_shop1`. On a VM, with the compose file gone, `project:remove` of `ShopU` asked for the label `madock_ShopU`, found nothing, and reported success with three containers and the database volume still there. `project:orphans` listed the live volume, network and images of `ShopU` as an orphan project `shopu` and suggested `docker volume rm` for its database. A project with a `+` or `:` in its name got container names with the character kept, which name no container. `configs.ComposeKey` and `configs.NormalizeComposeName` hold Compose's rule, measured with `docker compose config` on Compose v5.7.0; `docker.ComposeProjectName`, `docker.GetContainerName`, the proxy's own copy of it, the persist-carry volume, `project:orphans` and `system:df` use it. `TestComposeKeyIsComposesOwnRule`, `TestDockerNamesFollowCompose`, `TestOrphansOfKnowsAProjectByComposesName`, `TestProjectOfMatchesAProjectByComposesName` and `TestTheProxyNamesTheContainerComposeCreates` each fail with their place put back. The e2e `TestRemovalWithoutTheComposeFileFindsAMixedCaseProject` fails on 4.5.56 with the containers and volume left; `TestAProjectComposeWouldShareIsRefused` fails on 4.5.56 at the second setup, and with only the clone check taken out at the clone, which then made a clone inside the source's Compose project; `TestSetupRefusesAPeriodWithStatusOne` fails on 4.5.56 with exit 0.
- **`stop` of the last running project with a broken config exited 1 after stopping it.** With no project left running, `stop` also takes down the shared proxy, through `proxy.Execute`. That function reads the project's config to see whether it uses the proxy, and on an unreadable file it ended the process after the containers were already down. A stop with a neighbour still running never reaches that step, so the e2e below passed in 4.5.52 with the neighbour up. With no project running, the shared proxy serves nobody, so it is now stopped without reading the config. The e2e `TestABrokenOwnConfigDoesNotBlockItsNeighbours` now stops the broken project last: on 4.5.52 it fails there, here it passes.
- **A broken `.madock/config.xml` of one project still stopped its neighbours, and an empty `<config/>` crashed them.** The resilience added in 4.5.49 covered only the installation's runtime copy of a project's config. The check in front of every read, `ProjectConfigParses`, looked for the project's source directory under an unscoped `path`, while the runtime file only ever holds `scopes/<scope>/path`. So it never reached the project's own file — the one a person edits — and a broken one still made the start and `project:clone` of every other project exit 1, and the project's own `stop` exit 1 with its containers up. The check now finds its files through the same functions the read does: the scope `default` with the active scope over it, and the current directory for the current project. It cannot find them differently again. Separately, an empty root — `<config/>`, `<config></config>`, whitespace between the tags — came back from the XML decoder as a string, and both parsers asserted it a map. That was a panic no skip could catch. An empty root now reads as a config that sets nothing; text directly under the root is an error that names the file. Every parse error now names its file. `TestTheCheckFailsExactlyWhenTheReadWould` reads each case for real in a child process and requires the check to fail exactly when the read does: 8 cases. With the old lookup put back, 4 of them fail; with the unchecked assertion put back, the empty-root case panics. The e2e `TestABrokenOwnConfigDoesNotBlockItsNeighbours` breaks a project's own file and empties another's, then requires a neighbour's start and clone and both projects' stop to go through. On 4.5.51 it fails at the neighbour's start; here it passes.
- **`start` and `rebuild` exited 0 over a service crash-looping under a restart policy.** The check looked at the state `compose ps` gives, and that state cannot see the commonest loop: docker brings a dead container back after 100 ms, doubling the pause each time, so a service that dies within a second of starting — an nginx that rejects a vhost, under `restart_policy=unless-stopped` — is `running` in nearly every sample for its first seconds. Measured on a 2-CPU VM, nine stop/start pairs each, with such an nginx: living 0.7 s before it failed, 4.5.49 exited 0 in 8 of 9; failing at once, in 1 of 9. 4.5.50 took a second sample a second later and was no better, 8 of 9 — its entry here claimed the common case was caught, and it was not. A service now counts as restarting when its state says so or when docker's `RestartCount` grew since the previous sample, read with `docker inspect`, and as calm only after two samples in a row with neither; one still not calm when the 30 s run out is reported as restarting whatever its last sample said. Same VM, same pairs: exit 1 in 9 of 9 for both nginx cases, and a healthy service under the same policy exit 0 in 9 of 9. The extra sample every start takes to see whether a count moves cost a median 1.1 s on that VM (0.4 to 1.5 s). When `docker inspect` does not answer, the decision falls back to state alone. A process that lives longer than a sample between deaths can still pass. `TestALoopSeenRunningInEverySampleIsCaught` fails with the count ignored and with the final marking taken out; `TestALoopThatStopsRestartingIsUp` and `TestUnreadableCountsFallBackToState` cover the other two sides.
- **One project's unparsable `.madock/config.xml` no longer stops every other project.** The shared `proxy.conf` holds every project's routing, so it is rebuilt on each `start`/`clone` from every project's config — and `GetProjectConfig` calls `logger.Fatalln` on a file it cannot parse. A single broken config therefore aborted the start, clone or stop of unrelated projects, and on a live machine broke `nginx -t` of the shared proxy so every project lost routing. The builder now skips a project whose config does not parse and names it, and builds the rest; `ParseXmlFileSafe`/`ProjectConfigParses` are the non-fatal path. `TestABrokenProjectConfigDoesNotBlockItsNeighbours` fails if the neighbour's start or the broken project's stop fails; `TestParseXmlFileSafeReturnsErrorInsteadOfExiting` covers the parse.
- **A host name that nginx cannot parse is dropped before it reaches `proxy.conf`.** `GetHosts` passed a project's `nginx/hosts/<k>/name` into `server_name` raw, so a value with a space, a `;` or a newline produced a configuration the shared proxy refused — the same lost routing, from the other direction. `IsValidHostName` now filters them and the dropped host is named. `TestGetHostsDropsAHostThatWouldBreakTheProxy` and `TestIsValidHostName` fail with the check removed.
- **`madock stop` stops a project whose config.xml is broken.** It read the full project config for the platform name before any docker call and exited 1 on a parse error, leaving the containers up — exactly when a broken config is the reason to stop. Stopping needs no config (every handler's `stop` is the same `docker compose stop`), so an unreadable config now falls back to the default handler and says so. Covered by `TestABrokenProjectConfigDoesNotBlockItsNeighbours`.
- **A failure a script could not see.** `start` and `rebuild` named a dead service and exited 0, and so did a command madock does not have, its message on stdout. Whoever drives madock over SSH learned of a dead database from a health check minutes later, and of a typo not at all. `restart` follows `start`.
- **`project:list` called a stopped project running when a similarly named one was up.** It looked for `<name>-` anywhere in the output of `docker ps`, so `shop` was running while only `shop-2` was, or `myshop`, and `project:list --running` listed it. `stop`, `prune` and `rebuild` asked the same question to decide about the shared proxy. It reads which project's compose file each container came from now.
- **Projects started at once lost each other's routing.** `proxy.conf` holds every project's hosts and each `start` writes it whole from what it read, with nothing between two madock processes, so the last writer took the other's host out. Measured with four `project:clone` + `start` at once on a 2 CPU VM: a clone's host was missing in 4 rounds of 12, until the next start of anything, and its visitors got no answer from it. One writer at a time now, by a file lock the kernel drops if madock dies, and a process that has to wait says so. On Windows there is no lock. A clone could also end in `remove .../conf-cache: no such file or directory` when another had just removed that marker.
- **`proxy:reload` said the proxy was not running when nginx had refused the configuration.** `nginx -s reload` fails on a configuration it cannot parse, and the message was written for the other failure. It now says which. `start` and `rebuild` dropped the same failure without a word; they now say it and exit 1. `proxy:start` no longer sends a running proxy that refused its configuration to `proxy:rebuild`, which would take it down with nothing to bring it back.
- **`db:import` over SSH lost rows and said it had not.** A selector with no terminal answers its first option, so a dump with a duplicate row was imported again with `mysql -f`: every failing statement skipped, "Database import completed successfully", exit 0. Measured on a table with a primary key: of three `INSERT`s, the two that worked were there, and nothing said one had failed but a line of the client's own output. A GTID conflict ran `RESET MASTER` the same way, and no file named imported whichever dump came first.
- **`mkdir <path>: file exists` over a symlink whose target is gone.** The check for the path followed the link and read it as absent, and `mkdir` saw it as present, so every command in such a project stopped on a sentence that named neither the link nor its target. Met on a test machine with project directories linked to a temporary directory since removed. It now says the path is a symlink, where it points, and what to do
- **With `ports/publish false`, a stopped project's visitors could reach another project.** The proxy named the project's web server in an `upstream` block with `resolve`. nginx keeps the last address through a failed lookup, and a reload keeps it too, while docker hands a freed address to the next container that starts. Measured in a VM on nginx 1.28 with two such projects behind a proxy kept up by a third: with the first stopped and the second on its old address, 240 requests of 240 for the stopped project's host landed in the other project's nginx, cookies included, with or without `proxy:reload`; started in the opposite order, the two exchanged addresses and 227 of 231 did for 16 to 24 s. The same form made a project wait: a failed lookup is retried after `resolver_timeout`, 30 s by default, so a new project, or the only one running after its restart, answered 30 s after it was up. The name is now looked up per request through a variable in `proxy_pass`: 0 of 240, 0 of 4, and an answer as soon as `start` returns. On a machine where docker's upstream DNS answers NXDOMAIN instead of SERVFAIL the wait was 12 s and nginx drops the address by its source; that case was not measured with the new form. `TestAHiddenProjectNeverReceivesAnotherProjectsRequests` failed on the old form both ways, on the wait and, with `resolver_timeout 1s` so the wait passes, on the misrouted requests
- **That form has no keepalive, so the proxy now gets its ports back.** Every request is a connection to one address and the closing side holds the port for a minute: all 28 230 ports sat in TIME_WAIT and `connect()` failed, at 555 to 1 107 requests a second against 3 000 to 18 000 with keepalive. For such a project the proxy now sends `Connection: close`, so the project's nginx closes first, and its compose sets `net.ipv4.tcp_tw_reuse=1`, only on a machine with such a project: 2 400 to 16 000 requests a second and no failure, two runs at concurrency from 1 to 256, with a bare stack answering at once. A real application behind it was not measured. Rendered files of a machine with no such project are identical
- **One failed download ended a Shopware setup after its five-minute rebuild.** `composer create-project` ran once. Seen on three CI runs out of 25, 2026-11-01 to 2026-11-05: packagist answered, then "Failed to connect to api.github.com port 443 after 0 ms: Connection refused", and a new run minutes later passed. It is now tried three times, 15 s apart, from an empty directory each time, as `pecl install` is in the php image. A failed attempt prints what `api.github.com` resolves to in the container, because who refused is still not known; if it is a property of the machine, the retry will not help and those lines will say so. `TestCreateProjectSurvivesAFailedDownload` fails with the retry or the emptying of the directory taken out
- **`service:restart` left nginx holding addresses that may have moved.** Containers restarted together can come back on each other's addresses, and `fastcgi_pass` in a PHP stack goes through an `upstream` block, which keeps the address nginx read when it loaded its configuration. A running nginx that was not itself named is now reloaded after the restart, with `nginx -t` first; a reload that fails is a warning, since the restart it follows did happen. Not measured on a PHP stack: the swap was seen on Go workers. `TestARunningNginxIsReloadedAfterARestart` fails with the reload taken out, and the e2e `TestServiceRestartTouchesOnlyTheServiceNamed` asks the real nginx
- **A rebuild of a project with cron disabled ended in `exec: "service": executable file not found in $PATH` on an image without `service`.** Every `rebuild` and `start` stops cron when `cron/enabled` is not true, and the stop was a bare `service cron stop`; an Alpine image has no `service`, and the failed exec was printed above "Rebuild completed". Seen on a production machine running Packeton, which keeps its scheduler under its own supervisord, on every rebuild. madock starts cron only through `service`, so where there is none there is nothing of madock's to stop, and the stop now does nothing there. `TestCronStopIsQuietWithoutService` fails with the check taken out; `TestCronStopCallsServiceWhereItExists` shows the stop still runs where `service` exists
- **nginx kept the address its upstream had when nginx started.** A literal service name in `proxy_pass` is looked up once, at start, so an upstream container that came back on another address was answered 502 until nginx was restarted as well. Measured on a Go stand with its API in a worker, on a development machine: `service:restart` of two workers kept the container ids and swapped their addresses (.6 and .4) on one restart in five, and 4.5.37 answered 502 for the whole 30 s watched; on the fixed version two swaps of two gave 200 at once in one case and ten 502s, then 200 at 11 s, in the other, the ten seconds being the resolver's `valid=10s`. The proxy of custom, Go, Python and Ruby projects (`docker/snippets/nginx/proxy.conf`) and of the Node presets of Shopify and BigCommerce now names the upstream through a variable with Docker's resolver, so the name is looked up per request and cached for ten seconds, as Medusa and Spree already did. An upstream that is not up yet is a 502 for that request instead of an nginx that does not start. The golden files show it in every stack with that proxy. PHP stacks keep their `upstream` block for `fastcgi_pass`, which a variable cannot name; the entry below covers them
- **The shared proxy did not come back after a project's network was recreated while it was stopped.** A stopped proxy container keeps the id of every project network it was joined to; once a project's stack is recreated, `up` of that container fails with "failed to set up container networking: network … not found", and `start` and `proxy:start` failed the same way until `proxy:rebuild`. Seen on a development machine: `proxy:stop`, then `start` of a project whose configuration had changed. The proxy is now recreated when `up` fails with that, once. `TestAProxyOnARemovedNetworkIsRecreated`, `TestAnotherProxyFailureIsNotRetried` and `TestARecreateThatFailsIsNotRepeated` fail with the retry, the match on the error or the guard against a second recreate taken out
- **`start` and `rebuild` reported success over a shared proxy that was not running.** Both bring the proxy up on the way and dropped the error of that `compose up`, so a project came up with none of its hosts answering and the command said "Containers started" / "Rebuild completed". When the project has `proxy/enabled` and the proxy is not running afterwards, they now say so, point at `proxy:logs` and `proxy:rebuild`, and leave out the success line. Asked after the fact rather than read from the error, so a proxy that was created and then exited is caught too. `TestAStoppedProxyIsReportedForAProjectBehindIt` and `TestAProjectWithoutTheProxyIgnoresIt` fail with either half of the check taken out
- **A rebuild left the machine down when Docker Hub did not answer.** `rebuild` pulls to look for newer images after it has taken the project down, and the shared proxy with it when no other project runs; a pull that failed was fatal, so every site stayed down until somebody ran `proxy:start`. Seen on a development machine: a timeout on `axllent/mailpit`. A refresh that cannot reach the registry now continues with the images already on the machine and says so; an image that is not there still fails. `TestARefreshThatCannotReachTheRegistryUsesTheLocalImages` fails with the fallback taken out
- **`proxy:start` said Done over a proxy that did not start.** The error of the `compose up` was logged and dropped, so `proxy:start`, `proxy:restart` and `proxy:rebuild` printed Done and exited 0 with the proxy down. Seen on a development machine: docker answered "failed to set up container networking: network … not found" and exited 1. The commands now print the error, point at `proxy:rebuild` and exit 1
- **`project:remove` of a stopped project printed `could not reclaim /var/www/html through …: container … is not running`.** Handing the files back is tried through the project's container first and through a throwaway one second, and a stopped project is the case the second exists for; the first failure was printed anyway, ahead of a removal that worked. It is reported now only when both fail, with both reasons. Seen on the test VM removing a stopped Magento project. `TestReclaimIsQuietWhenTheThrowawayWorks` fails with the old line put back
- **OpenSearch ran a second JVM nobody used.** The image starts its performance analyzer agent beside the node, and madock reads nothing from it. `DISABLE_PERFORMANCE_ANALYZER_AGENT_CLI` turns it off. Measured on the test VM, Magento 2.4.8 with sample data, OpenSearch 2.19: one JVM instead of two, 98 MB RSS less; `setup:upgrade`, a full reindex, full-text search, layered navigation, a product saved with three images, a guest checkout to a placed order and the admin product grid all pass, and seven uncached pages take 1.0–1.6 s against 1.1–1.9 s before. The golden files show the line in every stack with OpenSearch
- **A MySQL or MariaDB container stopped during crash recovery was killed, and recovered again on the next start.** InnoDB does not act on SIGTERM until recovery is over, and docker kills after ten seconds. A database starts with recovery after a kill, and so does every clone taken from a running one by an atomic snapshot engine, so a clone stopped a few seconds after its start was a 10 s stop that ended in SIGKILL and left the next start recovering too. `db` now has `stop_grace_period: 30s`. Measured on the test VM, MariaDB 10.6, 1.2 GB, default 96 MB redo log, killed under write load: ready after 1, 3 and 9 s of recovery; stopped 2 s into it, 10.26 s and no clean shutdown in the log. A stop after recovery is unchanged at 0.3–0.9 s, background rollback included. The golden files show the lines in every stack with a MySQL or MariaDB database
- **`madock stop` waited ten seconds for the application container of a custom, Python, Go or Ruby project.** Its CMD was `bash`, and with `tty: true` that is an interactive shell, which ignores SIGTERM even with docker's init passing it on; docker waited its timeout and killed it. The CMD is `sleep infinity` now — the container only has to stay up for `madock bash` and `madock cli`, which exec into it. Measured on the test VM, custom project with no language: `stop` 10.6 s → 1.4 s. The golden files show the one line in six images
- **Builds used go1.27.0 with eleven advisories the code reaches.** go.mod named no toolchain, so CI, releases and local builds used the release the module was written against: nine standard-library advisories (net/http, HTTP/2, TLS, textproto fixed in go1.27.2; x509 in go1.27.3) and two in `golang.org/x/crypto/ssh` (v0.52.0, reached through `remote_sync`). go.mod now says `toolchain go1.27.3`, and x/crypto is v0.56.0. Most of them are server-side or need a hostile server on the other end, and madock is a client talking to known hosts; they are fixed because the fix is two lines. `govulncheck ./...` after: 0 the code reaches. A weekly `Vulnerability check` workflow reports new ones without failing anything
- **Every clone and snapshot waited ten seconds for the snapshot helper to stop.** Its main process is an idle shell that ignores SIGTERM, so `stop` waited docker's ten seconds and killed it anyway — the `Exited (137)` it was left in. The helper's work is done by then, so it is now killed and removed. Measured on the test VM: `project:clone --from --no-start` 11.0 s → 1.9 s, of which the helper's stop had been 10.2 s. `TestSnapshotHelperIsKilledNotStopped` fails with the stop put back
- **`project:orphans` never reported an image.** It asked `docker image ls` for `{{.Name}}` and `{{.Label …}}`, which image listings do not have; the template failed, and a failure counted as an empty list. The labels are read with `image inspect` now. On the machine checked: 0 images reported before, 55 after. A script that reads its exit status sees 1 where images are left, as it always did for volumes and networks. `TestParseLabelledImages` covers the reading
- **A failed `project:clone` said only `exit status 1`.** When `docker compose up` of the snapshot helper failed, the error came from `logger.Fatal` with no text from docker, and under `--quiet` docker's output went nowhere. Compose's stderr is now kept and the last lines of it are the error; with `--json` the answer is `{"success": false, "error": …}` carrying them, not an empty stdout. The same applies to the `up` that creates a project's containers
- **A failed `project:clone` left a half-made project.** Its directory under `projects/`, its runtime, its containers, volumes and networks, and an empty directory beside the source stayed; the next clone of that name was refused as existing, and `project:remove` found a project with nothing in it. A failure after copying starts now removes all of that (the directory beside the source only when the clone created it). An empty `--name=` or one with a slash is refused before anything is made, since the removal is pointed at `projects/<name>/`; `TestNameRefusal` fails with the empty-name refusal taken out
- **Docker ran out of address pools after enough clones.** Every project's network holds a subnet, and a network nothing uses still holds it: a machine running test clones had 26 such networks, and the next clone failed with "all predefined address pools have been fully subnetted". When `up` fails with that, madock removes its own networks (compose label `madock_*`) that no container uses — running or stopped, since a stopped container cannot start without its network — and runs `up` once more. Somebody else's compose networks are not touched. `TestIsMadockNetwork` fails with the label check loosened
- **The snapshot helper stayed behind, `Exited (137)`.** After `project:clone` and every `snapshot:create` / `snapshot:restore` the helper was stopped, not removed, so `start` reported "Left over from a service this project no longer has: snapshot", and on a `--no-start` clone it kept the project's network alive. The helper is now removed when its work is done, with the project's network when nothing else is on it; the volumes stay. The e2e `TestCloneLeavesNoHelperAndNoNetworkBehind` checks both after `--no-start`
- **`start` could leave some services of a clone uncreated.** The records of what a project's containers were created from live in the shared cache under the project's name, and `project:remove` did not remove them, so a new project of a removed one's name — `dbg1` cloned, removed, cloned again — compared its first start with the old one's. The services that differed were recreated, the rest were trusted to exist, and `compose start` woke what was there: valkey stayed uncreated on one clone in three to five, with no error. `project:remove` and `project:clone` now drop the records, and `start` creates any declared service that has no container before waking the rest. `TestForgetAppliedRemovesBothRecords` and `TestMissingFromNamesServicesWithoutAContainer` fail with either half reverted
- **The JSON documentation of `project:clone` left out the envelope.** It answers `{"success": true, "data": {"name", "path", "hosts"}}`, as every `--json` command does; the page said a bare object. `project:list --json` is the one command that prints a bare array, and the page now says so
- **`config:unset` left an empty parent element behind.** Removing the last child of a group (`varnish/enabled` and `varnish/config_file`) kept `<varnish></varnish>` in the file. It reads back as a value, and every other key under `varnish/` then failed to assemble with "is already a value". A group now goes with its last child, up the chain that it empties. This holds for every removal, including the one `rebuild` makes when the project deletes a setting. The renderer also reads an empty group that an earlier version left behind as a group, instead of failing. `TestEditXml_RemovingEveryChildTakesTheGroup` and `TestRenderReadsAnEmptyValueBesideItsGroupAsTheGroup` cover it
- **`rebuild` rendered the configuration after the containers were stopped.** A value the templates could not assemble failed the nginx render after `docker compose down` had run, which left the stack half stopped. The configuration is now rendered before anything is taken down, with or without `--no-cache`. `TestWithoutNoCacheTheRenderStillComesFirst` checks the order
- **`config:unset` reported a default as still set.** The check read the merged configuration, which holds the defaults, so `varnish/enabled` was reported as "still set to false" in `.madock/config.xml` when nothing stored it. The check now reads only what is stored, and says when a default applies. `TestStoredValue_ADefaultIsNotAStoredValue` covers it
- **`restart` rendered the configuration after the containers were stopped**, the same as `rebuild` did. It now renders first, and `TestArgumentsAreReadBeforeContainersStop` checks the order
- **`config:unset --global` did not reach `projects/config.xml`**, the file `config:set --global` writes, so a setting written that way could not be removed. The installation's files are now edited under the default scope they are read under. `TestUnsetGlobal_RemovesASettingFromTheSharedFile` covers it
- **A muted clone's RabbitMQ container was left stopped after its queues were purged.** A stopped container of the project makes `start` wake it and create nothing else when the stack record matches, so the broker alone could come up. The container is now removed after the purge, as with `--no-start`; the volume stays, and `start` creates the stack. Without the flag nothing else changes: on the clone checked, `start` found the stack changed (the muted clone's `egress` service) and recreated every service, so the broker alone never came up. `TestAMutedCloneWithAPersistedBrokerStartsTheWholeStack` checks the whole stack after `start`; it passes with the removal, and it is a guard, not a proof that the old code fails
- **A snapshot did not remember the passwords its data holds.** A database or broker takes its passwords from the configuration once, when its volume is initialised; after that the volume holds them. Restoring a snapshot, or `project:clone --from` it, after the configuration's passwords changed gave a database that refused every client madock started. A snapshot now records `db/root_password`, `db/password`, `db2/*` and `rabbitmq/password` in `credentials.xml` (written like the config, so an extension that encrypts secrets encrypts these), and `snapshot:restore` and `project:clone --from` put them back into the project's configuration. A snapshot taken before this has no record and changes nothing. `TestASnapshotGivesBackThePasswordsItWasTakenWith` fails with the comparison against the current values taken out
- **`setup:env` wrote Elasticsearch into env.php whatever the project ran.** `engine = elasticsearch<major>` and `elasticsearch7_server_hostname = elasticsearch` were written unconditionally, so on OpenSearch — every Magento 2.4.8 and later — an imported shop's `setup:upgrade` failed with "No alive nodes". With `search/opensearch/enabled` it writes `engine = opensearch`, `opensearch_server_hostname = opensearch`, `opensearch_server_port = 9200` (found by a tool that drives madock, 2026-10-25)
- **`setup:env` reported success over an env.php it never wrote.** With no `core_config_data` in the database, or no connection to it, the script ended with `die("…")`, which exits 0. It now exits 1 with the reason on stderr
- **`setup --platform <p>` did not read the version from the code.** Detection ran only when no platform was named, so `setup --platform magento2` on a 2.4.8-p5 shop got the newest release's defaults — PHP 8.5, which its lock refuses. With the platform named and no `--platform-version`, the version is read from the project's `composer.lock` / `composer.json` as without it; code of another platform than the one named is said, and the platform named is set up. The e2e `TestAnImportedMagentoGetsItsOwnVersionAndItsSearchEngine` (a 2.4.8-p5 lock, `--platform magento2`: PHP 8.4, OpenSearch in env.php, a non-zero exit with no shop tables) fails with each of the three fixes reverted
- **A refused setup left an empty `projects/<name>` behind.** setup made the project's entry in the installation before the platform's own checks ran, so a `--preset` that matches nothing — or an `--allow-advisory` an extension refuses — refused with exit 1 and still registered a project that never was (found running such a refusal on a test VM). The directory is made when the configuration is saved. The e2e `TestAnUnmatchedPresetIsRefused` now also checks `projects/<name>`, and fails with the early directory put back
- **Code inside a container did not trust madock's CA.** madock put `madockCA.pem` only into the host's store, so PHP's `file_get_contents("https://<project>.test")` in the php container failed with "operation failed" (curl from the shell worked, `SSL_CERT_FILE` or `verify_peer=false` got through): on OrbStack the host's roots reach the container's bundle but no hash file does, and on Docker Desktop not even the bundle has it. Every application image (php, app, golang, python, ruby, nodejs) now installs the CA from the build context into `/usr/local/share/ca-certificates/` and runs `update-ca-certificates`. The build context always carries `madockCA.crt`, empty without a CA, so no build fails on it. A CA created anew says that projects need `madock rebuild` to trust it. The e2e `TestCodeInTheContainerTrustsMadocksCA` fails with "operation failed" with the CA left out; the golden files show the added block in every application Dockerfile and nothing else

Added:
- **`madock opencode`: the opencode CLI in a sandbox, against a model of your own.** `opencode/enabled` adds three services. `opencode` holds node, opencode and the project's code, on an internal network with no database and no internet; opencode's own `external_directory: deny` stops only its write tool, and a shell command it runs writes wherever the user can, so the boundary is the container. `opencode-llm` is nginx forwarding to `opencode/base_url` and nowhere else (default `http://host.docker.internal:8080/v1`, an OpenAI-compatible server on the host's 127.0.0.1). `opencode-exec` is the project's own image with sshd, reached over a key madock generates: `php`, `composer`, `go`, `python`, `ruby` and scripts such as `bin/magento` in the opencode container run there, in the same directory, and `madock-exec <command>` runs anything else. It takes build, code, extra_hosts and networks from the main service and nothing else — not the host user's `~/.ssh` or `~/.composer`. What runs in it reaches what the application reaches. `opencode/agents_file` replaces the generated AGENTS.md with a file on the host. The image installs npm `@opencode/cli` at `opencode/version` (default 2.2.5); `config:set opencode/version` and `rebuild` upgrade it, since the version is part of the install line and a cached layer cannot outlive it. The image carries ripgrep, which opencode's glob and grep tools run. On images that run RUN under bash with madock's umask 0002 — the php image — `/run/sshd` came out group-writable and sshd refused to start; it is made at start now, 0755. madock's configuration wins over a project's own `opencode.json`: opencode reads a project file over `OPENCODE_CONFIG`, and one committed for developers' machines named ollama on 127.0.0.1, which the sandbox cannot reach (ECONNREFUSED). A wrapper ahead of the binary passes madock's file as `OPENCODE_CONFIG_CONTENT`, which is read last; the project's instructions and tools still merge in. Measured in a git project with such a file: the bare binary picked the project's model, the wrapper madock's. Measured on a custom project with a local gpt-oss-20b: from the opencode container, the internet and the database answer curl exit 6, the model answers through the proxy, and a shell command the model ran printed the exec container's hostname. `TestOpencodeIsOnTheInternalNetworkOnly` fails with the egress network added to opencode, `TestExecTakesAnAllowlistFromTheMainService` with `~/.ssh` mounted into opencode-exec; the golden files `magento2-opencode` and `custom-none-opencode-isolation` show the services
- **`system:df [--json]`** says what fills the Docker disk: build cache, images (and the untagged `<none>` ones among them), and volumes, each with how much of it no container uses, then the same per madock project — the project's own image layers and all its volumes, and whether the registry still knows it. It removes nothing. Nothing in madock could answer this, and `docker system df -v` lists hundreds of names with no project; found when a Docker VM reached 88% and the space could have been cache, clones' images or databases, which call for three different decisions. Measured on that machine: 60.0 GB build cache, all unused; 50.3 GB images, 38.5 GB unused, 34.4 GB of them `<none>`; 16.2 GB volumes. Sizes are unique sizes, so a layer shared by twenty images is counted once — the first version added full sizes and reported 249 GB of `<none>` images on a 50 GB store. `TestParseDiskUsageSplitsByKindAndProject` fails with full sizes or with the first matching project name instead of the longest
- **`docker.PlanPrune`, `RemoveImages` and `PruneBuildCache`** for an extension's `disk:clean`: the images of madock projects no container uses, running or stopped — by the compose label, which compose puts on the images it builds, untagged ones included, or by a `madock_` name; another stack's images are not candidates — and the build cache not in use, with `--all`. Without `--all` docker removes only dangling cache entries: on the machine `system:df` was written for, 60.0 GB were counted unused and 18.3 GB went. That machine had 194 such images, 11.4 GB, 151 of them untagged and found only by their label. madock itself has no command that removes them; a `system:prune` was written and taken out again before any release, as a second `disk:clean`. `TestPlanFromTakesOnlyUnusedImagesOfMadockProjects` fails with the used-by-a-container check removed or with every untagged image counted as madock's; `TestBuildCachePruneTakesEveryUnusedEntry` without `--all`
- **`project:clone --no-start`** writes the clone's files and restores its data from the snapshot, and creates no container of the clone; `madock start` in the clone creates and starts them. Without the flag nothing changes. With `--muted` and a persisted RabbitMQ the broker's container is removed after the queues are purged, so `start` creates the whole stack: a stopped broker container made `start` wake it and create nothing else. `TestCloneWithNoStartCreatesNoContainerUntilStart` and `TestCloneWithNoStartAndAPersistedBrokerStartsTheWholeStack` cover it
- **`setup --allow-advisory <ids>`** for a Magento download: security advisories Composer may install past for this one project, named by id (`PKSA-…`, `CVE-…`, `GHSA-…`; never all of them, nothing else is accepted). create-project runs with `--no-install`, the ids go into the project's composer.json as `audit.ignore`, and the install reads them, so later updates of that project keep the decision. For a Magento below 2.4.8 on a machine of your own — Composer blocks all of them since 2026-09-29 — setup's warning names the two ids. The e2e `TestAnAcceptedAdvisoryLetsComposerInstallPastIt` checks the mechanism on the Composer the images carry: flysystem 2.5.0 is blocked by PKSA-w9tt-7782-78jx, installs with that id accepted, and stays blocked with another id accepted
- **`setup --preset` that matched no preset went on with the defaults.** It warned "not found, proceeding with manual configuration", and under `--yes` manual configuration is the defaults: `--preset magento-247` — the example `--help` itself gave, which matches nothing — set up Magento 2.4.9 (found by a tool that drives madock, 2026-10-25). On every platform it is now a refusal before anything is written, listing the presets that exist; the help's example is one that matches (`2.4.8`). `TestAnUnmatchedPresetNamesTheOnesThatExist` and the e2e `TestAnUnmatchedPresetIsRefused` fail with the old fallback
- **`php/composer/shared_cache=false` left the project on the shared cache** when it had been on before: the `composer/cache` link stayed. The link is removed — the link only; the shared cache it pointed at is untouched. `TestTurningTheSharedCacheOffRemovesTheLinkAndNothingElse` fails without it
- **Setup names why Composer refuses Magento below 2.4.8** before the download fails: every release below it requires league/flysystem 1.x or 2.x, advisory PKSA-w9tt-7782-78jx (2026-09-29) covers every flysystem up to 3.35.2, and the only fixed release, 3.36.0, needs Magento 2.4.8+ — measured against packagist's advisories and repo.magento.com's metadata. Not bypassed: that would install the vulnerable package on purpose. An existing project of such a release still starts. `TestComposerBlocksEveryReleaseBelow248` fails with the boundary moved to 2.4.7
- **`db:execute --json` answered a bare array**, the one `--json` command outside `{"success": …, "data": …}`, so a caller reading `success` found nothing (found by a tool that drives madock, 2026-10-23). The rows are now `data`. They still stream — into a temporary file rather than onto stdout — so a query that fails half way answers `{"success": false, "error": …}` instead of leaving half an array behind, and the several-result-sets warning goes to stderr with the rest of the progress. `TestRawDataIsWrappedInTheResponse` and the e2e `TestDbExecuteJSONIsOneDocument` fail with the wrapper left out
- **A command run outside any project left an empty project behind.** Checking whether the current directory is a project created `projects/<dir>/docker/{nginx,php}` in the installation whatever the answer, so a `config:set --global` from a home directory registered an empty shell named after it. A directory with no runtime config and no `.madock/config.xml` is now answered no and leaves nothing. `TestAQuestionOutsideAProjectCreatesNothing` fails with the early answer removed
- **`rebuild --no-cache` with a newly persisted Redis, Valkey or RabbitMQ kept that service stopped for the whole build.** The carry into the named volume stops the old service to copy its data, and it ran before the build, which takes minutes. The build now runs first and the carry after it, so the service is down only for the recreate, and a failed build leaves it untouched. Found reading the steps before turning `redis/persist` on for a production queue, not in use. `TestTheImagesAreBuiltBeforeRedisIsCarried` and `TestAFailedBuildCarriesNothing` fail with the carry moved back to the front
- **A bad answer from pecl.php.net failed every PHP image.** On PHP 8.4 and later the image ran `pecl channel-update pecl.php.net` and then installed nothing from pecl — mcrypt has no release for those versions — and on 2026-10-22 one `XML Error: 'Not well-formed'` from it failed a production rebuild to PHP 8.5.12. The channel update is gone: 8.4+ no longer talks to pecl.php.net at all, and on 7.2–8.3, which do install `mcrypt-1.0.7` from it, the install is tried three times, 15 seconds apart, before the image fails. pecl knows its channel without an update. Same change in `php/header` and `php/withoutXdebug`; the golden files show only these lines
- **A PHP image failed whole when the PPA refused a few packages.** On 2026-10-21, with the fixed PHP 8.5.12 / 8.4.27 just published, the PPA answered `503` to a handful of the ~60 packages on every attempt; apt gave up on the first refusal and the build failed five times in a row on two servers. The PHP images now set `Acquire::Retries "10"` (4.5.12 in `php/header`, 4.5.13 in `php/withoutXdebug`, which a project with Xdebug off builds from), so apt retries a refused download with a growing delay. Every PHP image's first layer changes, so the next build of each starts from scratch. The golden files show the one added line in each PHP Dockerfile and nothing else

Added:
- **`start` and `rebuild` warn about a service newer than the platform version supports.** The platform version is read from the project's code (`composer.lock`, `package.json` and the rest `setup` detects from) and each running service's configured version is held against the matrix's line for it, by major.minor: Magento 2.4.7 with `php/version` 8.4 prints `Outside the version matrix: php/version 8.4 is newer than magento2 2.4.7 supports (8.3 by the matrix)`, on stderr. A tool the matrix calls not compatible with that release (OpenSearch before Magento 2.4.3-p2) is named too. A warning only — madock starts it as configured. Older than the line is never named, because the matrix has no floor; a disabled service, a database of another engine than the matrix's, an image reference instead of a version, and code whose version cannot be read are not compared. `TestAVersionPastTheLineIsNamed` fails with the comparison turned off, `TestAnAnswerThatIsNoVersionIsNotCompared` with the readability check removed
- **`snapshot:create --json` and `snapshot:list --json` give `engine_bytes`** for a snapshot an engine took, when the engine reports its size (`snapshotengine.Sizer`). `size_bytes` is the snapshot's directory, which for such a snapshot is `engine.json` alone — a few dozen bytes for gigabytes of database. An engine that cannot say gives no field rather than a zero. `TestAnEngineSnapshotReportsTheEnginesSize` fails with the engine not asked
- **`docs/isolation.md`: working with untrusted code** — what a container gets from the host by default (`~/.ssh`, the shared composer home, `host.docker.internal`, ports on every interface), the five settings that close them, and what madock does not promise. `docs/workers.md` says when `exec` is added and how a worker loads `.env`
- **`ssh/mount`, default `true`.** Every application container (php, app, golang, python, ruby, shopware-messenger) had the host user's `~/.ssh` mounted read-only, with no way to say no — and read-only still lets code read the private keys. `false` mounts nothing, for code that must not see them: a project to clean of malware, a copy from a stranger; git over ssh inside then needs its own key. The default changes nothing; the `magento2-no-host-ssh` golden case fails with the condition removed from a template
- **`rebuild --no-cache` builds every image anew before anything is stopped.** `up --build` reuses the layer cache, and the layer that installs PHP (or any package) has an instruction that never changes, so a rebuild after a security release kept the old package and said nothing: on 2026-10-21, with PHP 8.5.12 / 8.4.27 fixing two remote code execution bugs and already in the PPA, `apt-cache policy` in a rebuilt container still offered 8.5.11. The flag runs `docker compose build --no-cache --pull` while the old containers are still serving, then the ordinary rebuild, which finds the new layers in the cache — the outage stays the length of a recreate. A failed build stops the run with nothing stopped. Refused together with `--changed`, which would see an unchanged definition and leave the new image unused. `TestBuildWithoutCacheSkipsTheCacheAndPullsTheBase` fails with `--no-cache` dropped

Fixed:
- **`config:set --global` was refused outside a project.** It writes only the installation's own config, but the dispatcher's project check ran before the handler and refused it in any directory that is not a project — so on a fresh server, where nothing is a project yet, an extension's `machine/zfs/root`, `snapshot/engine` and `snapshot/zfs/parent` could not be set through madock at all. A command can now name flags that take one run of it out of any project (`GlobalWith`); `config:set` names `--global` and `-g`. Without the flag it is refused outside a project as before. `TestIsGlobalFor` fails with the flags ignored, and with a `--global` after `--` counted
- **`snapshot:remove` and `snapshot/keep` could not drop a snapshot an engine holds.** The engine was handed the project's name without its configuration, and the engines find their storage from it (`snapshot/zfs/parent`, `snapshot/btrfs/path`) — every such snapshot would have been kept with a refusal about a missing setting. Found reading an extension's engines before using the call there, not in use. `TestAPinnedSnapshotStaysAndTheNextOldestGoes` fails with the name-only project
- **A binary with new templates kept the old ones on disk when its version number had not moved.** Extraction ran only when `.embedded_version` differed from the version constant, and between releases that constant does not change — every `-norelease` tag reports the release before it. Found on a server: a new build swapped in, and `my.cnf` stayed the previous one because both builds said 4.4.6. The stamp is now the version and a digest of the templates and scripts the binary carries (`4.4.6 sha256:…`), so any change to them is extracted once and an unchanged build still extracts nothing. Every installation extracts once after updating, because the old stamp has no digest. `TestExtractIfNeeded_NewTemplatesUnderTheSameVersionAreExtracted` fails with the version-only stamp

Fixed:
- **A worker command with shell syntax ran only its first part.** The command was run as `sh -c "exec <command>"`, so `a && b` and `a; b` stopped after `a`, and `set -a; . ./.env; …` failed on `exec set` — shell syntax worked only wrapped in a second `sh -c` by hand. A single program is still exec'd; a command with a separator, pipe, redirection, `$( )` or a leading builtin is run by the shell as written. The command is also escaped for the YAML it sits in and for compose: a `"` broke the whole compose file, and a `$` was substituted by compose from the host instead of by the shell in the container. `TestAWorkerCommandWithShellSyntaxRunsWhole` fails with `exec` always prepended
- **`madock status` did not list a worker that had stopped.** `compose ps` shows running containers only, so a `worker-<name>` service that refused to start was missing from the list — absent rather than failed. Stopped workers are now listed with their state and exit code (`worker-queue exited (exit 1)`, `"exit_code": 1` in `--json`); other stopped services stay out as before, so a stopped project does not list every service as exited. `TestStatusListsAWorkerThatStopped` fails with `ps` run without `-a`
- **The carry of 4.5.7 lost a Valkey's data that lived in the container's own layer.** `valkey/valkey:9` declares no `VOLUME`, so without `valkey/persist` its data is not in an anonymous volume but in the container itself; the carry found no volume, took the start for a fresh one, and the recreate removed the data with the old container. Found on a production store on 2026-10-20: 10 724 sessions, unrecoverable. The layer is now streamed out of the stopped container (`docker cp`) into the named volume, and **a carry that fails stops `start` and `rebuild` before anything is recreated**, naming `<service>/persist=false` as the way to keep the old container. `TestTurningPersistOnCarriesValkeyFromItsLayer` (on `valkey/valkey:9`) fails with the copy replaced by a no-op
- **Turning on `redis/persist` or `valkey/persist` began the service empty.** The named volume was new, and the data stayed in the anonymous volume of the old container, which compose does not carry over. `start` and `rebuild` now copy it across once, before anything is recreated: a `SAVE`, the old container stopped, the named volume created with compose's own labels, the files copied with the service's own image; the old volume is kept as the way back, and a copy that fails removes the empty named volume rather than leaving it to be adopted. RabbitMQ is said and not copied: its data lives under the old container's random node name. Found reading a server's Redis before switching it: a Packeton keeps its download statistics there. `TestTurningPersistOnCarriesTheOldData` fails with the copy skipped

Added:
- **Go 1.27 in the setup menu.** It topped at 1.26, while madock's own `go.mod` needs 1.27
- **`snapshotengine.SetArchiveCoder` and `snapshotengine.RegisterInUse`: an extension can give a clone from a tar snapshot its code without unpacking it, and keep a snapshot something lives on.** `project:clone --from` asks the coder before `files.tar.gz` is unpacked and skips the unpack when it answers; `snapshot:remove` and `snapshot/keep` ask every registered check first and keep a snapshot in use, its engine snapshot included. madock itself registers neither and clones and removes exactly as before. An extension's overlay code for clones uses both. `TestASnapshotInUseIsNotRemoved` fails with the check skipped
- **`configs.RegisterDerived`: an extension can add a rule to how the configuration is assembled.** It runs inside `applyDerived`, after madock's own rules and before the sendmail argument is rendered, so what it decides is what every reader sees. madock itself registers nothing and assembles exactly as before. `TestARegisteredDerivedRuleRunsAfterMadocksOwn` fails with the rules run after the sendmail argument
- **A snapshot engine can keep the project's code (`snapshotengine.CodeHolder`).** When it answers a `CodeDir` for the project, `snapshot:create` and `project:clone` write no `files.tar.gz` — the engine's snapshot holds the code with the databases and volumes at one instant — and the clone's directory beside the source becomes a link to the code in the clone of the storage. A clone directory that is not empty is refused rather than hidden behind the link. Engines an extension registers use it. `TestACloneDirectoryWithFilesIsNotReplaced` fails with `RemoveAll` in place of `Remove`
- **`ports/publish`, default `true`.** `false` publishes no port of the project on the host — not the web server, not the database, not any tool — and the shared proxy reaches the project's nginx (or varnish in front of it) over the `madock-proxy` network by the container's name. For a server whose projects must be reachable only through the proxy. The upstream is written with `resolve` and a `resolver` line is added to the proxy for it: nginx resolves upstream names when it loads its configuration, and without `resolve` the shared proxy refused to start with `[emerg] host not found in upstream` — the e2e run with it removed failed exactly so, before the project's container existed. `info:ports` and `info` report no port for such a project (`"published": false` in the JSON) instead of numbers nothing listens on. Nothing changes with the default: every golden file is identical. `TestAProjectWithoutPublishedPortsIsReachedOnlyThroughTheProxy` covers the route, the absence of ports and a proxy reload while the project is stopped
- **`clone/muted`, default `false`, and `project:clone --muted`.** A clone has its source's database, so its cron runs the source's jobs and its `mail()` reaches the source's customers. A muted one has cron off whatever `cron/enabled` says (`cron:enable` refuses), `mail()` sent to mailpit whatever `php/sendmail` says, and, with `rabbitmq/persist`, every queue of its broker emptied at clone time — the queues kept, because an application publishes to queues it declared once at setup. What madock cannot see stays the application's: an SMTP server or a webhook configured in its own database. `TestAMutedCloneRunsNoCronAndSendsNoMail` fails without the cron override; `TestAMutedCloneCannotActAsItsSource` covers the queues and the refusal
- **`project:clone --from <snapshot>` clones a saved state.** Without it a clone is the source as it is at that moment, and the source is stopped while it is copied. With `--from` the clone gets that snapshot's databases, volumes and files, and the source is neither stopped nor read: the archives are hard-linked into the clone when the filesystem allows, so a large snapshot is not copied a second time. A snapshot an engine holds is cloned by the engine when it implements `snapshotengine.SnapshotCloner`, and refused before anything is created when it does not. The name is matched as `snapshot:restore --name` matches it. `TestCloneFromASnapshotTakesItsSavedState` covers it
- **`snapshot/keep`, default `0` (no limit).** After a snapshot is taken, the oldest are removed until that many remain — by the timestamp, not by the name. A snapshot its engine refuses to drop (a clone still lives on it) is kept and said, and the next oldest goes instead. `TestAPinnedSnapshotStaysAndTheNextOldestGoes` fails when a refusal stops the cleaning
- **`snapshot:remove -n <name>`.** There was no way to remove a snapshot but deleting its directory, which with an engine left the engine's snapshot holding its space with nothing pointing at it. The engine's snapshot is dropped first and the directory only after; a refusal keeps both. `TestRemoveKeepsTheDirectoryWhenTheEngineIsMissing` fails with the order reversed
- **Snapshots and clones carry every named volume, not only the databases.** A snapshot held `dbdata`, `dbdata2` and the files; the search index (`elasticsearch_vlm_*`, `opensearch_vlm_*`, `meilisearch_vlm_*`) and Grafana's `grafanadata` / `lokidata` stayed behind, so a restore paired the old database with today's index and a clone started with an empty one. Each such volume is now archived as `vol-<name>.tar.gz` and restored into its own mount; `db.tar.gz` and `db2.tar.gz` keep their names, so every older snapshot restores as before and simply has no copy of the other volumes, which `snapshot:restore` says. A snapshot engine that takes only the databases leaves these volumes to tar, and a project that has any is then stopped for the copy even with `snapshot/live=auto` — a search index copied out of a running server is torn like a database. An engine says it takes every volume by implementing `snapshotengine.AllVolumes`. `TestTheListMatchesBothComposeTemplates` fails when a volume is declared in `volumes.yml` and not mounted by the snapshot helper; `TestAVolumeLeftToTarStopsTheProject` fails without the stop
- **`redis/persist`, `valkey/persist`, `rabbitmq/persist`, default `false`.** These services had no volume in compose: their data sat in the image's anonymous volume, kept across `stop`/`start`, invisible to snapshots and clones. `true` gives each a named volume (`redisdata`, `valkeydata`, `rabbitmqdata`), which snapshots and clones then carry. RabbitMQ also gets `hostname: rabbitmq`, because it stores its data under `rabbit@<hostname>` and a recreated container would otherwise start empty beside the old data. With the default nothing changes. `TestSnapshotsAndClonesCarryEveryNamedVolume` covers a persisted Redis through a snapshot, a restore and a clone
- **`db/flush_log_at_trx_commit`, default `0`.** `innodb_flush_log_at_trx_commit` was a literal 0 in `my.cnf`: the redo log is written about once a second, so a machine that crashes loses up to a second of commits its applications were told had succeeded. Right for a laptop, and the default stays; an installation or a project that runs production can now say `1`. Nothing changes until the key is set — the rendered `my.cnf` is byte-identical, which the golden files pin
- **A live snapshot holds every commit made before it.** With that setting at 0 an atomic snapshot captured the disk without the last second of commits; snapshot engines now flush the log first, with the setting raised to 1 for that one session, because InnoDB ignores `FLUSH ENGINE LOGS` while it is 0
- **Snapshot engines: `snapshot/engine` chooses what copies the databases.** `tar`, the default, is madock's own path and is unchanged. Another value names an engine a build registers through `src/helper/snapshotengine` — an extension can add copy-on-write ones — and `snapshot:create`, `snapshot:restore` and `project:clone` then hand `dbdata` and `dbdata2` to it; project files stay with `tar`. An engine that snapshots atomically keeps the project running (`snapshot/live=auto`, the default; `stop` always stops it). A snapshot an engine took holds `engine.json` in place of `db.tar.gz`, and is restored by the engine it names. A configured engine the build lacks is refused before anything is stopped or created, not copied with `tar`. `TestASnapshotHeldByAMissingEngineIsRefusedBeforeAnythingStops` fails, with a nil-pointer panic after `docker.Down`, when the check is removed
- **`php/ini/session_gc_maxlifetime`, default `1440`.** On Debian, PHP's own session garbage collection is off and `/etc/cron.d/php` runs `sessionclean` at :09 and :39. That script deletes every session file idle for longer than `session.gc_maxlifetime`, so a Magento admin with `admin/security/session_lifetime` at ten days was still logged out after 24 minutes. The value is written into both the fpm and the cli `php.ini`, because `sessionclean` reads both and takes the larger. The default is PHP's own, so nothing changes until the key is set. Applied by a php rebuild. Irrelevant when sessions are stored in Redis
- **`madock matrix [--json] [--platform <name>]` prints the compatibility matrix**: every platform's tools in evaluation order with their rules and defaults, its presets with filled descriptions, its budgets, and `common.xml`'s tools and menu lists. For tools that build environments from the same rules and need all of them at once rather than one answer per version. Runs outside a project. `docs/version_matrix.md` says how to evaluate it; `TestTheExportAnswersWhatTheMatrixAnswers` checks that the export, evaluated that way, gives what `setup` gives for every version a rule names and every preset — it fails with `by` or `default` left out of the export

**v4.4.6**

Fixed:
- **`start` in one project warned about an encrypted secret in another.** The warning lived in the XML parser, which runs for every project config a command reads — `start` in a Magento stand said "A secret in this project's configuration is encrypted" about a `rabbitmq/password` an extension had written into a different project's file. The parser is silent now; the warning comes once, only from the current project's own configuration, and names the project. madock still decrypts nothing: it has no key. `TestParsingAnotherProjectsConfigSaysNothing` fails with the warning put back into the parser

**v4.4.5**

Changed:
- **Matrix tool names follow `config.xml`.** `<elastic>` is `<elasticsearch>`, as in `search/elasticsearch`, and so is the preset placeholder (`{elasticsearch}`). The menu list of database engines was `<dbengine>` while the rules in the same file called the same choice `dbtype`; both are `dbtype` now, as in `db/type`. The files are compiled into the binary, so nothing outside madock reads the old names. Every answer is unchanged: the golden file passes untouched

**v4.4.4**

Changed:
- **The matrix files have no attributes; they are shaped like `config.xml`.** `<tool name="php"><when from="2.4.9">8.5</when>` is now `<tools><php><rule><from>2.4.9</from><value>8.5</value></rule>`, presets and menu lists likewise, and an empty answer is `<value/>`. Every answer is unchanged: the golden file of every boundary version of every platform passes untouched. A test refuses an attribute anywhere in the files
- **`<resource>` is `<budgets>`, nested like `config.xml`, and says what it is.** Of its six keys only the search engines' `memory_limit` is a container limit; the rest are what a program takes inside its container — the database's buffer pool and caches (`db/memory`; the database container itself has no limit), Java's heap, Memcached's cache. Calling them "container memory" made them look like the same thing as an extension's `resources:*`, which are container limits. No platform sets one, so nothing else changes. `docs/version_matrix.md` has the table

**v4.4.3**

Added:
- **A platform can set its own container memory in its matrix file: `<resource key="search/opensearch/heap">2g</resource>`.** For the database, Elasticsearch, OpenSearch and Memcached memory keys. Applied when a project's configuration is read and never written into it, so a change reaches every project of that platform at its next rebuild; the order is madock's defaults, the platform's value, `projects/config.xml`, the project — anything set by hand wins. No platform sets one yet, so nothing changes today. A value equal to madock's default is refused by a test, because a copy stops following the default the day it changes. `TestAPlatformResourceReplacesTheDefaultAndNothingElse` fails when the platform value is laid over the project's

**v4.4.2**

Changed:
- **`setup`'s version menus come from the matrix too: `<offer>` in `src/model/versions/matrix/common.xml`.** They were literals in `src/helper/setup/tools`, a third copy beside the matrix and the presets. The lists are unchanged
- **The menu always shows the default it was given.** The matrix's own default was sometimes not on the list — OpenSearch 2.5.0, the default for Magento 2.4.6, was not — so nothing was highlighted and the default could be reached only by typing it under "Custom". A default missing from a menu that takes a free value is now shown right after "Custom" and highlighted; the closed menus (database engine, search engine, language) are left as they are. `-y` is unaffected: it always took the default. `TestTheMenuOffersTheDefaultItWasGiven` fails with the insertion disabled

**v4.4.1**

Changed:
- **The version matrix is data: `src/model/versions/matrix/<platform>.xml`, one file per platform, compiled into the binary.** It was hand-written Go, a function per tool per platform. Rules are read top to bottom, the first match wins, `from=` is "this version or later" compared as versions and `version=` is an exact name; `by="php"` lets Xdebug follow PHP. The format and how to change it are in `docs/version_matrix.md`. Moving it changed no answer except two that carried nothing — `PlatformVersion` is now echoed for platforms with one stack, and a stack with no PHP gets no Xdebug instead of `2.7.2` — which `golden/testdata/matrix.golden.json` pins, together with every answer for every boundary version of every platform
- **The setup presets are built from the matrix.** They were a second, hand-kept copy of the same answers and had drifted from it in twelve of twenty-two presets: "Magento 2.4.6-p4 (LTS)" from the menu gave PHP 8.2 and Elasticsearch, typing 2.4.6-p4 gave PHP 8.1 and OpenSearch. A preset is now a name, a description and a platform version in the same XML; picking it gives exactly what typing its version gives, and its description is filled in from those versions. Shopify and BigCommerce flavours (`hydrogen`, `catalyst`, …) are named versions in their matrix

Fixed — where the two copies disagreed, the value is now the vendor's, checked on 2026-10-15 and noted in each file:
- **Magento 2.4.6**: PHP 8.2 and MariaDB 10.6, which the matrix had as 8.1 and 10.4; OpenSearch 2.5 and RabbitMQ 3.11, which the preset had as Elasticsearch and 3.12. Adobe's patch-level changes for 2.4.6-pN are in: OpenSearch 2.12 from p5 and 2.19 from p10, RabbitMQ 3.13 from p7 and 4.1 from p10, Redis 7.2 from p8, MariaDB 10.11 from p11
- **Shopware 6.5**: PHP 8.2, the version Shopware recommends (8.3 in the matrix); MariaDB 10.11 (10.6 in the preset)
- **Sylius 1.13**: Node 20 — Sylius 1.13 supports 18 and 20, and the matrix gave 22
- **Medusa 2.x**: Node 22.22 for the latest, which `@medusajs/medusa` requires (`>=22.22.0`; the preset had 22.11), and 20.19 for 2.0, the floor the docs state (20.18). No Medusa stack carries RabbitMQ any more: Medusa does not use it
- **OpenSearch on a Magento release that cannot run it is refused.** The matrix answers `NotCompatible` before 2.4.3-p2, and that answer was never checked: chosen with `-y` it became the OpenSearch image tag and the project failed at the image pull. `setup` now says from which release OpenSearch works; a version given with `--search-engine-version` is still taken at its word. `TestOpenSearchIsRefusedWhereTheMatrixSaysNotCompatible` fails with the check removed, `TestTheFirstMatchingRuleWins` with the rules read in reverse

**v4.4.0**

Fixed:
- **A Magento patch release was detected as a later version and set up with the wrong stack.** `setup` reads the version from `composer.json` through `cleanVersion`, which dropped every character that is not a digit or a dot: `2.4.7-p3` became `2.4.73`. While versions were compared as strings that happened to give the right tools; since 4.3.7 compares them as numbers, `2.4.73` is later than `2.4.9`, and a store pinned to `2.4.7-p3` was offered PHP 8.5, MariaDB 11.8 and OpenSearch 3.0. The `-pN` suffix is now kept, and any other suffix is dropped whole — `2.4.8-beta1` used to become `2.4.81`. Projects already set up are not affected: their stack is in their configuration. `TestAPatchReleaseGetsTheStackOfItsLine` and `TestCleanVersionKeepsTheMagentoPatchSuffix` fail with the old strip
- **`snapshot:restore --name backup` could restore a different snapshot.** Any snapshot whose creation name started with `backup-` matched too, and the newest was picked by whole name, so `snapshot-backup-old-2026-01-01-…` won over `snapshot-backup-2026-10-15-…` ('o' sorts after '2') and its data was restored with a success message. A creation name now has to be followed by exactly the timestamp, and the newest is picked by that timestamp. `TestANameMeansExactlyThatNameAndTheNewestOfIt` fails without the timestamp check
- `snapshot:list --json` wrote through the old printer, which on an encoding error printed the error to stdout and exited 0; it uses `output.Writer` like the other commands

Changed:
- **One rule for what counts as `--json`: `output.Requested`.** madock's dispatcher and the commands of a layer built on madock each had their own copy, and they had drifted — one read the arguments from the command name, the other from the first argument after it. Both now call this one
- `project:clone --json` reports the hosts it rewrote, collected in the loop that rewrites them, instead of reading the configuration back and filtering it a second time

**v4.3.9**

Fixed:
- **A refusal before the command ran put text on stdout under `--json`.** Run from inside an already registered project — a Deployer `current` — `backup:list --json` answered with the nested-project refusal in red on stdout, where one document was promised; found while rolling 4.3.8 out on a production machine. The refusal is printed by the configuration layer and ends in `os.Exit`, before any command can call `output.Begin`. The dispatcher now diverts stdout to stderr whenever `--json` is on the command line, for everything madock prints before the command — templates unpacked, a migration, a nested-project or version-requirement refusal — and hands stdout back just before the command runs. Such a failure now leaves stdout empty and exits 1, which the JSON contract already defines as a failure. e2e `TestARefusalBeforeTheCommandLeavesStdoutEmpty` fails with the diversion disabled (measured on the e2e VM); `TestStdoutIsDivertedUntilTheCommandRuns` covers the hand-back

**v4.3.8**

Added:
- **`--json` on `snapshot:create`, `snapshot:restore` and `project:clone`, and a new `snapshot:list`.** These commands copy volumes, stop and start containers and untar into helpers, and print as they go, so with `--json` that progress goes to stderr and stdout carries one document written at the end — `output.Begin` in `src/helper/cli/output`, for any command that does work rather than a lookup. A failure that ends the process from inside a helper leaves stdout empty and exits non-zero; an empty stdout is never a success. `snapshot:restore --json` requires `--name`, because without it the snapshot is chosen at a prompt. `snapshot:list` exists because the only list of snapshot names was the one `snapshot:restore` prints before asking for a number; it sorts by the timestamp at the end of each name, so a snapshot created as `-n zzz` is not listed after a newer `-n aaa`. `TestProgressGoesToStderrAndTheDocumentToStdout` fails without the diversion, `TestSnapshotsAreListedOldestFirstWhateverTheirName` with a sort by name

Fixed:
- **`snapshot:restore` refused on a deployer project, then rebuilt it and reported success.** The refusal returned nothing, so the command went on to `rebuild` and printed "Snapshot restored successfully" with exit status 0 after restoring nothing. It now exits 1. `TestARestoreRefusedOnADeployerProjectSaysSo` fails with the old return
- **`project:clone` refusals exited 0.** A name that already exists, a name or suffix with a period or space, an empty `--domain-suffix` and a deployer project all printed the reason and exited 0, which a script reads as a clone made. They exit 1

Docs:
- `snapshot.md` said `project:clone` copies a running source; it stops the source for the copy, as `snapshot:create` does. `project_clone.md` now names `--domain-suffix`, which is required

**v4.3.7**

Fixed:
- **Platform versions were compared as strings, so a two-digit segment picked the wrong tools.** Every version provider decided with `mageVer >= "2.4.9"`, which compares bytes: `"2.4.10"` sorts below `"2.4.2"`, so the first two-digit Magento release would have been set up with PHP 7.4, MariaDB 10.4, Redis 5.0 and no OpenSearch; `"2.4.7-p10"` sorted below `"2.4.7-p5"` and got RabbitMQ 3.13 instead of 4.1; Shopware `6.10` got no PHP, database or search engine at all; and a PHP `8.10` would have been given the Xdebug of 8.1. They now go through `versions.AtLeast`, which compares segments as numbers and reads a Magento `-pN` as a patch on top of its release; any other suffix (`-beta1`) still counts as the release itself, as before. The install command's search-engine and 2FA branches use the same comparison. Every version that exists today gets the same answer as before, with one exception: Sylius 1.9 sorted after 1.13 and was given PHP 8.2 and MariaDB 10.11, and now takes the same defaults as 1.10 and 1.11. `configs.CompareVersions` is not reused because it reads `7-p5` as 0 and so puts every Magento patch release below the release it patches. `TestTwoDigitSegmentsAreComparedAsNumbers`, `TestTwoDigitMinorIsLaterThanOneDigit` and `TestXdebugForATwoDigitPhpMinor` fail against the old comparisons; `TestCompare`, `TestGetOpenSearchVersion` and `TestGetRabbitMQVersion` fail with the patch suffix ignored

**v4.3.6**

Changed:
- **Stripping `SET @@GLOBAL.GTID_PURGED` from a dump is a helper, `src/helper/sqldump`.** `db:import` already did it when a server refused the statement, inside its own package where nothing else could reach it; a backup restore needs the same thing every time, because restoring into the server the dump came from always conflicts with that server's own GTID_EXECUTED. The statement is now matched only at the start of a line: the old check matched the text anywhere, so a data row mentioning it would have been dropped from the import without a word. `TestARowMentioningTheStatementIsKept` fails with the old match, `TestTheGtidStatementIsDroppedAndNothingElse` with the drop disabled

**v4.3.5**

Fixed:
- **Kibana and OpenSearch Dashboards ran emulated on every arm64 machine.** Both compose snippets pinned `platform: linux/x86_64` whatever the host, so on an Apple Silicon Mac docker pulled the amd64 image and ran it through emulation even where an arm64 image exists. The pin is now written only for versions published for amd64 alone — kibana before 7.16, opensearch-dashboards 1.0 — checked on Docker Hub on 2026-10-08; every version madock's setup offers (Elasticsearch 7.17 and 8.11, OpenSearch 2.8 to 3.0) has an arm64 image. A project with a dashboard enabled recreates that container once; on an amd64 host it keeps the same image. `TestDashboardsRunNativeWhereAnImageExists` fails against the old snippets

**v4.3.4**

Fixed:
- **`php/ini/memory_limit` and `php/ini/max_execution_time` did nothing on WooCommerce and PrestaShop.** Their vhosts passed no `PHP_VALUE`, so php ran on the `php.ini` of the package whatever the project set, while the documentation said the keys apply to every web request. Both vhosts now pass them like the other platforms. `TestPhpLimitsReachEveryPlatformVhost` fails against the old templates
- **nginx stopped waiting for php before php was allowed to stop.** `fastcgi_read_timeout` was a literal per vhost — 18000 seconds on most, 600 on Magento's `/setup`, 300 on WooCommerce, 30 on PrestaShop — so raising `max_execution_time` above it answered 504 while the script was still running. It now follows `php/ini/max_execution_time` in every php vhost, and `0`, which php reads as no limit, waits a day instead of rendering `0s`; a value that is not whole seconds fails the render and names the setting. With the defaults, Magento, Shopware, Sylius and custom projects render unchanged; Magento's `/setup` waits 18000 seconds instead of 600, WooCommerce and PrestaShop wait 18000 instead of 300 and 30 and get `memory_limit` 756M. Through the shared proxy every request still ends at `proxy/timeout/read` (300 seconds by default). `TestPhpLimitsReachTheVhost`, `TestUnlimitedExecutionTimeIsNotAZeroWait` and `TestPhpWaitFollowsMaxExecutionTime` fail against the old templates or with the zero branch removed

**v4.3.3**

Added:
- **Global npm packages are settings: `nodejs/npm/default` and `nodejs/npm/extra`.** `grunt-cli` was installed into every image that has node — the node container, node embedded in the application image, the claude container — whether or not the project builds anything with grunt. `default` is that list and renders the same line as before; emptying it installs none. `extra` is installed after it, all at once and then one by one, so a name the registry does not have is reported in the build output rather than stopping the build halfway on a server. yarn stays behind `nodejs/yarn/enabled`. `TestNpmGlobalPackagesAreSettings` fails against the old templates in all four places, the nodejs language image included
- `varnish/size` — the cache storage, `VARNISH_SIZE`, was `1G` in the template
- `shopware/messenger/memory_limit`, `shopware/messenger/time_limit`, `sylius/messenger/memory_limit`, `sylius/messenger/time_limit` — the consumer's `--memory-limit` and `--time-limit`, which were literals in the compose snippets (`512M`/`3600` and `256M`/`3600`). `TestVarnishSizeIsASetting` and `TestMessengerLimitsAreSettings` fail against the old templates

Every default is the literal it replaces: all existing golden fixtures render byte for byte as before, so nothing rebuilds on upgrade.

Docs:
- `proxy/timeout/connect`, `proxy/timeout/send` and `proxy/timeout/read` are in the table of proxy settings. They existed and were documented nowhere, and `proxy/timeout/read` (300 seconds) is the longest a request through the proxy can wait, whatever `php/ini/max_execution_time` and the project's vhost allow

**v4.3.2**

Fixed:
- **A copied vhost asking for `php/limits/max_execution_time_web` rendered `max_execution_time=` with no value.** 4.3.1 folded `/setup`'s own limit into `php/ini/max_execution_time` and dropped the old key outright, while a production store's own copy of the Magento vhost under `.madock/docker/` still read it — found by the unknown-settings warning on the store's first rebuild after the upgrade. Templates that ask for the old name now get `max_execution_time`. A value stored under the old key is still not read: it was set for `/setup` alone, and read as `max_execution_time` it would become the limit of every request — 60 seconds for the wizard turning into 60 seconds for the store. The deprecation ledger can now say that (`TemplateOnly`). `TestACopiedVhostAskingForTheOldSetupKeyGetsMaxExecutionTime` fails without the entry; `TestAValueUnderTheOldSetupKeyDoesNotBecomeTheStoreLimit` fails when the entry is not template-only

**v4.3.1**

Upgrading:
- **`php/limits/max_execution_time_web` is no longer read.** Magento's `/setup` now gets `php/ini/max_execution_time` — 18000 seconds by default instead of 600. A project that set the old key for the wizard sets `php/ini/max_execution_time`, which applies to every location
- `php/limits/memory` and `php/limits/max_execution_time` are `php/ini/memory_limit` and `php/ini/max_execution_time`; the old names are still read until 5.0.0, and `config:set` points to the new ones

Added:
- **A project can say which madock it needs: `madock/min_version` in `.madock/config.xml`.** That file and every template under `.madock/docker/` are committed and read by every developer on the project, and they do not all run the same madock. A newer madock reads old names, so an older file is never the problem; a newer one is, and the older binary cannot be taught after the fact. From this version on, a madock older than the project's `min_version` refuses every project command and names the version to update to; global commands such as `version` still run. madock never writes the key or creates the file for it, and `config:set` refuses it. An extension registers its own key with `configs.RegisterVersionRequirement`. `TestAProjectNeedingANewerMadockIsRefused` runs `status` against a project needing 99.0.0 and fails when the check is taken out of the dispatcher
- **A project's own template that reads a setting this madock does not have is named on every render.** An absent setting renders as empty — it has to, because madock's shared snippets ask about services a platform has never heard of — so a template written for a newer madock, or one using a name madock retired, produced something wrong without a word. Measured on one developer machine on 2026-10-08: three of eight projects with their own templates read `nginx/port/project` and `nginx/port/project_ssl`, the port arithmetic madock dropped years ago, and published `":80"` and `":443"` with no host port. A warning and not a refusal: those projects start today, and a refusal would stop them, as it would a project whose templates ask for a setting an extension adds while someone runs it with madock alone. `TestAProjectTemplateReadingAnUnknownSettingIsNamed` fails when the check is removed from the render; the unit test covers old-syntax files, the host list, `worker/programs/<name>` blocks and renamed keys, none of which may be reported
- The pre-3.10 template syntax, still converted at render time for a project's own copies, is in the deprecation ledger, to be removed in 5.0.0

- **A ledger of what is kept only for the past — `src/helper/deprecation`.** The rule, decided on 2026-10-08: compatibility code lives until the next major release and goes in it. Each shim is an entry with what it keeps, where its code is, the release it came in and the major that removes it, and `TestNothingOutlivesItsMajor` fails the build of that major and names the file to delete. The first entry is the rename below, removed in 5.0.0; the rename map is read from the ledger, so the pair is written down once. Setting an entry's major to the current one fails the test

- **The packages of an image are settings.** `php/packages/default` and `php/extensions/default` are the two lists the php image installs, `app/packages/default` the list of the ubuntu-based application image (`none`, `python`, `ruby`); each defaults to exactly what the template wrote, so a project that sets nothing renders the same Dockerfile byte for byte — every existing golden fixture is unchanged, and nothing rebuilds. `php/packages/extra`, `php/extensions/extra`, `app/packages/extra` and `nodejs/packages/extra` add to an image as its **last** layers, after everything projects share, so the heavy layers stay one copy on the machine whatever a project adds. A name the package index lacks is reported in the build output and skipped rather than stopping the build. The index those layers fetch is left in place: the first version removed it, and the e2e test failed on `Package cron is not available` — the cron step installs without fetching its own index, from the one a previous layer left. Nothing in a default list is enforced: `docs/image_packages.md` names what madock and extensions built on it rely on and what stops working without each, checked against the code. A project that sets its own `default` stops receiving names madock adds later — the setting holds its list whole — which is why adding a tool is `extra`. `TestExtraPackagesReachTheImage` asks the running container for a package and an extension added this way, beside a name that does not exist; `TestAptLinesKeepsTheHandWrittenShape` and the golden fixtures fail when the rendered list moves by a byte

Changed:
- **`memory_limit` and `max_execution_time` are `php/ini/memory_limit` and `php/ini/max_execution_time`**, beside the other `php.ini` directives, not `php/limits/memory` and `php/limits/max_execution_time`. They are `php.ini` directives — that the vhost hands them to php-fpm per request as `PHP_VALUE` is how they arrive, not what they are — and anyone who knows them looks under `php/ini/`. **The old names keep working until 5.0.0, and nothing on disk is rewritten for them**: every config layer is read through a rename map before the layers merge, and a template a project copied under `.madock/docker/` that still says `.php.limits.max_execution_time` renders the current value. There is deliberately no migration: a project's `.madock/config.xml` is committed and shared, and rewriting it on the machine of whoever upgraded first hands a name the other developers' older madock does not know to everyone who pulls. `config:set` refuses an old name and names the new one. `TestTheOldLimitNamesStillReachTheVhost` and `TestACopiedVhostUnderTheOldNameStillRenders` fail when the rename map or the mirror for templates is switched off
- **Magento's `/setup` reads `php/ini/max_execution_time` like every other location.** It had a key of its own, `php/limits/max_execution_time_web` (600, Magento's `nginx.conf.sample` value) — one more name for the same directive, on one platform, for a page Magento 2.4 barely serves, and a value set for the store never reached it. The key is removed, not renamed

Docs:
- **How to set the limits, `php.ini` values, service memory and proxy settings that became keys in 4.3.0** — `docs/config.md`, "Limits, php.ini, memory and the proxy": every key with its default, which command applies it, why a `proxy/` key needs `--global`, and the three limits an upload has to pass. Asked for by a user the day 4.3.0 was announced: the release named the settings and said nowhere how to use them

**v4.3.0**

Upgrading:
- **Every project rebuilds its php image once**, at its next `start` or `rebuild`: the timezone moved out of the first layer (below), so the rendered Dockerfile differs from the one the image was built from. Expect one longer start per project; nothing has to be done by hand
- **The first `start` of a project after upgrading from 4.2.0 recreates its whole stack once.** Since 4.2.20 `start` applies a change to the services it belongs to, from a per-service record of what each container was created from; a project started only by older versions has no such record yet, and without it nothing can be told apart, so everything is recreated and the record written. Measured on a demo server on 2026-10-07: 6 m 32 s for one project. Every later change is applied service by service — a php Dockerfile change on a production store took 12 s with every other container left running

Changed:
- **The timezone is set after the packages, not before them.** It opened the first RUN of the php header (and of `php_without_xdebug`, `header-ubuntu` and the golang header), and a layer's cache key is its whole command — so two projects on one machine with different timezones shared nothing past the ubuntu base, and kept two full copies of the PHP toolchain for one symlink. On an e2e VM two php images of one version and one timezone shared 1.615 GB of about 1.9 GB; that is the share a second timezone discarded. The setting is now its own RUN after the toolchain (`snippets/dockerfile/common/timezone`), with the same end state: tzdata comes in as a php-fpm dependency and is overwritten the way it would have read it. **The rendered Dockerfile changes, so every project rebuilds its php image once, at its next `start` or `rebuild`.** `TestPhpImagesOfDifferentTimezonesShareTheToolchain` builds two projects that differ only in the timezone and counts the layers their images share
- **pecl's and npm's caches are removed in the layer that made them.** The footer cleared `/tmp` in a later layer, which hides the files and frees nothing; `/tmp/pear` after the mcrypt and xdebug installs, and npm's cache after `grunt-cli` and `yarn`, now go in the same RUN

Tests:
- **The two php setups in the e2e suite get fifteen minutes, not five.** The nightly of 2026-09-21 failed `TestPhpMemoryLimitReachesTheRunningInterpreter` on `context deadline exceeded` while the php image was still building: the second of its twenty-three apt steps took 182.6 s on its own — one fetch at 13.4 kB/s from the Ubuntu mirror — and the build completed seconds after the test had given up. The same commit had passed the suite twice that morning. Three other slow setups already ran at twenty minutes; these two measured memory_limit and loaded extensions, not the speed of a mirror

**v4.2.21**

Fixed:
- **`rebuild --changed` could skip a change the per-service record had not seen.** "Nothing changed" was answered from the record alone; when the whole-stack fingerprint disagreed — a generated file moved that no service is recorded as mounting or building from — the two cannot be told apart from "the record missed something", and only one of those is safe to skip. It now rebuilds the whole stack in that case, and says why. A project with no record at all — the first run after 4.2.20, or a cleared cache — is named as such and rebuilt once, instead of being described as a change that is not one service's own
- **Two ways a mounted or copied file could drop out of the record without a word**, found by reading the code again rather than by a failure: a bind source written relative to the compose file matched nothing under `ctx/` and was skipped, and a `COPY scripts/*.sh` was hashed as a literal path that does not exist. Relative sources resolve against the runtime directory; COPY and ADD sources are globbed. Both hold a test that was red before the fix

**v4.2.20**

Changed:
- **A change to the stack touches only the services it belongs to.** `start` used to know one thing — whether the rendered stack differed from what the containers were created from — and recreated everything when it did. It now keeps that record per service, in two halves: the service's definition (its compose block, Dockerfile and what the Dockerfile copies in) and the generated files mounted into it. A vhost or `vhost.d/` change is `nginx -t` and `nginx -s reload`, no container restarted; a `my.cnf` change restarts the database and nothing else; a php Dockerfile recreates php alone, and nginx reloads afterwards because it resolves upstreams when it loads its configuration and would otherwise hold the old address; a service added is created. A service removed, a network, a named volume, or no record from before still recreates the whole stack, as before. The record is read off `docker compose config`, so an extension's transformer counts. Measured on the sandbox: a `vhost.d/` snippet → "nginx (files)", reload, 200 through the proxy, the database's `ready for connections` count unchanged; `redis/enabled=true` → one container created, nothing else recreated. Why: on 2026-09-21 a production store's deploy carried one change, the nginx vhost, and paid a MariaDB and OpenSearch restart for it — five `SQLSTATE[HY000] [2002] Connection refused` in the application log and a 500 to a live visitor, about a minute without a database for a file nginx reloads in place
- **A vhost that does not parse no longer takes nginx down.** The reload is preceded by `nginx -t`; a failing test is printed with nginx's own words, the old configuration keeps serving, and `start` says to rebuild

Added:
- **`madock rebuild --changed`** — the table above as a command: apply what changed and leave every other container running; nothing changed says so and stops; a change that is not one service's own hands over to the full rebuild. Nothing is stopped before the stack is rendered, so a template that fails to render fails with the environment still up. This is what the deployer now runs after a release

**v4.2.19**

Fixed:
- **A Shopware install without a search engine ended in `exit status 1` after completing.** `setup --search-engine=none` wrote `.env`, ran `system:install`, and the store answered — then the chain's last link, `bin/console es:index`, refused with `[ERROR] Elasticsearch indexing is disabled` and madock declared the finished install failed. The `SHOPWARE_ES_*` block was conditional on an engine being chosen; the indexing command was not. Measured 2026-09-21 on 6.7.14.1: `bin/console --version` answering, `plugin:list` answering, exit 1. `es:index` now runs only when Elasticsearch or OpenSearch is enabled, and the chain is built by a function a unit test can read — proved by making the index unconditional again and watching the test go red

Added:
- **A project can add to its nginx vhost without copying it.** Every `*.conf` in `.madock/docker/nginx/vhost.d/` (or `projects/<name>/docker/nginx/vhost.d/` for one machine) is rendered with the template syntax and included inside the server block of every platform's vhost, before the platform's own rules. Until now one extra `location` meant copying the whole vhost into `.madock/docker/` — 288 lines for Magento — and the copy stopped receiving the template's fixes: measured on a live store, whose copy had drifted on the dot-file regex and on the limits that come from the configuration. `conf.d` could not take the snippet, since it is included at http level and a location needs server scope. The include comes first so a project's regex location wins over the template's; a directive the template already sets cannot be repeated and stays in the configuration. A snippet removed from the project leaves nginx on the next start — the rendered directory is cleared before each render, and a test holds that, proved by disabling the clearing

**v4.2.18**

Fixed:
- **`madock info` on Magento dropped modules and buried the rest under composer warnings.** The module list was built by taking the `name` out of each `vendor/<pkg>/composer.json` and looking for it in the root `composer.json` and the lock; a package whose upstream had renamed itself (the lock says one name, the vendored file another) matched neither and was skipped without a word. Measured on a large B2B store: 136 third-party modules in `app/etc/config.php`, 135 printed. Modules are now matched to their package by path through `vendor/composer/installed.json`, which is also where the installed version comes from — three modules that used to print `"no version"` now have one
- The latest version was fetched with one `composer show --all` per module, and composer's stderr went straight to the terminal: a repository with an expired subscription printed its two-line warning 135 times, once between every pair of rows, and the run took three and a half minutes. It is one `composer outdated --all` for the whole tree now — 30 seconds on the same project — with stderr discarded. A package whose repository refused to answer shows `-` for its latest version instead of repeating the installed one as if it were current, and a composer that could not answer at all is reported as a warning rather than silently faked

- **A ciphertext was printed as the password.** A project whose secrets an extension had enciphered, read by madock — which has no key — showed `password: ENC:Rv8N5Zv…` in green, as the thing to paste into a client; under the extension with a key that did not fit it read `set (44)`, the ciphertext's length. `info` and `db:info` now say `encrypted; cannot be read on this machine`, and madock warns once per run, on stderr, that the project was configured by an extension and how to store the value in plain text. The existing warning about a key that does not fit moved to stderr as well: both are raised while the config is read, before a command that may be answering in JSON has printed anything

Added:
- **`madock info --format=text|json|md|xml`.** Every section — project, hosts, database, services, scopes, and the platform's own — goes through one report model and one set of renderers, so all four formats carry the same data; `--json` is `--format=json`. An unknown format is refused before any container is asked anything. Platform handlers now return report blocks instead of printing, which is what made the platform half renderable at all

**v4.2.17**

Fixed:
- **A database recreated while it was still initialising was left half-made — the "MariaDB directory already full on a fresh project" that could never be reproduced.** The image initialises its data directory on the first start: a temporary server, the account SQL, a stop, a real start. `setup` starts the containers and that sequence begins; a `rebuild`, a `stop` or a `start` after `config:set` within the next ten seconds took the container down in the middle of it. The directory then had the `mysql` schema — so the next start skipped initialisation — and whichever accounts the script had reached: root@localhost with a password, no root@'%', and every `db:execute` answering `ERROR 1130 (HY000): Host '…' is not allowed to connect` for as long as the volume lived. It did not reproduce on a developer machine because there the initialisation finishes before anyone types the next command; CI and a person on a new server are slower. Reproduced on purpose in a VM — setup, then rebuild at once — and it fails every time without the fix. madock now waits for the entrypoint's own "init process done" before stopping or recreating a database container, three minutes at most, and says so while it waits

**v4.2.16**

Fixed:
- **Grafana was given a Redis datasource on projects that run no Redis.** `redis/enabled` defaults to false, and the datasource, its dashboard and two Redis plugins were provisioned regardless. Measured on a Magento project: the datasource's health endpoint answered `400 Bad Request` against `redis://redisdb:6379`, a host nothing renders, next to a dashboard of empty panels — which reads as a broken installation rather than as a service nobody switched on. The RabbitMQ dashboard is now gated the same way. Loki, Prometheus and the MySQL parts are untouched and were verified as working in the same run: both datasources answer "successfully connected" and the `dbexporter:9104` target is up
- **Grafana plugins were installed without versions, and one was silently downgraded.** `redis-app` installs its own copy of `redis-datasource`, so a single container start downloaded 2.2.0 and then wrote 2.1.1 over it — visible only in the container's log. Plugins are now pinned

Added:
- **`grafana/logs/paths` — promtail watches what the configuration says.** It held four fixed jobs, all of them Magento's own log files, and the only directory it could see was the application's `var/log`; a project that is not Magento collected nothing at all while Loki looked healthy — measured in a VM, `label/job/values` came back empty on a freshly started project with monitoring on. Each key becomes a Loki `job` label, so a path of one's own is a key. `all` keeps its name because the shipped dashboard queries `{job="all"}`, and a new `web` entry points into the volume an extension mounts there — harmless without it, since promtail simply watches a path where no file appears
- `grafana/plugins` and `grafana/redis_plugins` — the plugin list is a setting rather than a constant, so a plugin can be added, pinned or moved without a new madock. The redis pair is installed only where redis runs

**v4.2.15**

Changed:
- **A model no longer reaches into a helper.** `model/versions/magento2` read `composer.json` through `helper/paths`, while `helper/preset` and `helper/setup/tools` import that same model — a layer looking both ways. Go refuses only real cycles, so nothing ever complained, which is why it survived. The path now comes from a replaceable `magento2.ComposerJSON`, defaulting to `MADOCK_RUN_DIR` or the working directory; the answer is the same and a test in `helper/paths` holds the two spellings together, so the duplicated environment name cannot drift
- **The layers are written down and checked.** `.go-arch-lint.yml` declares fourteen components and what each may import, so the next inversion is caught where it is introduced rather than years later. Two of its optional linters stay off on purpose and the file says why: the deep scan reads our registry callbacks backwards, and the vendor rule belongs to a codebase that has vendor rules to enforce

**v4.2.14**

Changed:
- **Log persistence removed from this repository.** The volume, the fragment that carries the nginx directives, the shared proxy's own log, `logs:rotate` and `logs --file` are gone from here. Half of the feature could not work in madock anyway: rotation runs on `start`, and a server starts a project once and leaves it running for months, so the only thing that keeps those files bounded is a scheduled run — and madock does not schedule. Nothing was ever published with it: every version that carried it was tagged `-norelease`
- **The slow query log stays, and is repaired.** It pointed at a directory that only existed when something mounted one, which is a database that does not start; it now writes into `/var/lib/mysql`, which is already the `dbdata` volume, so it survives a rebuild on its own and needs nothing else. `log_error` stays on stderr, where `madock logs -s db` reads it

Added:
- **Two extension points**, so an extension that owns the feature can reach what it needs. `project.RegisterCtxFile` adds a generated file to a project's `ctx/` — and removes one it says should not exist, because the mount using it is conditional on the same setting. The shared proxy's compose file now passes through `dockertransform.ApplyComposeTransform` under its own name, which was the one generated file nothing could reach
- `madock logs --file` remains as a flag and says that persisted files are read by an extension, rather than being accepted and doing nothing

**v4.2.13**

Fixed:
- **The shared proxy's log was never rotated.** Rotation walked the project's own services, and the proxy is not one of them — it lives in its own compose project, one per machine, with a volume of its own. It is also the container that sees every request on the machine, so its access log is the one that grows fastest. Found by asking where the rotation actually ran rather than by trusting the list it walked

Changed:
- **The rotation defaults are smaller**: `logs/persist/max_size` 20M and `logs/persist/keep` 5, from 50M and 7. The old pair allowed roughly 800 MB per project in the worst case — four files, each with seven rotated copies — which is a great deal on a laptop and buys nothing an incident review needs

**v4.2.12**

Fixed:
- **The log directives were in the vhost, and a project may replace the vhost.** They now live in `ctx/madock-logs.conf`, mounted into `conf.d`, which nginx includes inside the http block — so they cover every server block a project has, including one it ships itself in `.madock/docker/`. Measured on a Magento project that carries its own `nginx/conf/default.conf`: the volume was mounted, the database wrote its slow log, and nginx wrote nothing at all. A server block that sets its own `access_log` still wins for that server, which is correct
- **The shared proxy had no persisted log at all**, and on a machine whose projects run without a web server of their own — every Node application behind it — that container holds the only HTTP record there is. It now writes `proxy-access.log` and `proxy-error.log` into a volume of its own, while keeping the stream `proxy:logs` reads

**v4.2.11**

Fixed:
- **nginx could exit 1 at start when xdebug is on**, with `[emerg] host not found in upstream "php_without_xdebug:9000"`. nginx resolves upstream hostnames when it loads its configuration rather than on the first request, so a PHP container that is not yet in docker's DNS does not make nginx slow — it makes it dead, and it stays dead because the restart policy is `no`. The vhost has named that second container as an upstream all along; the compose file did not wait for it. Reported as issue #150 with the compose output showing nginx up at 0.2s and `php_without_xdebug` at 0.8s
- The dependency is rendered only where that container exists: compose refuses a whole file over a dependency on an undefined service, which would take down every project running without xdebug — that is, most of them. Both halves are pinned by tests

**v4.2.10**

Fixed:
- **The optional PHP extensions reported success and installed nothing.** Each line in that block ran `apt-get install … || true` in its own layer, while the `apt-get update` belonged to the layer above — so on a cached build they ran against whatever index that layer had left behind, and `|| true` swallowed the result. Measured on the Magento stand: a full rebuild exited 0, every service came up, and `php -r extension_loaded('ldap')` printed 0 with nothing in `mods-available` and no dpkg entry. The same hole covered `opcache`, `xmlrpc` and `memcached` — opcache above all, since without it every request recompiles and nothing says so
- Each optional install now refreshes the index first, `ldap` verifies itself with `php -m` immediately afterwards, and the fallback is `|| echo "madock: <package> is not available in this index"` rather than `|| true`. A package this image could not get is said out loud where somebody would see it
- **An end-to-end test asks the running container, not the Dockerfile.** The rendered line was correct throughout — reading it was how the hole stayed open — so the test starts a PHP project and reads `php -m`, matching whole lines so a substring cannot report a hole as filled

**v4.2.9**

Added:
- **The persisted logs are rotated**, so the files 4.2.8 started keeping cannot fill a disk. Copy-and-truncate rather than rename-and-signal: the writer is in another container and madock is not its parent, so there is no way to tell nginx or mysqld to reopen a file. Copying the contents aside and truncating in place leaves their file descriptors pointing at the same inode, which is the standard answer for containers — the cost is the window between the copy and the truncate, and the sizes are large enough that it is rare
- **`madock logs:rotate`**, because rotation on start alone is rotation that never happens: a server starts a project once and leaves it running for months. `start` still rotates, which covers a laptop; a cron entry or a person covers the rest
- **`madock logs --file`** reads the persisted files instead of the container's stream, with `--tail` for how much. The stream holds what happened since the container was created, so after a rebuild it is empty of everything worth having — which is exactly the state a production machine was in during an intrusion review
- `logs/persist/keep` and `logs/persist/max_size` are read here; a size neither this code nor a person can read stops the rotation with a warning rather than inventing a threshold, because a guessed default means "rotate later than you asked" and is found as a full disk

**v4.2.8**

Added:
- **`php-ldap` in the PHP image.** No madock image carried `ext-ldap` — measured across the whole `docker/` tree on 2026-09-09 — so an application that authenticates against a directory had nowhere to be tested at all. It is installed beside `opcache` and `xmlrpc` rather than in the main list, so a PHP version whose package is missing cannot abort the whole image; ondrej publishes it for 8.3, 8.4 and 8.5 on both amd64 and arm64, checked against the PPA index rather than assumed
- **Logs that a rebuild cannot take away.** Docker keeps a container's stdout inside the container's own directory, so `rebuild` deletes it. Measured on a production machine during an intrusion review on 2026-09-09: three deploys recreated the containers, and the HTTP records for the minute being investigated were gone from disk and from `madock logs`. nginx and the database now write files into a named volume, mounted as `/var/log/madock`, which survives `rebuild` exactly as the database's own volume does and goes away with `project:remove`
- nginx writes to the file **and** to the stream, because they answer different questions: `madock logs` reads what is happening now, the file holds what happened last week. The database is the exception — MariaDB writes its error log to a file or to stderr, not both — and that trade is taken deliberately, since the stream is the copy that disappears
- **A slow query log, for the first time.** `log_error`, `general_log` and `log_slow_query` were all commented out in the shipped `my.cnf`, so no madock project has ever recorded a slow query anywhere. It is not disabled now, it was never configured: `long_query_time` is 2 seconds
- A named volume and not a directory under `aruntime`, the second answer to the same question: a bind mount put root-owned files into the project's runtime directory, and `project:remove` runs as the person rather than as root — so the project could not be deleted at all. CI found that as a database refusing to start, because the leftover volume of the undeleted project still carried the old root password
- `log_error` is deliberately left on stderr. MariaDB writes it to a file or to the stream, never both, and the stream is what `madock logs -s db` reads — taking it away to gain a file of startup notes is a bad trade, and a test now asserts the setting is absent
- `logs/persist/enabled` turns the whole thing off, and off means no mount and no directives. `logs/persist/keep` and `logs/persist/max_size` are read by the rotation that follows this change

**v4.2.7**

Added:
- **A seam in the layering of configuration** — `configs.RegisterLayerExtension`. The layers fill each other's gaps, so the `.madock/config.xml` committed beside the source wins every key it declares and no layer can take one away. That is felt only where the committed file **arrives by a deploy**, on a machine the project was not written for — a demo server inheriting the production hostnames — and deploying is an extension's, so the answer is too: this repository says where a layer may be adjusted and nothing about what the adjustment is. Same arrangement as `nginx.RegisterPreambleExtension`
- Nothing here registers an extension, so the layers merge exactly as they did before, and a test pins that. The installation-wide layer is handed over as a **copy**: the real one is cached for the process and shared by every project read in it, so a removal made for one project would otherwise follow the next
- `config:unset --machine` and `config:list --origin` are the flags that reach it. Without an extension they say so rather than accepting the flag and doing nothing

**v4.2.6**

Added:
- **The search engine's memory is a setting** — `search/opensearch/memory_limit`, `search/opensearch/heap`, and the same pair for `elasticsearch`, each defaulting to the number already in force (`2512m` for both, `1g` of heap for OpenSearch and `800m` for Elasticsearch — see below for why those differ), so a machine that sets nothing runs what it was running. Measured on a live store: java held 1650 MB of RSS against 12.4 MB of indices and 21 products, on a 5.8 GB machine, and every project paid the same regardless of catalogue size
- Two keys rather than one, because the container limit and the JVM heap cannot be derived from each other: the heap has to leave room for lucene's off-heap memory, and a limit below the heap makes the kernel kill the container instead of java throwing. Changing either used to mean copying the compose snippet into the project's `.madock/docker/`, which is a copy that drifts from the shipped one in silence — and one such copy already existed on a production machine

Fixed:
- **OpenSearch never read the heap the snippet set.** The variable was `ES_JAVA_OPTS`, which is Elasticsearch's name; OpenSearch reads `OPENSEARCH_JAVA_OPTS` and ignored it, so every OpenSearch container has run the image's own `-Xms1g -Xmx1g` while the compose file said 800m. Asked of a running node rather than assumed: `heap_max_in_bytes` 1073741824 against a snippet claiming 800m. The `elasticsearch` snippet is correct as it stands — that engine's variable really is `ES_JAVA_OPTS`
- The shipped OpenSearch heap is therefore `1g`, the value that has actually been in force, not the 800m the file used to claim. A machine that sets nothing keeps the heap it was running; making the old text true instead would have quietly cut every OpenSearch node by 224 MB
- **A heap that does not fit its container limit is refused at render time.** Measured on the same machine: the limit was lowered to 768m under the image's 1 GB heap, the container was killed during startup, `setup:upgrade` failed in the deploy that followed, and the only visible sign was the service missing from `madock status` — nothing anywhere named memory. A value neither this check nor a person can read is left to docker, deliberately


**v4.2.5**

Added:
- **`config:set --global`, and it exists because its absence was a silent no-op.** Everything under `proxy/` is read from the installation's own config — the shared proxy is one per machine — while `config:set` only ever wrote the project. So `config:set -n proxy/worker/processes -v 3` was accepted, written, visible in `config:list`, and changed nothing. `config:unset` had `--global` all along; this is the other half. Found by the end-to-end test for the new settings, not by reading the code
- **Five things that were literals in the code are settings now**, each with the value it had compiled in, so a machine that sets nothing renders what it rendered before — proved by the golden fixtures, which did not move
- `proxy/worker/*` and `proxy/server_names_hash/*`. The second is the one with teeth: nginx **refuses to start** when a hostname does not fit `server_names_hash_bucket_size`, and the shared proxy is one per machine, so that refusal takes every project down together. Raising it used to mean editing Go and rebuilding the binary
- `proxy/ssl/protocols` and `proxy/ssl/ciphers`. The demand to narrow TLS arrives from outside — an audit, a payment provider, a customer's security review — and used to need a new binary on every machine
- `php/limits/memory`, `php/limits/max_execution_time`, `php/limits/max_execution_time_web`. Three copies of one number lived inside the platform vhosts, and a project could not change them without copying a 240-line vhost into `.madock/docker/` and letting it drift. An import or a reindex through the web is what runs into them, and what that looks like is a 500 with nothing in the nginx log
- `php/ini/*` — `post_max_size`, `upload_max_filesize`, `max_input_vars`, `session_cookie_lifetime`. The four that get changed first, and editing them inside a running container does not survive the next rebuild
- `nginx/max_body_size` for the project's own vhost, named to match `proxy/max_body_size` in the shared proxy. Two limits sit in the path and the smaller one wins: the vhost promised 2G while the proxy stopped the request at 128M, and an upload that dies between them says nothing useful

Fixed:
- **The TLS options are written on every generation instead of beside the certificate.** `options-ssl-nginx.conf` is what every server block includes, and it was written inside the certificate generation — which does nothing when the certificate still covers the current hosts. Changing `proxy/ssl/protocols` and starting therefore left the old file in place: measured in the VM, a proxy limited to TLSv1.3 completed a TLS 1.2 handshake. The generated text was right and unread

Changed:
- Platform vhosts that deliberately carry a smaller limit keep it — PrestaShop's 16M and WooCommerce's 64M are not the common 2G and were left alone

**v4.2.4**

Added:
- **A host can name the website code it is served as — `nginx/hosts/<key>/code`.** The key has always been the code, and on Magento that is not a naming convention: it is handed to the application as `MAGE_RUN_CODE` through the vhost's `map $http_host $MAGE_RUN_CODE`. So a host added under `www` asked Magento for a website called "www" and got `NoSuchEntityException` — measured on a live store, where every request to the www host answered 500 from 2026-09-06
- **Removing such a host is worse than leaving it**, which is why a code and not a deletion. `server_name` is built from the same list, so the name would fall out of the project's block and land on the shared proxy's default — answered with another project's certificate
- Absent, the code is still the key. Nothing written by an earlier version changes meaning

Fixed:
- **A key under `hosts/` that is not a name is no longer read as a host.** The loop accepted anything below `hosts/`, which was harmless while `name` was the only leaf and would have turned each new `code` into a phantom host — named after the code, coded after the host, and put into `server_name`

**v4.2.3**

Changed:
- **The CDN client-address support added in 4.2.2 is gone from this repository, and 4.2.2 is withdrawn.** It is no longer part of madock, and keeping a copy here would have meant two implementations of one trust boundary. The release page for 4.2.2 has been removed; nothing that reached a machine is lost, because the feature ships again as an extension
- **What is left here is a seam, not a stub.** `nginx.RegisterPreambleExtension` lets an extension render text at the top of the http block, above the rate-limit and connection zones and above the log format. Position is why it is a seam at all: the realip module runs at the post-read phase, so its directives have to be in the file before those zones — a hook that edited the finished file would have to find that spot again and would be one regeneration away from losing it
- madock itself registers no extension, so the generated proxy configuration is byte for byte what it was before 4.2.2

**v4.2.2**

Added:
- **The shared proxy can take the client address from a CDN header** — `proxy/real_ip/enabled`, off by default, with `trusted` (the word `cloudflare`, or literal addresses and CIDRs), `header` (default `CF-Connecting-IP`) and `recursive`. Both per-client protections the proxy has are keyed on `$binary_remote_addr` — the rate limit zone and the connection limit zone — and so is the access log, so putting a CDN in front without this makes every visitor in the world look like one of a few dozen edge addresses: the rate limit throttles everyone together instead of anybody in particular, and the log stops answering which address did something
- Off by default because it is the trust boundary, not a preference: on a directly reachable machine a trusted header lets the client choose the address the limiter counts. It is safe only once the origin refuses traffic that did not come through the CDN
- A `trusted` entry that is not an address or CIDR is dropped and said so in the generated file. nginx refuses to start on a bad `set_real_ip_from`, and the shared proxy is one per machine — a typo in one project's config would otherwise take every project down at once. Enabled with nothing usable left, it trusts nobody and says that too, rather than reading as working
- Cloudflare's ranges are shipped rather than fetched (`src/helper/configs/aruntime/nginx/realip.go`, taken from cloudflare.com/ips-v4 and ips-v6 on 2026-09-08): a proxy that asks a vendor at start is a proxy that does not start when the vendor is down

**v4.2.1**

Fixed:
- **A release number we do not publish is now refused before anything is built.** v4.2.0 was v4.1.25 first: a number taken from the internal `-norelease` line, published, and withdrawn. Nothing objected at any point — the tag was accepted, the workflow built it, the page went up. Two rules now stand in the way: a published tag is single-digit in every segment, which is what every release since 3.8.0 has been, and the tag must equal `const Version`, so nobody meets a `madock version` that appears on no release page
- The check runs in the release workflow, before the build, and in the pre-push hook, before the tag leaves the machine — a pushed tag is withdrawn rather than corrected. Internal `-norelease` tags are skipped by both

**v4.2.0**

This is the release the 4.1.x entries below were building towards. Those numbers were `-norelease` tags — versions cut for a layer built on madock to import, never published — and this is the first public release since v4.0.0.

Released:
- **The composer installer is fetched over TLS** (4.1.24). Every php image build read it over plain HTTP and piped it straight into php, so anyone on the path to getcomposer.org chose what ran as root inside the container being built
- **A project can keep its own composer home** (4.1.22) — `php/composer/shared_home` and `php/composer/shared_cache`, both `true` by default, so nothing changes for anyone who does not ask. The shared home is why a per-project tool version cannot hold: whatever the last container bootstrap installed is what every project runs
- **A container left over from a removed service is no longer reported as a failed one** (4.1.23). Turning a service off leaves its container behind, labelled; every `start` since then accused a service the project does not have, while `status` did not list it at all
- **Releases carry `SHA256SUMS`, and the macOS binaries are signed and notarised.** The release is published as a draft and finished by `scripts/sign-release.sh` on the machine that holds the Developer ID key. A bare binary is notarised — Gatekeeper resolves the ticket online — and a stapled `.dmg` is shipped alongside for machines with no network

Fixed:
- **Release notes no longer list internal version bumps.** The generator walks from the previous *published* release, so a public page opened with a dozen `Release 4.1.2x` lines: numbers nobody can download, describing steps between two releases nobody saw

Upgrading:
- macOS: the install no longer needs `xattr -dr com.apple.quarantine`. The binaries are notarised; strip nothing

**v4.1.25**

Added:
- **Every release now ships `SHA256SUMS`.** A release page and a copy of it look identical, and until now nothing published let anyone tell one from the other. A checksum answers half of that — "is this the file that was published" — for every platform at once, including the ones that will never carry an Apple signature. The README carries the verification command, with its limit stated: it says nothing about **who** built the binary
- **The macOS binaries are signed and notarised.** The release workflow now stops at a draft, and `scripts/sign-release.sh <tag>` finishes it on the machine that holds the Developer ID key — the key does not travel, so neither does the signing. Signing rewrites a binary, so publishing first and signing later would leave checksums that do not match the files, which reads exactly like a substituted download; as a draft, the release is invisible until every artifact is final
- **Both a signed binary and a stapled disk image**, because they answer different questions. Measured against Apple on 2026-09-02: a bare executable is accepted by notarisation but the ticket cannot be stapled to it (`Error 73`, and a zip is refused outright), so Gatekeeper resolves it online; a signed `.dmg` staples, validates, and `spctl` reports `accepted, source=Notarized Developer ID` — the only form that verifies with no network

**v4.1.24**

Fixed:
- **The php image build fetched the composer installer over plain HTTP and piped it straight into php.** Three branches of the snippet, so every php.Dockerfile madock renders carried it. Anyone able to sit on the path to getcomposer.org — a café network, a compromised resolver, a proxy in a corporate estate — chose what ran as root inside every container built through madock, while the build output looked entirely ordinary. `https://` is the whole fix; the golden fixtures move with the snippet because it is rendered into each of them
- **Not included, deliberately:** composer's documented install also verifies the downloaded installer against a published signature. That is worth having and is a larger change — a second fetch, a second failure mode, and a decision about what a build should do when the signature endpoint is unreachable — so it is a change of its own rather than a rider on a one-word fix
- Templates ship inside the binary and are unpacked by the first run of a newer one, so this reaches a machine when its binary is replaced, not when the fix is released

**v4.1.23**

Fixed:
- **A container left over from a service the project no longer has is no longer reported as a failed one.** Containers are listed by the project's label, and the label outlives the service: turn `nginx/enabled` off on a project with no web surface and its container stays behind, exited, still labelled. Every `start` since then warned `nginx — exited` about a service the project does not have, while `status` — which reads the generated stack — did not list nginx at all. Two commands disagreed about something that does not exist, and the one raising the alarm was the wrong one
- **Leftovers are now named as leftovers**, with the cure (`madock rebuild`) instead of a log to read. A genuinely dead service is reported exactly as before
- **The declared set is asked of the stack generator rather than read out of the generated file.** An override file may add a service, and a service present only there would otherwise be called a leftover — which is the very mistake this catches. When the set cannot be established, nothing is called a leftover and the output is what it was before: a check that cannot tell must not invent a category

**v4.1.22**

Added:
- **A project can keep a composer home of its own — `php/composer/shared_home` and `php/composer/shared_cache`, both `true` by default.** Every project's composer home has always been one shared directory, and that shares two things at once. The download cache is the half worth sharing: 83 MB on the machine this was measured on, fetched once. The global install is the other half, and it means anything put there with `composer global require` from one project's container is the version every other project runs, whatever their own configuration says. `shared_home=false` with `shared_cache=true` gives a project its own tools at its own versions while downloads stay shared
- **What it cost to find.** An extension pins a Deployer version per project and writes it into each project's compose file. Moving one project from `^7` to `^8` on a production host moved all seven: inside a container whose own compose line read `deployer/deployer:^7`, the version reported was 8.0.5. One of those projects carried a deploy recipe that only parses under v7, so its next deploy would have failed with nothing in its own configuration to explain why. Nothing was wrong with the pin — it simply could not hold, because the install it pins is shared

Fixed:
- **The project composer directory is no longer created only to be deleted a line later.** `MakeDirsByPath` made a real directory, and the next few lines removed it and put the symlink in its place. Harmless, and it made the code read as though it were deleting something a user had put there — which is how it was read
- **Replacing a non-empty composer directory now says so.** It is still replaced, since the invariant is that the path is a link to the shared home, but a directory with packages in it is a signal rather than rubbish. Silence there is how "it reinstalled itself again" becomes unexplainable

**v4.1.21**

Fixed:
- **A removal printed `exit status 1` one line above "Project was removed successfully".** That string is the whole of what an `exec.ExitError` carries — no command, no stderr — and it came from reloading the shared proxy, which fails when the proxy is not running. Nothing about the removal had failed: the registry entry, the runtime and the port reservations were gone and the generated configuration on disk was correct. The pair read as a destructive command that half worked, which is the worst thing this particular command can look like. Found while clearing two orphaned entries off a laptop whose proxy was simply down
- **The failure now says which of the two it is.** Proxy not running: the removal succeeded and the configuration applies at the next `proxy:start`, no code quoted. Proxy running and refusing to reload: that is a real fault, so the error text is shown along with `proxy:logs` and `proxy:restart` — the only case where the underlying string is worth anything. `proxy:reload` has had a sentence like this for a while; this path had the bare code

**v4.1.20**

Fixed:
- **A proxy.conf transformer had no way to learn whose blocks it was rewriting, so it asked the working directory.** `proxytransform.Apply` hands over the finished file — every project's server blocks concatenated — and says nothing about the project, while the file is regenerated *on behalf of* a project the caller need not be standing in: during a removal it is regenerated for whichever project is left. Measured on a production installation on 2026-08-31, seven projects and forty service locations, all carrying a single obfuscation suffix, because one project's configuration had been applied to the whole file. The same run minted and persisted configuration for a home directory that was not a project at all, turning it into a registry entry that `project:list` then reported
- **`ApplyProject(projectName, content)` is the answer**: a second chain, run over one project's blocks before they are concatenated, told which project they are. An empty name runs nothing rather than falling back to the current directory — that fallback is the defect, not a safety net. The whole-file chain is unchanged and independent, for transformers that genuinely operate on the assembled file

**v4.1.19**

Fixed:
- **The ban on destructive commands refused the one removal that destroys nothing.** Servers run with `allow_destructive_commands` false, and it covered `project:remove --registry-only` wholesale — so the three entries 4.1.18 taught `project:list` to name, sitting on a production host and pointing into live releases, still could not be removed. The machine that most needs the ban is the machine where such entries accumulate, and the only way out was to turn the ban off on production for the length of the cleanup
- **The exemption is by state, not by flag.** An entry whose source is gone, whose link resolves to nothing, or whose path is inside another registered project owns nothing that could be lost — a port reservation and a block in the shared proxy, both on behalf of something that does not exist. A healthy project is refused as before: its record is its madock configuration, passwords and ports and stack, and nothing recreates it. `no-path` is refused too, being a legacy entry of a project that may well still exist
- **And the exemption cannot destroy data even if an entry turns out to have some**: registry-only removal no longer passes `-v --rmi all`. Containers of that name go and come back from the configuration; volumes and images stay, findable by `prune` and the orphans command

**v4.1.18**

Fixed:
- **`project:remove` said what it would delete, and the sentence was true of neither case.** The directory it deletes is `os.Getwd()`, which keeps whatever symlinks the shell walked through, so on a Deployer layout one line typed two ways destroys two different things — measured on a `releases/N` + `current` fixture: a plain `cd .../current` unlinks `current` and leaves the releases, `cd -P .../current` takes the whole release directory. Both printed the same warning naming `.../current`. The scale of the deletion was a property of the shell, not of the command, and nothing said so. The confirmation now names the path the recursive delete will actually be given, and says when only a symlink goes
- **A registry entry could be registered inside another project, and every check written for a bad entry called it healthy.** The project name is the name of the working directory, so madock run inside a release registers `current`; three such entries were found on one production host — `current`, `current-2` and `current-3`, pointing into three different applications — holding ports and blocks in the shared proxy on behalf of projects that already had entries of their own. `project:list --stale` answered "Every registry entry resolves" about all three, because the path existed. There is a state for it now, `project:list` names the owning project, and `--stale` reports it
- **Removing such an entry was impossible, and the advice for it was dangerous.** `project:remove --name` refuses while the source directory exists and told the caller to `cd` there and run it with `--force` — which for these entries is a live release of somebody else's application, and the command ends with a recursive delete of the working directory. `--registry-only` removes what the installation holds — entry, runtime, proxy block, ports, containers — and cannot reach a source directory at all. The refusal now offers it, and for a nested entry the `cd` advice is not printed
- **The nesting is refused at the moment it would be created.** A directory that resolves inside an already-registered project, or that is itself a symlink, no longer becomes a project: the first has an entry already, and the second records a path that the next deploy repoints while every command that reads it keeps reporting success. Only where a *new* entry would be written — an installation that already carries one keeps working
- **Removing an entry by name no longer chowns the caller's working directory.** The reclaim step that hands root-written files back mounts `os.Getwd()` into a container and runs `chown -R` when the project's own container is gone. That is the project being deleted when the command runs in it, and the caller's unrelated directory when it does not

**v4.1.17**

Changed:
-  says the marker phrase itself rather than pointing at its neighbour. A cross-reference is not what a search finds, and being findable is the whole purpose of the phrase

**v4.1.16**

Changed:
- **Fifteen functions now say they exist to be called from a layer built on madock.** A reachability analysis over this module alone reports 61 unreachable functions, and fifteen of them are what such a layer is built on — the hook registry, the licence gate, the template trees it installs over these, the password generator that replaces this module weak defaults on every server, the guard on destructive commands. Every one is genuinely unreachable from here, because being called from the other side is the point; read without that context they are dead code with tidy comments, and an audit proposed deleting some

**v4.1.15**

Fixed:
- **A node preset defaults, and no longer overrules.** Three lines of the same `if/else` disagreed: the php branch reads `redis/enabled` from the project and says in a comment that it respects an explicit disable, while the node branch replaced whatever the project had asked for, in silence, along with `db/type`. Catalyst and Stencil need neither, so `false` and empty are the right defaults — but a project that wrote something there wrote it on purpose
- It stopped being theoretical when the BigCommerce line was decided: its Core is Node with Prisma and BullMQ, so it needs both a database and Redis, and this branch forbade exactly what that stack requires. The workaround was `platform custom` with the stack spelled out by hand

Changed:
- **A failed TLS handshake in the end-to-end suite now asks the proxy what it was doing.** Two tests assert that handshake and both have failed on a runner with the same sentence — nothing answered on 443 — which is three situations wearing one message. `status` and `proxy:logs` run after the failure, so neither can turn a pass into a failure and neither is an assertion

**v4.1.14**

Fixed:
- **The cron entrypoint reaches the Node image, which is the side that actually failed.** 4.1.13 put it in the php image, and a Shopify or Medusa project has no php container at all — its application runs in the node one, and the production machine that came back from a reboot with no scheduler was running two Node apps. The php test passed throughout, on an image the failure never touched; what found it was setting up a project, installing a job, restarting the container and looking
- Two conditions the node entrypoint imposes and php does not: it runs under `set -e`, so the guard cannot be allowed to end the container, and cron is opt-in per platform there, so `crontab` may be absent from the image entirely

**v4.1.13**

Fixed:
- **Cron did not come back when a container did.** Nothing in an application image starts it — the CMD is php-fpm — so the daemon existed only for as long as the container it was started in, and anything that recreates that container takes it away and **leaves the crontab**: the jobs are there, nothing reads them, nothing fails, every check stays green. Measured on a production host rebooted for a plan change on 2026-08-30: containers up, applications answering, cron down in both projects that had it, carrying billing periods, carrier charges, storage counts and every Shopify sync
- **The image starts cron now, not madock.** Re-arming after `service:restart` was already there and could never cover this: on a host reboot Docker brings the containers back on its own and madock is not running at all
- **The signal is the crontab, not the config.** A config value is baked in when the image is built, so enabling cron and rebooting without a rebuild would produce the same silence again. Jobs in the crontab are true at the moment the container starts, and `cron:disable` removes them, so a project told to stop has none. A Debian crontab is never empty — it ships an explanatory header — so the check is for a line that is neither blank nor a comment, and there is a test for exactly that case
- Failing to start cron never blocks the application: a container that refuses to serve because its scheduler is unhappy is worse than the silence being fixed

Changed:
- **Built on Go 1.27.** Go supports a line until two newer ones exist, so 1.25 stopped receiving fixes on 2026-08-19, the day 1.27 shipped — eleven days before this was noticed, because the check meant to catch it ended its calendar a release early and an empty end-of-life date reads as supported. Nothing needs installing: `GOTOOLCHAIN=auto` fetches what `go.mod` requires and CI reads the same file
- The php image's CMD is exec form. With an entrypoint in place the shell form would have been wrapped in another `/bin/sh`, and the direct exec is what keeps php-fpm as the process that receives signals

**v4.1.12**

Changed:
- **Six more images are named in the config**, which 4.1.11 said were already there and were not. The `grafana` block named one image while its stack is six containers: loki, promtail (in two snippets), prometheus, the mysqld exporter and the rabbitmq exporter lived in their compose files, so a reader checking the config would have concluded grafana was a single image. **Three of them carried no tag at all** — `latest` spelled invisibly, and worse than writing it, because nothing in the file suggests a version was ever decided
- The project's own nginx was a literal `FROM` in its Dockerfile. It is a different container from the shared proxy, whose version moved in 4.1.11, and the two read alike enough that moving one was reported as moving both
- **Pinned at what runs, not at what is newest.** loki and promtail stay on 2.9.10 — 3.x is a major move and belongs in a change that says so — and the three untagged ones are pinned at whatever `latest` resolved to on 2026-08-29, so nothing changes today and the next move becomes a decision

**v4.1.11**

Fixed:
- **`docker compose pull` was asking the registry about images the machine already had.** It asks about every image whether or not it is present, and madock called it on the first start of every installation. Measured in CI on 2026-08-29: the image had just been loaded from a local cache, the log said `Loaded image:`, and compose still reported `Pulling` and then failed on Docker Hub's rate limit
- **Told apart by what the run is for, which is what the 2021 commit that added the pull meant.** Its message says so: "add pulling images from docker hub with rebuild command run". A rebuild does mean go and look for a newer image; creating containers, recreating them after a config change and recovering from a failed `compose start` do not — there the image only has to be present. Rebuild and clone keep the old behaviour, everything else asks only for what is missing
- The flag that makes this possible arrived in compose v2.22.0, and madock declares no minimum compose version anywhere, so the version is asked for rather than assumed. An unknown flag is not a degradation — compose exits non-zero and `madock start` dies — so where the version cannot be read, the old behaviour stands

Changed:
- **The mailpit image is named in the config like every other service** (`proxy/mailpit/repository` and `version`), so it can be raised in one place, per machine or per project, instead of being editable only by changing madock. It was `axllent/mailpit:latest` and is now pinned: the proxy is shared by every project on a machine, and a floating tag means it changes underneath all of them on whatever day upstream publishes

**v4.1.10**

Fixed:
- **The cron check cried wolf on every healthy deploy.** `cron:remove && cron:install && cron:run` exits 1 in the ordinary case on every deploy after the first: `cron:remove` leaves the last block in the crontab whatever it reports, so `cron:install` finds one already there, prints "Crontab has already been generated and saved" and stops the chain. That exit code was read as failure, and "Magento cron setup failed — scheduled jobs may NOT run" went out on deploys where cron was fine. Measured on a live store, release 174: the crontab held exactly one `cron:run` naming that release, `cron` was running by name, a job had completed successfully 23 seconds earlier, and the alarm printed four times in one day
- **The setup is judged by what is installed now, not by how the sequence exited.** The crontab is read back and matched against the base path the project resolves to in the container; a workdir that cannot be resolved says so rather than being rounded to "fine"
- **The two messages are separated, and that is most of the fix.** "The old entry could not be removed" is Magento behaving as it always has and belongs in the log; "cron is not installed" is an outage and belongs on the screen. One text for both is what made the alarm meaningless
- This is the second wrong answer from this probe, in the opposite direction. The first — `service cron status` reporting a daemon that was gone — let production run six hours with nothing scheduled. Crying wolf is the more expensive of the two: it teaches people to look away from the one occasion the check is right

**v4.1.9**

Fixed:
- **A project with `db/enabled=false` was still given a database image.** `MakeDBDockerfile` is called from twelve places and only two of them checked whether the project has a database; with the database off there is no version to render — the platform default supplies the repository and nothing supplies the tag — so the file came out as `FROM mariadb:`, which is not a valid reference and would not build
- It broke nothing, which is why it lasted: compose renders no `db` service for a disabled database, so nothing ever built the file. What it cost was a reader's time. Found on the BigCommerce cluster VM while chasing something else, where two cluster consumers — projects whose database comes from the provider — each carried one, and it reads exactly like a broken image until you establish that neither has a database at all
- The gate is in `MakeDBDockerfile` rather than at the call sites, because the call sites are what got it wrong. The `mariadb` in it was never the defect: that is the BigCommerce platform default, not a global one

**v4.1.8**

Fixed:
- **The node container set `NODE_ENV=development`, so `next build` built a production bundle in development mode.** Next obeys the variable instead of setting `production` itself, and React's internals then disagree with themselves: prerendering `/_global-error` dies on `useContext` with a null dispatcher. No Next application in madock could be built for production
- The cost was in the finding. Next prints `You are using a non-standard "NODE_ENV" value` as the first line of every build, and that line went past about ten times — a warning printed always is indistinguishable from noise until it is the cause. React 19.1 against 19.2, Node 22 against 24, Next 16.2 against 16.3, styled-components, `transpilePackages`, the root layout and a custom error page were all ruled out first; an application of two files with none of our dependencies failed the same way, which is what finally pointed at the environment
- **madock needs the value, but not the name.** It decides one thing — whether the entrypoint starts `dev` or `start` when `nodejs/script` is not configured — and under the standard name that private choice was published to every tool in the container. It travels as `MADOCK_NODE_ENV` now; a project's own `NODE_ENV` is still honoured, so anything that set it deliberately keeps working
- **The same line was hardcoded in the Medusa and Spree storefronts**, both of which run Next, so two shipped platforms had the defect as well. Removed there: `next dev` and `next build` each decide for themselves. `sylius-encore` is left alone — Encore takes its mode from its command, and there is no measurement for it
- The test is in the container rather than in the rendered file, because the question is what the container ends up with. It checks both directions: `NODE_ENV` is unset, and `MADOCK_NODE_ENV` is there — without the second, the entrypoint could no longer tell `dev` from `start` and the fix would have broken starting instead

**v4.1.7**

Added:
- **`project:orphans`** — what is left on this machine of projects the registry no longer knows. A project's volume outlives its directory, and after that nothing named it: it is not in the registry, `project:list` reads the registry, and `project:remove` needs a registry entry there is none of. On a server, where destructive commands are switched off as shipped, the only cleanup available was to delete the directories and leave the volumes — turning litter that can be seen into litter that cannot. Found a real one on the machine it was written on the first time it ran: three volumes belonging to a project retired long ago
- **It removes nothing and prints the command rather than running it.** Deleting these stays with `project:remove`, behind `allow_destructive_commands`. A `--remove` flag here would be a second route past that switch, and the switch is what stops a habit from becoming an accident
- Only what madock made: the compose label is on every stack on the machine, and reporting somebody else's would be calling a stranger's disk our mess. A name the registry still holds is left alone even when madock cannot read its entry — that is `project:list --stale`'s business, and two commands arguing about one thing is how both stop being believed
- `--json` for tooling, and a non-zero exit when something is found, the way `project:list --stale` answers

**v4.1.6**

Fixed:
- **A registry entry that resolves to nothing was invisible to the command written to find it.** `projects/<name>` is a symlink wherever a project was set up from a temporary checkout, and when the target goes — a `/tmp` directory a reboot cleared — the entry was skipped, on the reasoning that an entry whose own directory is gone is not an entry. True, and the wrong conclusion: the name is still in the registry and nothing said so. Measured on the BigCommerce cluster VM on 2026-08-27, where four such entries sat: `project:list` answered `No projects are registered in this installation` and `project:list --stale`, which exists for exactly "the source is gone", answered `Every registered project still has its source directory`. A confident wrong answer from the check written for the case, and the one wrong answer that reads as good news
- Such an entry is now reported as `broken-link`, and the listing names what it points at — usually a temporary directory, which tells the reader what happened without a search
- **A directory with no `config.xml` is still skipped, deliberately.** It was tempting to report those too, since a madock run outside a project leaves one named after the current directory. But `projects/` legitimately holds support directories beside the projects — `bin`, `docker` and `assets` on the installation this was checked on — so reporting them would put three lines of noise on every machine, and the existing test that pins this was right

**v4.1.5**

Fixed:
- **`db:execute --json` was accepted, did nothing, and the result was archived.** The flag is declared once for every command, on the argument struct they all embed, and `db:execute` never read it — `grep -ci json` over its file answered 0. So `madock db:execute --json "SELECT * FROM extmag_shipper_account"` printed the mysql client's ordinary TSV, and that output is in the recovery archive as `client/extmag_shipper_account.json`: not JSON, with one value in a `signature` column already corrupted by the client's escaping. The command behaved exactly as a working one does, which is the whole difficulty — a flag that is accepted reads as a flag that works
- **The obvious repair is the one that had to be avoided.** Post-processing the client's batch output, or asking the server for `JSON_ARRAYAGG`, both break on the same client: in batch mode it escapes backslashes, so the `\"` JSON uses to escape a quote arrives as `\\"` and the document will not parse. `TO_BASE64` gets the bytes past that, but MariaDB breaks base64 with a newline every 76 characters, and the aggregate is cut off at `group_concat_max_len` — 1024 bytes against a dump of 8634 on the stand where this was measured — **silently**, which is the worst of the three: the file looks like JSON, parses as JSON, and is missing most of the rows
- So nothing parses the client's text any more. MySQL and MariaDB are asked for `--xml`, a structured format the client produces itself: it needs no knowledge of the columns, so an arbitrary `SELECT *` works; NULL arrives as an attribute rather than as a word a string could also spell; and the escaping is XML's, which a parser undoes. PostgreSQL is asked for `json_agg(row_to_json(t))` and encodes the rows server-side. Values stay strings, because the client carries no types and guessing has a wrong answer that matters — a zip code, a version and an account number are all "numbers" that must not lose a leading zero
- **MongoDB refuses the flag instead of approximating it.** The argument there is JavaScript evaluated by mongosh, so producing JSON would mean wrapping it — and the wrap is a guess: a cursor needs `.toArray()` and a statement returns nothing, so it would change what some queries mean and silently empty others
- **And the flag itself is no longer accepted where nothing implements it.** It was declared globally and honoured by ten commands out of the thirty-six that take it; the rest ignored it in silence. The dispatcher now refuses `--json` on a command that does not answer in JSON, and names the ones that do. Pass-through commands are exempt — there the flag belongs to composer, npm or `bin/magento`. The default is deliberately the strict one: forgetting the mark on a command that formats JSON breaks it loudly the first time anyone runs it, while the other way round is the silence above

**v4.1.4**

Fixed:
- **One file it could not write ended the whole extraction, in silence.** `extractFS` returned `os.WriteFile`'s result straight out of the `fs.WalkDir` callback, and `fs.WalkDir` reads any non-nil answer as "stop the walk" — while `extractFS` discarded the walk's own result, so nothing was left to report. Measured on the `shopify-e2e` machine on 2026-08-27: exactly one file in the tree, `docker/snippets/docker-compose/worker.yml`, had been left owned by root by a single run under `MADOCK_USER=root` five days earlier, and every extraction since stopped there — 202 files of 309, with everything lexically after `w` in that directory missing, which took out the whole of `snippets/dockerfile/**`, `snippets/nginx/**` and three platforms. The walk now records what it could not write and finishes the tree
- **Nothing about that installation looked wrong, which is why it cost an hour.** The directories exist, because the pass before the failing write creates them; `.embedded_version` carries the running version, because it is stamped after extraction returns and extraction returned normally; `status` and `project:list` work, because they need no templates. The only symptom is a build printing the three paths it looked for a snippet in — not "the file is missing", and certainly not "the extraction was incomplete". A partial extraction that says nothing is worse than one that stops: the one that stops is fixed the same minute
- **And it did not merely leave templates unwritten — on an upgraded installation it deleted working ones.** `removeWithdrawn` deletes what the previous manifest names and this run did not write, so a truncated run reads its own gap as "the release withdrew these". Proven by test rather than argued: against the old code a template that is still shipped and was on disk is gone after one blocked write. An incomplete run now draws no conclusion from what it managed to write — nothing is removed, the manifest is left as it was, and the version is not stamped, so the next command tries again instead of declaring the tree current
- **A file that cannot be written in place is replaced outright.** Unlink permission on Unix belongs to the containing directory rather than to the file, so a root-owned template in a directory that is ours is removed and written afresh — the mines a `MADOCK_USER=root` run leaves behind are cleared by the next ordinary command instead of needing a `chown` nobody knows to run. Only on a permission error: a write that failed for any other reason has not said that replacing the file would help, and removing it first would turn "could not update this template" into "this template is gone"
- What could not be written is now named on stderr with the reason, once per command until it is fixed. stderr, because `--json` output has to stay parseable

**v4.1.3**

Fixed:
- **The stale-job check called six working jobs broken the first time it met a real crontab.** It tested every absolute-looking word in the command, and `pricer-shopify` schedules `.../poke.sh /api/cron/apply-due` — where the second word is a URL route, not a path. Only the program is checked now, and the script after it when the program is an interpreter; arguments are left alone. A check that cries wolf on a healthy project is worse than no check, because it is the one people learn to skip
- **And before that it reported nothing at all, for a reason worth writing down.** A crontab line begins with five fields that are usually `*`, and splitting it without `set -f` expands them into the names of whatever files are in the working directory — so the fields shifted and the program was never examined. Both faults were found by running the check against the machines rather than against the tests, which passed throughout

**v4.1.2**

Fixed:
- **Every deploy left the previous release's Magento cron block installed, and Magento cannot remove it.** `CrontabManager` marks its block `#~ MAGENTO START <sha256(BP)>` and finds it again by recomputing that hash from wherever it runs — so on a deployer layout, where `BP` is `…/releases/<n>`, `cron:remove` run from the new release cannot see the old release's block and reports success without touching it. Measured on a live store on 2026-08-27: after one deploy the crontab carried blocks for `releases/159` and `releases/160`, and `cron:run` started twice a minute out of two trees. The delayed half is worse: `deploy:cleanup` removes the old release and the entry stays, running a php that fails every minute into a shared log. madock removes those blocks itself now, after installing the current one, and prints what it removed — a schedule that quietly stops being double is worth a line
- The block to keep is the one naming the base path the container resolves `workdir` to, asked of the container rather than taken from the config: `workdir` is `…/current` on a deployed project while the block names the release the symlink pointed at when it was written. An unterminated block, or a base path that cannot be resolved, removes nothing — damage of another kind is not something to tidy away
- **`cron:status` counted a job that cannot run as a working one.** An entry naming a directory that no longer exists is counted among the installed jobs, which is exactly how the state above looked healthy while half of it was failing every minute. It is reported separately now, as `stale_jobs` in `--json` and as a problem in the exit code, checking the command rather than the whole line — a job writing into a log file that does not exist yet is healthy, and flagging it would make the check unusable on the day it matters
- **`cron:disable` said the Magento block was removed and left it installed.** It ran `bin/magento cron:remove` and trusted the answer, and that command cannot finish the job: `cleanMagentoSection` matches the END marker followed by a newline, while the crontab it matches against comes back from `Shell::execute` as `implode(PHP_EOL, $output)` — so the string ends at the marker and the **last** block in the file is never matched. Traced by the session that reported the duplicate, after ruling out both likelier explanations by measurement: the trailing newline is in the file (`od -c`), and the marker is sha256 of the right base path (compared byte for byte against the four candidates). The radius is wider than madock — `cron:remove` silently no-ops on the last block of any installation — so nothing here relies on its result any more; madock takes the blocks out itself
- Which also settles the duplicate case: `cron:install` clears the previous block through that same function, so installing over an install appends instead of replacing. A second block naming the same base path is now dropped along with the stale ones
- **"See debug.log for details" named a file the reader could not find.** The log is in the installation directory; on a live server the person looked in the project and in their home, found nothing, and worked the failure out from the state of the crontab instead. The message prints the path now, from `logger.Path()`

**v4.1.1**

Fixed:
- **The warning about an overridden `cron/enabled` sent the reader to a file a deploy replaces.** 4.1.0 started saying which copy of the config wins and pointed at `<path>/.madock/config.xml` with "edit it there". On a checkout that is the right file. Where deployer manages the project it is a symlink to `current/.madock` and resolves into `releases/<n>/`, so the edit works and is undone by the next release — worse than not working, because the value is right for a week and wrong afterwards with nothing said. The warning now names the repository, which is where that file is edited in either case, and says the path is a release when it is one. Measured on a production machine on 2026-08-27, where turning cron off for one project was done in three files
- Which of those three decides is settled rather than assumed: `ConfigMapping` fills only keys that are **missing**, and the project's own `.madock/config.xml` is read before the installation's copy — so the release wins, and editing the runtime copy under `/opt/madock/projects/<name>/` changes nothing while the project's file names the key

**v4.1.0**

Fixed:
- **`status` reported a cron daemon that was not there, and that is what made everything below invisible.** It asked the container `service cron status`, which reaches `pidofproc` in `/lib/lsb/init-functions`; given a pidfile, that function does no more than `kill -0` on the number it holds and never checks the process is cron. `/var/run/crond.pid` lives in the container's filesystem and survives a restart, so afterwards it names a pid from the previous boot — and on a busy container that number belongs to something else. Measured on a live Node project: `ps` had no cron, `madock status` answered `Cron is running (6 jobs)`, and the six jobs were real, because the crontab survives the restart too and the count agrees with the lie. Reproduced deterministically by writing `1` — the container's own init — into the pidfile
- The probe now reads `/proc/*/comm` and matches `cron` or `crond` by name. Not `ps` or `pgrep`: neither is guaranteed to be installed in an application image, and a missing binary is indistinguishable from a dead daemon
- **Cron did not survive a restart of the container it runs in, so a deploy stopped the scheduler.** No application image starts cron — the php container's CMD is php-fpm and the Node one's is the dev server — so the daemon exists only because `start`, `rebuild` or `cron:enable` ran a command inside a container that was already up. `service:restart`, which is what a finished deploy runs, took it away and left the crontab behind: jobs installed, nothing running them, and a status that agreed. Three occurrences on one machine on 2026-08-26, the worst of them six hours old on production and found by accident. `RestartServices` now restarts cron when the service it restarted is the one the application runs in, and leaves it alone otherwise — restarting nginx has no cron in it to lose
- **`cron:enable` reported success on a project whose own config says otherwise.** It writes `cron/enabled` into the installation's copy, and a project's committed `.madock/config.xml` is merged over that — so where the file says false, cron started, "Cron was started" was printed, the setting read false immediately afterwards, and the next `start` turned it off again. The daemon really was running, which is what made it convincing. It now says which value is in effect and names the file that wins; that file is not edited, because it belongs to whoever committed it. Measured on `extmag-core-bigcommerce`
- **`cron:disable` skipped the removal when the daemon happened to be down.** The guard asked whether cron was running, but what has to be true for the removal to make sense is that the container answers: the jobs are in its crontab either way, and a project told to stop kept every job installed, ready to run the moment anything started cron again

Added:
- **`cron:status`** — the read-only question, which did not exist. `cron:enable` and `cron:disable` both act, so the only way to ask was `status`, which reports the whole project. It answers in the exit code as well as in words: `0` the configuration and the container agree, `1` a problem — enabled and not running, or running with an empty crontab — and `2` could not tell, which is never rounded up to healthy. `--json` carries `enabled`, `running`, `jobs`, `jobs_known`, `state` and `reason`

**v4.0.5**

Fixed:
- **The template-drift warning spoke on every command, in every project.** It ran from the dispatcher, so on a machine where somebody is editing templates every `db:execute`, `cli` and `setup:upgrade` in every *other* project carried a warning about a binary its user was not going to rebuild. Accurate and unusable: a warning that is always there is one that stops being read, and this one exists for a failure that took out every environment on the machine at once. Reported from a session working in another project — from inside the one doing the editing it looks like a warning about work in progress
- The hazard is rendering, so it moved to where rendering happens: `MakeConf`, which everything that generates a stack goes through and nothing that merely talks to a container does. No list of commands to keep current, which was the objection to putting it in the handlers. Once per run, because a command renders several times and the answer does not change in between. `rebuild` keeps a call of its own, in the pre-flight beside `ReportBrokenIncludes`, because it destroys the containers and generates the build context afterwards — waiting for the renderer there would say it with the environment already down
- **An empty pool value walked past the check written for it.** `ValidateFpmPool` treated "present and empty" as "absent", on the reasoning that the embedded defaults would answer. They do not: `ConfigMapping` fills only keys that are *missing*, whatever the value, so an empty one survives into the template as `pm.max_children = `, php-fpm refuses to start from inside the container after a full image build, and the other three numbers were never compared either
- **`debug:enable` promised a port nothing would listen on.** It finished by pointing at `info:ports` whenever the project had a Node container; with anything but `nodejs/script_type=command` the container starts through its package manager, the entrypoint declines to hand that the inspector, and the IDE gets "connection refused" while the explanation sits in the container log. It now says so where the switch is thrown, and names the setting that changes it
- The entrypoint's own explanation called the package manager `npm run` — `$pm` carries the subcommand — in a message whose whole job is to be understood

Changed:
- **The platform fixtures render what `setup` produces.** `writePlatformDefaults` called each platform's config writer directly and skipped the two keys the shared path writes first, `platform` and `language`. `language` decides which template tree answers when a platform ships no file of its own, so with it unset everything fell through to `docker/general/service/` — and Medusa, a Node platform, had its application image pinned as **ubuntu with `CMD php-fpm8.4`**. A real Medusa project has always got the Node image; the fixture was blessing something else, which is worse than having none: had the real resolution broken, this would have stayed green
- The version providers are blank-imported there because they register in `init()` and in the real binary arrive with the platform controllers, which cannot be imported from that package. A missing one now fails the fixture by name — the first attempt at this fix set the keys without them, `GetVersionsForPlatform` answered "no such platform", and the change did nothing at all while the suite stayed green

**v4.0.4**

Fixed:
- **Node debugging attached to the package manager, not to the application.** 4.0.3 put `NODE_OPTIONS=--inspect` on the container, on the reasoning that the dev server is a child of `yarn dev` and would inherit it. It does inherit it — and so does yarn, which is a Node program itself, as are npm and pnpm. The wrapper opened the inspector first and kept it; the dev server it spawned failed to bind the port and ran with no debugger at all, while the IDE attached happily to the package manager. The reasoning named the exact mechanism that defeats it
- The port and the intent are passed instead (`MADOCK_DEBUG_PORT`, `MADOCK_DEBUG_BREAK`), and the **entrypoint** decides, because it is the only thing that knows what it is about to start. A configured command or the bare `node` fallback gets the inspector. A package script does not: it says so, names `nodejs/script_type=command` and the alternative of putting `--inspect` in the script, and **starts the project anyway** — somebody asked for a debugger, not for the container to stop
- **`nodejs/debug/break` hung the container with nothing said.** `--inspect-brk` in the environment was inherited by the entrypoint's own `node -e` helper, which asks package.json whether a script exists; it stopped before its first line and waited for a debugger that was never coming, with its stderr going to /dev/null. The helper now runs with `NODE_OPTIONS` cleared, which also covers a `NODE_OPTIONS` somebody set themselves
- Both are covered by tests that **run the entrypoint** against fake `node` and `npm` and assert which process ended up with the inspector. A rendering test could not have caught either: the file looked right and the container did the wrong thing
- **The template-drift warning went to stdout and corrupted `--json`.** Everything in `fmtc` prints there, and on a source checkout drift is the ordinary state of a session spent editing templates — so `project:list --json`, `status --json` and `db:export --json` came back with five lines in front of the JSON, and every consumer stopped parsing at the first character. It is on stderr now
- **The php-fpm pool values are checked against each other before anything is built.** They are four settings and not four independent numbers: lower `php/fpm/max_children` to 2 and leave the spare bounds at their defaults, and php-fpm exits at start-up with `pm.max_spare_servers(3) must not be greater than pm.max_children(2)` — a good message in a bad place, arriving from inside the container after a full image rebuild. The same disagreement is visible when the file is read, so it is said there. Nothing is clamped into validity: a pool quietly adjusted to what madock thinks you meant is a configuration that says one thing and runs another

**v4.0.3**

Added:
- **`debug:enable` now debugs Node as well as PHP**, and on a project with both it turns on both rather than picking one. It was a PHP command wearing a general name: every one of its handlers wrote `php/xdebug/*`, so on a Node project it set a value nothing reads, rebuilt, and reported success — debugging simply absent, arranged by a command that said it had
- **The two debuggers work in opposite directions, and that is the whole design.** Xdebug *connects out* to the IDE, which is why PHP debugging has never needed a compose change: nothing is published and no port is allocated. `node --inspect` *listens*, so the IDE connects in — which costs a published port, and it is taken from the registry like every other one. Never a fixed 9229: that is a number the second project to start debugging would fight over
- **`madock info:ports` shows it with no change to that command**, as `nodejs_debug`. It prints every pair the registry holds, so allocating through the registry rather than writing a number into the template is what puts the port in front of the person who needs it
- `NODE_OPTIONS` rather than a flag on the command, because the entrypoint execs `yarn dev` or `npm run dev` and the dev server is a child of that — a flag on the outer command dies with the package manager, an environment variable is inherited. It binds `0.0.0.0`, not node's default loopback, which inside a container is reachable by nothing
- `nodejs/debug/break` stops the process before the first line and waits for the IDE. A separate switch and off by default: right for debugging a startup problem, and as a default it would make every debugged container look hung
- **Node inside the application container (`nodejs/embedded/enabled`) is refused, by name.** It has no container of its own and therefore nothing to publish a port from, which is the entire mechanism its debugger needs — so the command says that and points at the setting that gives it one, instead of turning on a switch that renders nothing
- The profiler stays PHP-only. `--cpu-prof` writes a file to open afterwards, which is a different command with a different answer, not this one with a second branch

Fixed:
- **The php-fpm pool had five workers and no way to change them.** `pm.max_children = 5` came from the distribution, no template touched it, and `config:list` showed nothing about fpm — so the only way to raise it was by hand inside the container, until the next rebuild took it away. It is `php/fpm/max_children` now, with `start_servers`, `min_spare_servers` and `max_spare_servers` beside it
- **Five is plenty for a CLI and short of what any modern admin panel opens at once.** Measured on the Shopware 6.7 stand: a cold administration load asks for several hundred assets and dozens of API calls together, and everything past the fifth came back 503. It does not read as slow — the admin draws its own "An unexpected error has occurred", and the order grid is empty while the same query answers 200 on its own. Half an hour went into telling that apart from a plugin defect
- **Only the cap is raised by default**, to 40 — and that half was measured rather than argued. Same 11-test suite, same stand, cap at 40 throughout, only the spare values moved: `2/1/3` gave 10 passed / 1 flaky and then 1 failed / 9 passed, `8/4/16` gave 1 failed / 9 passed. Indistinguishable, with the same test falling over on both sides, so the pre-warmed pool bought nothing while eight idle workers per project is a real memory tax on a machine running several stands. It follows from `pm = dynamic`: a burst spawns up to the cap as it arrives, and the spare bounds only decide how many wait around beforehand. Raise them to pre-warm a stand hit hard from cold
- Worth keeping for the method rather than the numbers: the first case for raising all four moved all four at once and credited the suite's result to the change. That is a coincidence wearing a measurement's clothes, and it took a second run with one variable to tell them apart
- **`madock logs php` works.** It used to answer `too many positional arguments at 'php'` — an error about the argument parser, on a command whose help says it shows container logs, and the only way to find `-s` was to ask for help you did not know you needed. The flag still works; naming the same service both ways is fine, and naming two different ones is refused rather than guessed, because a guess here comes back looking like logs and the reader concludes the other service is quiet

**v4.0.2**

Added:
- **A binary older than the templates it renders now says so, before the command runs.** In a source checkout the two arrive separately — git delivers `docker/`, a build delivers the binary — and nothing married them, so a `git pull` silently left the installation half-updated. Measured 2026-08-23 on this machine: a 3.9.17 binary built on 19 August against a 4.0.1 tree merged on 21 August, with the php snippets reorganised in between. Every rebuild ended on `failed to read dockerfile: open php.Dockerfile: no such file or directory` — **after the containers were already down**, because `rebuild` destroys them and generates the build context afterwards. Any project on the machine would have hit it on its first rebuild, not only the one that did
- Nothing could have shown it earlier: `--version` answers for the binary alone, and there is no second version beside it to disagree with. The check compares the templates compiled into the running binary against the ones on disk, so it answers the exact question — *was this binary built from these templates* — rather than asking a clock. Timestamps were the obvious implementation and the wrong one: `git checkout` rewrites mtimes on files it restored and leaves them on files it did not change
- It warns and does not stop. From source the renderer reads templates off disk, so editing one and running a command is the development loop working — refusing there would break the workflow the drift is normal in. It says how many differ, names three, and gives the `go build` line
- Silent wherever extraction owns the tree: a downloaded binary unpacks its own snapshot and stamps it, and the installation of a layer built on madock gets `docker/` the same way because the assets belong to the imported module. Neither has a compiler to act on the warning, and in both the two cannot disagree

**v4.0.1**

Added:
- **`madock sw:cli` runs shopware-cli**, the vendor's extension tooling — `extension validate`, `extension build`, `extension zip`. It is a different program from `bin/console` and a compiled binary rather than a composer package, so it cannot arrive with the project: madock downloads it into the php image, the same way `n98-magerun` arrives in the magento2 image. Not a container of its own — the commands read and write the project's source, which is already mounted there, and nothing about the tool is a service
- Registered as a service, so `madock service:enable shopware-cli` is the short form. madock's idea of a service is wider than a compose container — `n98magerun`, `mftf`, `ioncube` and `xdebug` are in the same registry and none of them is one either
- Off by default behind `shopware/cli/enabled`, with the release pinned by `shopware/cli/version`, so every machine building the project gets the same tool. Running it without enabling it first refuses and names the key and the rebuild, rather than failing with "command not found" — which reads as a broken installation rather than as a setting nobody turned on
- The archive name is the vendor's own spelling and does not match `uname -m`: x86_64 is `Linux_x86_64` but aarch64 is `Linux_arm64`. Mapped rather than interpolated, so an unknown architecture fails the build with a name instead of fetching a 404 and unpacking nothing
- **`project:list --running` answers which projects are up**, and the plain list gains the column. There was no way to ask: the JSON carried `name`, `path` and `state`, where state answers a different question (`ok` / `missing-source`), so finding out who was eating memory meant walking the registry and running `status` in each project. Found while a Shopware administration build kept dying on OOM — Vite wants about 4 GB in an 8 GB machine — where the first question, "what else is running", had no command behind it
- One `docker ps` for the whole registry rather than a status call per project, reusing what `stop` already does to decide whether the shared proxy is still needed
- **Docker unavailable is `null`, not `false`.** "No projects are running" and "nobody could find out" are different facts, and `--running` refuses rather than printing an empty list when the answer is unknown

Fixed:
- **`setup -y` asked a question into a closed stdin and died on EOF.** `--yes` means "do not ask", and every other question honours it — the selectors take the configured default, or the first real option. The platform-version prompts are asked only when nothing supplied a version (no preset, nothing detected in the project, no default in the configuration), and there `--yes` had nothing to fall back on: it asked anyway and ended the command with `logger.go:82: EOF`, which names neither the question nor the flag that answers it. A scripted `madock setup -y --platform=shopware` died there every time
- It refuses and names `--platform-version`, before the handler downloads anything, so nothing is left to clean up. `Waiter` refuses too, so a prompt added later without going through `RequireAnswer` gets a sentence rather than an EOF
- Not enforced centrally as "`--platform-version` is required with `--yes`": it is required for the platforms with no default and not for the rest — custom, medusa, saleor, spree, sylius and bigcommerce set up under `--yes` without it, and shopify takes `--preset` instead. A central rule would mean keeping a list of platforms, and the list is what would rot
- **`service:enable storefront` picked a platform at random.** Two platforms claim that short name — medusa and spree — and the resolver ranged over a map and took the first match. Go randomises map iteration, so the answer was not merely ambiguous: measured over 200 calls, it returned `medusa/storefront` 195 times and `spree/storefront` 5. In a Spree project the command therefore set medusa's key almost always and its own occasionally, reported success either way, and changed nothing in the stack
- Candidates are collected, sorted, and the project's platform decides between them. A name claimed by several platforms and belonging to none of this project's is refused with both candidates named — guessing is what produced the bug, and the guess was silent
- **`shopware/messenger` was missing from the registry entirely**, so `service:enable messenger` in a Shopware project reached for sylius's key. It is registered now, which is a second contested name and the reason the resolver had to be fixed first
- A test pins the property rather than the cases: any short name claimed twice within one platform, or by an entry with no platform prefix, is unresolvable by anything and fails the suite — because that would put the random answer straight back
- **A failing command now exits with the code of the program it ran.** `madock cli bash -c "exit 137"` exited 1, and so did `exit 3`, and so did a failing test suite — a script could tell that something went wrong and nothing about what. 137 is the OOM killer and means "give it more memory"; 1 from a test runner means "fix the code". madock had the number the whole time: `exec.Cmd.Run` returns it, the pass-through commands hand it straight to the logger, and the debug log even printed it — it just never reached the caller, because `log.Fatal` exits 1 unconditionally
- Only where madock is a transport for somebody else's program — `cli`, `bash`, `composer`, `node`, `magento`, `n98`, `mftf`, `magento-cloud`, `db:execute`, and the platform wrappers. Where madock is doing its own work, a child failing is madock failing and the code stays 1; two meanings for one number is what this is fixing, not something to reintroduce
- **`madock shopware` said "Execute Shopware CLI" and runs `php bin/console`.** Shopware CLI is a different program — a separate Go binary that validates an extension against the store's requirements and builds its zip — and madock does not wrap it at all, so the wording sent somebody looking for a tool this command is not. It says `bin/console` now
- `shopware:bin` was described the same way and is the wider of the two: it runs anything in the project's `bin/`, not only console. The narrower name held the wider meaning and the wider name held the narrower one
- **Two commands in the Shopware documentation did not exist.** `madock swbin` and `madock sw:consume` appear in [docs/shopware.md](docs/shopware.md) — in the examples and in the command table — and neither is an alias: they are `sw:b` and `sw:c`. Every one of those lines answered "command not found" for anybody who copied it
- **`status` named a container the project no longer has as one of its services.** `docker compose ps` lists by project rather than by file — the project name comes from the directory the compose file sits in — so a container created from an earlier version of that file keeps being reported after its service is gone from the configuration. Turning `db/enabled` off, or moving a project onto a shared database, left the old container running and `status` calling it a service
- **It hid a real defect for a day, which is how it was found.** A project whose config said `db/type: MariaDB` generated a compose file with no `db` service at all, and `status --json` went on listing `db` as running — so the first test written for that bug passed against the broken build, and only reading the generated file showed the truth. A status that invents a service is worse than one that says nothing, because it is believed
- Named, not removed, and that is the decision rather than an omission. The compose file is generated from a config, so a rendering bug decides what counts as an orphan: `--remove-orphans` on `up` would have pointed the deletion at a running database container in exactly the case above. `orphan` is a field in `--json`, absent for ordinary services, and a phrase on the human line
- The list of services is asked of compose (`config --services`) rather than parsed out of the YAML, so the answer is the one `up` acts on — override files and interpolation included. When compose cannot be asked, or answers with nothing, no container is flagged: an unanswered check must not become "everything here is a leftover"

**v4.0.0**

Changed:
- **The module path is now `github.com/faradey/madock/v4`.** Go puts the major version in the import path from v2 on, so a 4.x release cannot keep the old one. Anything importing madock as a library updates its imports; nothing about the binary, the commands or a project's configuration changes with it
- **`db:info` and `madock info` print passwords again by default.** The change that described them instead was right for a server and wrong here: madock manages a developer's own laptop, `db:info` is run to copy the value into a database client, and the config file it comes from is two directories away — withholding it added a flag to every such use and protected nothing. A build that runs on servers, where the same command prints a shared database's **root** password into a ticket or a screen share, still withholds it and still takes `--show-secrets`
- The switch lives in the library and the build sets it, the same way the help renderer and the command scope resolver already work. Not a configuration option: a setting can be wrong on a server and nothing would say so, while the build cannot be

Fixed:
- **`madock install --help` ran a real installation.** On an installed project it printed the assembled `bin/magento setup:install --base-url=… --admin-password=…` line — the password with it — and ran it, over the live database, reaching "Enabling Maintenance Mode" before it stopped on the existing `env.php`. Somebody typing `--help` has asked for the exact opposite of that. **Found on a live stand, 2026-08-20**
- **It was never `install`'s bug alone, and that is the part worth reading.** Answering `--help` used to be each command's own job, done as a side effect of calling the argument parser; a command that had no arguments to parse never called one, and so ran instead of explaining itself. Counted across the registry that day: eight in madock — `install`, `stop`, `ssl:rebuild`, `mcp`, `mftf:init`, `compress`, `uncompress`, `config:cache:clean` — and over fifty in a layer built on madock, `backup:create`, `firewall:setup`, `server:init` and `shared-db:unshare` among them
- The check moved to the dispatcher, which every command passes through, and the opt-out is a flag on the definition: `PassThrough` marks a command that hands its arguments to another program, where `--help` is composer's or `bin/magento`'s to answer. The default is the safe one on purpose — forgetting the flag on a pass-through command prints madock's help instead of composer's, which is visible and costs nothing, while forgetting to parse was silent and ran the command. A pinned test makes marking one a deliberate edit in two places
- Help is answered **before** the project check, because asking what a command does is not a use of a project. `--help` only, never `-h`: the short form is `--host` for `setup:env`, and a dispatcher cannot tell them apart without knowing each command's own flags — go-arg still answers `-h` from inside a command that has an argument struct
- `install`'s own help line said "Install Magento", which is neither what it does — the platform comes from the project's configuration — nor a warning that it is destructive. It says both now
- **The end-to-end suite covered `--help` for exactly one command, and it was the one that worked.** `restart --help` has a test because `restart` parses its arguments before stopping anything; none of the eight that ran instead of answering had one. They do now, and against a pre-fix binary the run reads like the bug report: `ssl:rebuild --help` generated a key pair and asked for the password to add a certificate to the system trust store, `install --help` answered "This command is not supported for custom" rather than printing help, and `stop --help` took ten seconds, stopped the project, and *then* printed the help — so for that one only the container state proves anything, which is a second test
- **A project with `db/type` = `MariaDB` came up with no database container, and said nothing.** Every compose snippet gates on one of three engine families — `db.yml` on `mysql`, `db-postgresql.yml` on `postgresql`, `db-mongodb.yml` on `mongodb` — and "mariadb" is a repository wearing a family's name, so it matched none of them. The generated `docker-compose.yml` simply had no `db` service, while the `dbdata` volume was still declared, so nothing about the output looked truncated
- What it looked like from outside is the reason this cost a day: `madock start` reported success, `madock status` listed php, nginx and opensearch without mentioning a database, and `madock info` printed "Database: type MARIADB, host db". The failure surfaced somewhere else entirely — on Magento as `bin/magento` answering "There are no commands defined in the … namespace", which points nowhere near the cause
- The normalization already existed and was reached only when `db/type` was **empty** (`DbTypeFromRepository`, where mariadb → mysql is pinned by a test). An explicitly written value went straight to `strings.ToLower` and past the one function written for it. It is normalized at read time now, which covers the historical configs and the hand-edited ones alike without a madock command writing into a file that belongs to the project's repository
- An unreadable value falls back to the repository rather than defaulting blindly, so `db/type=postgress` beside `db/repository=postgres:16` still gets postgres. What cannot happen again is an answer no snippet gates on, because that one is silent
- **Found on a project whose config madock itself wrote in March 2024**, so the radius is every configuration old enough to predate the current writer
- **`madock status` printed a JSON parse error on every run of some projects.** `Could not read the container status: invalid character 'i' in literal true (expecting 'r')` — a JSON parser complaining about English. The status still printed underneath it
- The cause is `CombinedOutput`: compose writes its data to stdout and its warnings to stderr, and folding them together handed "the attribute `version` is obsolete, it will be ignored" to the decoder as if it were data. Combining was a deliberate choice — the failure message needs docker's own words, and the exit code alone had been useless — so stderr is captured separately instead, which answers both. The same pattern is fixed in the two proxy checks that read `compose ps --format json`
- The line reader also ignores anything that is not an object now. Docker has put a warning on stdout before, and ignoring a line of prose costs a line of prose while parsing one costs the whole status

**v3.9.22**

Added:
- **`rebuild` now removes settings the project has deleted.** madock keeps two copies of a project's configuration — the one in the repository and the one written into the installation at setup — and reads prefer the first, so an added or changed setting arrives on its own while a **deleted** one does not: the read falls through to the installed copy, which still holds it. **Measured on Pricesmith, 2026-08-17**: a `custom_commands` block was removed from the repository, committed and rolled out, and `madock pr` went on working on every machine that had ever run setup. Nothing failed, and nobody was told
- **What made this unfixable was telling two identical keys apart** — one copied from the project at setup, one typed here with `config:set` — and there was no such distinction anywhere. There is now: madock keeps a snapshot of the project's configuration as it last saw it, and uses it the way a merge base is used. A key that was in the snapshot and is gone from the project was the project's to remove; a key whose installed value no longer matches the snapshot was changed on this machine, and is reported and kept
- Only what the snapshot recorded is ever a candidate, so `path`, generated passwords, allocated ports — everything madock writes into the installed copy itself — cannot be touched by a deletion in the project. The first rebuild after upgrading records the baseline and removes nothing, and says so
- Nothing is silent: every key removed is printed with the reason, and so is every key kept. Swapping a setting that refuses to leave for one that vanishes without a word would be a poor trade

Decided:
- **`status` keeps exiting zero when nothing is running**, and that is now written down and pinned by a test. Zero means the question was answered — "nothing is running" is a true answer to "what is running", and a script that reads it as failure cannot tell a stopped project from a broken one. A non-zero exit is reserved for a question that could not be asked, which is what `status` already does when docker does not answer. Exit codes are documented in [docs/json_output.md](docs/json_output.md)

**v3.9.21**

Fixed:
- **The `db/type` migration wrote an engine into projects that had never named one.** `GetDbType` answers "mysql" for anything it cannot read as postgres or mongo — nothing at all included — so V340 put `db/type=mysql` into the config of a project with `db/enabled=false` and no repository. A migration may carry a key across; it may not invent one, and the invention lands in the project's own committed file, where every later reader believes it
- Two guards, answering different questions: `db/enabled=false` is the project saying it has no database (absent still means enabled, as everywhere else in the codebase), and no `db/repository` is the project having said nothing to carry across. Neither costs anything — `GetDbType` falls back the same way at read time whether or not the key was ever written

**v3.9.20**

Added:
- **`service:restart <name>` restarts one service and leaves the rest of the project running.** `madock service:restart php`, `madock service:restart php worker-queue`. Names are the ones compose uses — a name the project does not have is refused with the list of the ones it does — and a config key resolves too, so `search/opensearch` finds `opensearch`
- **This is the command a deploy recipe can call, and `restart` is not.** Not for being blunt: `restart` stops every container including `deployer`, which on a deployer host is the container running the deploy, so a recipe calling it dies at the moment it succeeds. Restarting after a deploy therefore stayed a second step for a person to remember — and **on 2026-08-19, on one machine, three of four projects were serving a release older than the one `current` pointed at**, twice in the same session, with two of the three who forgot knowing about the trap. One of them was found only because a new column stayed NULL where the new code always fills it
- The same precision removes a cost on a shared-database machine, where a project-wide restart takes down the database container every other application on the host is connected to
- **It reports the state after the restart, not the fact that one was ordered.** `docker compose restart` exits zero once the signals are sent, and a worker with a broken command is gone a moment later; a service that is not running when the command returns is a failure naming the service. A docker that cannot be asked afterwards says so — that is neither success nor failure, and rounding it to either is the silence this command was written against
- Every name is resolved before anything is restarted, so a typo in the second of two arguments does not leave the first restarted and the caller guessing

Changed:
- **`madock restart php` now names the command that does what was asked.** It was already refused rather than acted on — that is the 3.9.16 fix and it still holds, containers stay up — but the message was go-arg's "too many positional arguments at 'php'", which reads as a parser complaint and names neither the intent nor the command that serves it

**v3.9.19**

Fixed:
- **Where the application lives is derived now, not stored.** With deployer managing releases the root is `<mount>/current`, and that was a value written into the config once, by `deploy:enable` — a copy of a derivation, kept in one file. It is computed on every read instead, in the same place `nodejs/major_version` and `db/type` are computed, so no caller has to remember and none can read a stale one
- **Three failures in one day, 2026-08-19, all the same shape**: a cron job with the path spelled out, correct until the project moved to deployer; a systemd unit on the host naming `current/artisan`, pointing at a deploy root that has no artisan in it; and a deploy that failed after the pre-rebuild, which removes the file the copy lived in — the rebuild in that window read an older config and installed a scheduler that ran the wrong command for seventeen minutes on a live application. Derived, the answer survives that file being absent, which is exactly the window that broke
- Idempotent, so an installation that already stored `/var/www/html/current` reads back unchanged, and a custom root keeps its shape: `/var/www/html/storefront` becomes `/var/www/html/storefront/current`
- **One key, and `php/workdir` is not a second one.** `deploy:enable` used to write it alongside `workdir`, and nothing has ever read it: no config declares it, no template renders it, no command consults it. It is not derived here either — a second spelling of one fact is how the two answers get to disagree, which is the defect this release is about. The write is gone from the extension that made it
- **`snapshot:restore` and `project:clone` refuse on a deployer-managed project.** Both write a file tree into `/var/www/html` after `rm -rf`. On an ordinary project that path is the application and the mount at once, which is why the literal was never wrong; here the mount holds `releases/`, `shared/`, `current` and deployer's state, so the same line would delete every release **and `shared/`** — where the environment file lives, and which no snapshot contains. The database half of a restore would have worked, which is worse: it would have done the safe part first. They stop and name what to do instead — a deploy, `deploy:rollback`, or `db:import` for the database alone

**v3.9.18**

Added:
- **A long-running process can be a service of the environment, on any platform.** `<worker><programs><queue>…</queue></programs></worker>` in the project config, one compose service per named entry, called `worker-<name>`. It gets the main service's image — so a PHP project's worker runs on the PHP image, a Node project's on the Node one, with no second Dockerfile to drift — the project's `workdir` as its working directory, and `entrypoint: []`, because the language images start the application and a worker replaces that rather than running after it
- The form already existed three times and was locked away each time: `shopware-messenger.yml`, `sylius-messenger.yml` and `saleor-worker.yml` are each included only from their own platform's compose and gated on a key only that platform has. A Laravel queue or a Node job runner had nowhere to go, so people put a systemd unit on the host running `madock cli <command>`. Those three snippets are unchanged and keep their keys; this is the one anybody can use
- **Measured on a production machine on 2026-08-19, which is what the feature is arguing against.** The unit knew the path `/var/www/html/current/artisan` and pointed at a directory without it after the move to a deployer layout. Every rebuild killed the `docker exec` underneath it and systemd restarted the chain — the counter had reached 74. And `systemctl is-active` answered `active` whether or not the container was there, so the liveness check was reading the wrapper rather than the work. A service dies and returns with the container, and `madock status` counts it
- It also removes a cost nobody would predict: a host-side unit keeps the madock binary open, and replacing an open binary with `cp` fails with `Text file busy` — discovered while updating a server, which is a poor moment to learn it
- Documented in [docs/workers.md](docs/workers.md), with a golden fixture rendering two programs on a platform that has no worker snippet of its own

**v3.9.17**

Fixed:
- **A `<jobs>` block with more than one `<job>` in it parsed to no jobs at all.** The XML reader hands a repeated text element over as a list, and the flattener knew three shapes — a string, a branch, a list of branches — so a list of strings matched nothing and the key was dropped without a word. One `<job>` parsed and worked; two or more silently became zero. Nothing downstream could tell that apart from a config with no jobs in it, so cron was started, the crontab was left empty, and `status` reported a scheduler that was running. **Measured on Pricesmith on 2026-08-19**, live and demo: seven jobs in `.madock/config.xml`, `Cron is running`, and `no crontab for www-data` in the container — no reconcile, no bulk-sync polling, no usage submission, for as long as the project had been on that config. The same silence applied to any repeated text tag anywhere in a config, and `<job>` is the only one the shipped defaults document
- The writer had to learn the shape too, and this is the half that would have been worse than the bug: an index cannot be written as an element, because `<job><0>…</0></job>` is not legal XML and the next read of that file fails with `invalid XML name: 0` — on a file madock wrote itself, from a parser that exits the process on a bad read. A list is written the way it was read, as the tag repeated
- **Deleting every job from the config left the old ones running in the container.** The install step returned early on an empty list without clearing what the previous one had put there, so a job removed from the config went on firing with nothing naming it. The config owns its jobs; an empty list is an instruction
- **Config jobs are installed into a `#~ MADOCK START … #~ MADOCK END` block, the way Magento marks its own.** The crontab of `www-data` is shared — Magento writes a block through `cron:install`, Shopware appends a `scheduled-task:run` line, and somebody may have added something by hand in the container — and installing config jobs used to wipe the whole file and write them over it. That survived only because the platform branch runs a moment later and puts its own block back, which `cron:install` does **not** do while Magento's DI is still warming up: the code already waits six times for the `cron` namespace to appear and gives up with a warning. In that window the wipe was permanent. Every read-modify-write now touches our block and nothing else
- Jobs already installed by an earlier version are unmarked, and are adopted into the block rather than duplicated by it
- **A job containing a quote broke the install.** The crontab was written with `echo '<jobs>' | crontab -`, so a single quote anywhere in a command — `php -r 'echo …'` is an ordinary thing to schedule — ended the quoting and handed the rest to the shell. It is written through a quoted heredoc now
- Repeated jobs are ordered by index as a number rather than as text, so the tenth job is no longer installed second

Added:
- **`{{workdir}}` in a cron job, so one committed config is right on every machine.** The application root is `/var/www/html` on a plain checkout and `/var/www/html/current` where deployer manages releases, so a job that writes the path out is correct on one kind of machine and wrong on the other — silently, because cron sends its output nowhere. madock's own jobs never had this problem: the magento2 and shopware branches build their command from `workdir`. This gives the config's jobs the same thing. Expansion happens when the crontab is written, so `crontab -l` shows the real path rather than an indirection to read at three in the morning
- `{{workdir}}` is the only placeholder, and secret keys are refused outright — a crontab is a file, and `{{db/password}}` would put a password in it. A job naming anything else is **not installed**, with a warning saying which placeholder and why: a line still carrying `{{…}}` would run every minute and fail every minute, into /dev/null

Changed:
- **`Cron is running` now says how many jobs are installed** — `Cron is running (7 jobs)`, or a warning when the daemon is up with an empty crontab, which is the state the bug above produced and the one the old line read as healthy. The count is read from the container's crontab, not from the config: the config is what was asked for. When the container cannot answer, the line says `installed jobs: unknown` rather than reporting none
- `status --json` gains `cron_jobs` and `cron_jobs_known`. `cron_jobs` is `-1` when the question could not be asked
- Starting a project whose `cron/enabled` is true with no jobs defined now says so once, in the start output, on platforms that install no jobs of their own. It was only ever said under `cron:enable`, run by hand — the path nobody takes on a server

Worth saying out loud, because it is the shape rather than the incident: **this is the second time a status line answered a question nobody asks.** `status` printing `exit status 1` was the first. Here it named the daemon while the only reason anyone looks is the jobs — and unlike the first, this one read as reassurance and did so for four days on a live product. A status line has to answer the question its reader has, and where it cannot, say that it cannot: `installed jobs: unknown` is an answer, `Cron is running` was not.

**v3.9.16**

Fixed:
- **`rebuild` destroyed the containers before it found out that the build context cannot be generated.** It stops first and renders second, so a template whose includes no longer resolve ended the run with the environment down and a message naming a path — `The file snippets/dockerfile/php/nodejs does not exist` — rather than a cause. **Measured on 2026-08-18**: a production machine went down that way inside a maintenance window, and the demo machine after it, on an ordinary `restart`. The drift behind it is structural: a project's own templates under `.madock/docker/` survive every madock upgrade, while the snippets they include ship inside the binary and move between releases — `php/nodejs` became `common/nodejs` — and nothing reconciles the two until a build
- `rebuild` and `restart` now resolve the includes of the project's own templates before touching anything, and refuse with the file, the missing include, the three places looked in, and what to do about it. Only missing includes stop the run: a template that fails to parse is left to the render, because a preflight that can fail for unrelated reasons is one people learn to skip
- **A consumer of a shared database could not export its own data.** `db:export` already dumped in a single transaction there, but mysqldump still issues a `FLUSH TABLES`, which needs RELOAD or FLUSH_TABLES — privileges a consumer's account does not have and should not. Measured across a live cluster: every consumer failed with error 1227, so the only way to take a dump was to run it against the provider as root, which reaches every other project's tables. `--skip-lock-tables` is the other half of the fix
- **`config:set nodejs/version` left the old `major_version` sitting in the file.** The value is computed on every read, so a stored copy can only go stale — and a stale copy is read by people even when nothing reads it. Measured on a live server: after `nodejs/version 22.22.0` the file still said `major_version 20`, and the next person to open it concluded the environment would build Node 20. It would not, since the render derives 22 from the version — but nothing in the file said so, and the conclusion cost an evening. Writing a source key now removes the stored derivative it governs, and says so; if the project's own committed `.madock/config.xml` also carries it, the command names that file instead of quietly leaving it
- **`restart` stopped the containers before it looked at its arguments.** It was stop-then-start with no parsing of its own, and the parsing lived inside `start` — which is to say it happened after everything was already down. Anything the command does not understand therefore reached the argument parser with the environment already stopped, and the parser ends the process. **Two cases measured on production machines on 2026-08-18**: `madock restart php`, meant as "restart just the php service", stopped nginx, php, db, redisdb and deployer and left them stopped — the message, `too many positional arguments at 'php'`, reads as though nothing had happened. And `madock restart --help` did the same to a shared-database provider, taking the cluster's database down with it: `--help` is typed exactly when somebody is unsure of the syntax, so asking how to use a command was a way of finding out
- Arguments are read first now, so the same typo costs a refusal and nothing else. `--with-chown` is passed through to `start` rather than re-parsed, because the parser answers only the first call in a process and a second one would have silently dropped the flag; `restart` also declares its arguments, so `madock restart --help` describes them
- **`db:info` printed the database passwords, root included, and it is the wrong command to print them from.** The values are in a config file on the same machine either way — the difference is radius. A file is read on purpose; the output of a command goes wherever output goes: terminal scrollback, a CI log, a screenshot, the issue somebody pastes it into. This one is run to find a host and a port. Worse on a project that borrows a shared database, where the root password it printed is the **provider's** — a key to every other project's schema on that server, which the consumer's own account cannot reach
- Both commands describe the value instead: `password: set (24)`, `not set` when there is none. `--show-secrets` prints them in full, which is the one case that was ever the point — copying a password into a database client. `madock info` used to mask by showing the first and last character, which gives away two characters of a password in exchange for nothing; it uses the same description now
- `db:info --json` masks too, and gains `password_set` / `root_password_set` so a script can still tell "no password" from "not printed" — the only thing it could honestly do with a masked string. JSON is not the safer half: it is what a CI log is made of
- Installing a platform still prints the admin password once, and that stays: it is the moment the account is created and the only time the value is told to anyone

Upgrading:
- **`db:info` and `madock info` no longer print passwords by default.** A script that read a password out of either — including out of `db:info --json`, where the `password` and `root_password` fields are now absent unless asked for — needs `--show-secrets` added to the command.

**v3.9.15**

Fixed:
- **Extraction removes what a release withdrew.** It only ever added and overwrote, so a template dropped from the shipped set stayed on the machine for good. Measured on a live server: twelve `docker-compose.{darwin,linux,windows}.yml` files that no current build ships, and `snippets/dockerfile/php/nodejs` still carrying the `.php.nodejs.enabled` syntax removed in 3.9.8. Harmless there by accident — the first are empty, and nothing includes the second any more
- Worth fixing before that accident runs out: the resolver reaches `{execDir}/docker/{platform}/docker-compose.<GOOS>.yml` and applies what it finds as `docker-compose.override.yml`, so a non-empty template withdrawn in a release would go on applying on upgraded machines and not on fresh ones — **at the same version**. The result would depend on the history of an installation rather than on what it says it is
- **Only files this mechanism itself wrote are removed**, from a manifest it keeps, never from a walk of the directory. A layer built on madock extracts its own platform templates into the same tree, and a sweep of everything-not-in-the-embed would delete them. An installation with no manifest yet — every installation before this version — has nothing removed, so orphans predating it need one clean by hand
- **The error a template raises when the binary is older than it now says so.** `function "memShareGB" not defined` reads as a broken template and sends somebody to edit a file that is correct: template functions are compiled into the binary while templates are files on disk. The message keeps the engine's own words and adds the cause and the cure. Measured on this machine, where the radius is every project at once, because the installation directory and the source checkout are the same directory

**v3.9.14**

Added:
- **`config:unset`, because nothing could remove a setting.** madock keeps the project's own `.madock/config.xml` — the copy in git — and a machine-side copy under the installation, seeded from it the first time the project is seen. Reads merge both with the project's copy winning, so *adding* or *changing* a setting in git reaches every machine. **Deleting one does not**: the machine-side copy still has it, `config:set` can only assign, and clearing the cache does not touch the file. The only way to drop a single key was to remove the project and set it up again
- Measured on a live project: a `custom_commands` block was deleted from the repository, committed and rolled out, and `madock pr` went on working on every machine that had ever run setup. Nothing broke and nobody was told, which is the whole difficulty — a setting retired months ago is still in force and nothing says so
- It reports by reading back rather than by trusting the write. A key can survive an unset in a way that looks exactly like success, because the project's own config may also set it and that file wins — so the command says which key is still set and where to look, instead of printing "removed" over a value that did not move

Still open, and stated rather than quietly skipped: which copy should win in general. Making `rebuild` reduce the machine-side copy to the project's would fix the class rather than the case, and would also discard everything set with `config:set` on that machine. Telling those two apart needs provenance the config does not record, and that is a decision, not a patch.

**v3.9.13**

Fixed:
- **A project's own `.madock/config.xml` is edited now, not re-rendered.** It is the one file madock writes that a person wrote first and committed to their repository, and its comments are usually the record of *why* a setting is what it is — "the database is off because this app talks to the shared cluster" is not something the values can say. Parsing it into a map and rendering the map back lost every comment, sorted the keys alphabetically and turned a one-line migration into a diff nobody reads. The new writer edits the document text by byte offsets from the decoder: the element that changes has the text between its tags replaced, and every other byte is copied through. Measured on the reproduction that opened this: a run that used to change 63 lines now changes **one**, and that one is a setting genuinely being added
- Scoped to that file on purpose. The registry copies and the installation's own config are machine-owned, have no comments, and go on using the renderer — putting every config write on a new path for the benefit of one file is how a formatting fix becomes an outage

Added:
- **Settings can be removed, which was never possible.** `config:set` can only assign, there is no unset, and clearing the cache does not touch the file — so a key taken out of a project's config stayed in the installed copy for good, and the only way to drop one was to remove the project and set it up again. A team that deletes a setting, commits and rolls out therefore left every machine that had ever run setup living by the old value, with nothing failing and nobody told. `RemoveKeepingComments` is the primitive that ends that; removing a branch takes its children, which is what an explicit unset of a branch means

**v3.9.12**

Fixed:
- **A migration rewrote a project as a language it is not.** `V320` backfills `language` into configs that lack one, and its guard asked `rawConf["language"]` — but the parser returns keys as they sit in the file, so the real key is `scopes/default/language`. The lookup therefore never found one, the guard always passed, and a **nodejs** project was written back as **php**. Measured: it sent `madock cli` into a php container that does not exist, and cost half an hour looking for a defect in the service resolver instead
- It hid because it only fires when the migrations run at all — an installation with a current recorded version never reaches it, and a fresh one reaches it every time. Which means it fired precisely when somebody tried a new build against a clean `MADOCK_EXEC_DIR`, the one safe way to try a new build
- **Not a regression.** Measured against 3.9.5, which produces a byte-identical rewrite: this has been there since the migration was written
- Config files are written with a trailing newline and without the formatter's leading blank line. These files live in somebody's repository, so every write used to show up as two spurious line changes on top of the real one

Known, and not fixed here: a migration that writes a project's `.madock/config.xml` still loses the XML comments in it and reorders the keys, because the file is parsed and rendered rather than edited. The values all survive. Comments in that file are often the record of *why* a setting is what it is, so this is worth closing — it needs the writer to edit the text rather than re-render it.

**v3.9.11**

Fixed:
- **Migrations were gated by comparing versions as strings, and the first two-digit patch release breaks that.** `"3.9.10" < "3.9.8"` is **true** as a string, because `'1'` sorts before `'8'` — so an installation on 3.9.10 would have re-run the 3.9.8 migration on every command, forever. On 3.10.0 it is three migrations, not one. It would also have stayed quiet: migrations here are written to be harmless when there is nothing to do, which is exactly what would have kept anybody from noticing. `configs.CompareVersions` was already in the tree; the gate uses it now, and a test pins both the case that broke and the ordinary ones the string compare happened to get right

**v3.9.10**

Changed:
- **The new key is `nodejs/embedded/enabled`, not a bare `nodejs/embedded`.** The short form was the switch itself, and every other service in madock is an `<x>/enabled` pair — so it needed a special case in the resolver, in `service:enable`, in `service:disable` and in `service:list`. That last one is what settles the question: the listing walked the config splitting on `/enabled`, so the setting was enableable and **invisible**, which is worse than not being settable at all. It was caught by somebody asking, not by a test, and the next config walker would have missed it the same way. Shaping it like everything else deleted the special case entirely — about forty lines, and the class of bug with them
- Nothing was released with the short form: 3.9.8 and 3.9.9 are `-norelease` tags, no server carries them and no customer has the key. `service:enable nodejs/embedded` still reads exactly the same, because `nodejs/embedded` is now an ordinary service prefix rather than a special one

**v3.9.9**

Fixed:
- **The old service names still work, and say what replaced them.** `service:enable php/nodejs` is documented in four places and worked for every project, because `php/nodejs/enabled` was in the shipped defaults — so 3.9.8 would have met people with `The service "php/nodejs" doesn't exist.`, which is true and useless: it says neither that the thing moved nor where to. It is accepted now, resolves to `nodejs/embedded`, and prints the new name once. That line is the point — somebody learns the rename from the command they already type, rather than from a changelog they never opened
- `php/yarn` is aliased on the same terms, with one honest difference: it was **never** a registered service and never documented as one. It was in no service map, in no defaults, and worked only where a platform configurator happened to have written `php/yarn/enabled` — shopify, bigcommerce and sylius, three platforms out of eleven. The alias is there for whoever scripted it on one of those, not because it was a supported name
- Neither alias is permanent. They are cheap while the old name is still in people's fingers and in their scripts, and they come out when it is not
- **`service:list` could not see a setting that is itself the switch.** It walked the config splitting on `/enabled`, so `nodejs/embedded` was enableable and invisible — which is worse than not being enableable at all. It is listed now, and the scope filter moved ahead of the check so an override does not list the same service twice

**v3.9.8**

Changed:
- **Node stopped being PHP's business: `php/nodejs/enabled` is now `nodejs/embedded`.** The old name said a runtime belongs to the language beside it, and it does not — a Python service with a JavaScript front end, or a Go one with an admin panel, needs exactly the same thing, and until now there was no way to ask for it. Half the design was already general: the version has always lived at `nodejs/version` and the php snippet read it, so only the switch was wrong. The snippet moved from `snippets/dockerfile/php/nodejs` to `snippets/dockerfile/common/nodejs` and is now included by the python, ruby and golang images as well — every one of those base images is Debian or Ubuntu, so the same nodesource install works in each
- **`php/yarn/enabled` is now `nodejs/yarn/enabled`**, and that key was never declared at all: no default carried it, three platform configurators set it, and one template read it, while a real `nodejs/yarn/enabled` sat unused in the defaults
- `service:enable php/nodejs` was documented and worked by accident — it was in no service map, and the lookup found it only because `php/nodejs/enabled` happened to exist. `service:enable nodejs/embedded` (or `embedded-node`) is the deliberate replacement: a service map entry for a setting that is itself the switch rather than an `<x>/enabled` pair
- **The rename carries itself.** The migration moves the key in the installation's config, in the global project defaults, in every project's registry config, in each project's own `.madock/config.xml` — the one file no command may write, where a migration is the single exception — and in any template a project copied under `.madock/docker/`. Missing one of those is silent in the worst way: the key no longer exists, the renderer answers it as false, node stops being installed, and it surfaces much later as a build with no npm. Every scope in a file is migrated, not only `default`, and a file with nothing to migrate is not rewritten at all
- Two golden cases were added, because none existed with node turned on: the whole half of the php image that installs node was rendered by nothing and compared against nothing. One covers node in the php image, the other node in a python image — the case the rename exists for

**v3.9.7**

Fixed:
- **The guard added in 3.9.6 covered `prune`, and `prune` is not destructive.** It is `docker compose down` for the current project: containers and the network go, the volumes stay, the images stay, the project directory and its registry entry are untouched, and `madock start` puts it all back. Guarding it obstructed without protecting anything — and inconsistently, since `stop` takes the same site down with nothing in front of it. Only `prune --with-volumes` is covered now, which is `down -v --rmi all`: the data volumes and the images, with nothing to bring the database back. `project:remove` is unchanged

**v3.9.6**

Added:
- **`allow_destructive_commands`, the one setting a project cannot reach.** `project:remove` ends in a recursive delete of the project directory and `prune` — which sounds like tidying — is `docker compose down` for the current project, with `--with-volumes` its data volumes and images as well. Neither had anything in front of it but a `--force` flag. The setting sits at the **top level** of `~/.madock/config.xml`, outside `<scopes>`, and that placement is the feature: everything under `<scopes>` is overridable by a project's own `.madock/config.xml` and writable by `config:set`, so a guard put there would be switchable by the very thing it protects against. A copy of the key in a project's config, or inside `<scopes>`, is ignored — an e2e test makes the attempt through the real binary rather than trusting the resolver
- The default stays `true`, because a laptop creates and removes projects all day and a guard that gets in the way is one people learn to switch off. A build that runs on servers ships it `false`. The installation's own file has the last word in both directions, so a machine that needs the command back does not need a different binary
- It is a guard rail and not a security control, and the refusal says so: the file is writable by the same user who runs the command. It stops a mistake, not a person

Fixed:
- **A comment in `config.xml` could make the key test report nonsense.** `TestEveryKeyIsAKeyMadockHas` reads the config with a regexp over tag names, and it had no idea what a comment was — a tag mentioned inside one was pushed onto its stack and, having no closing half, never left it. Every key after that point was then computed one level too deep, so the test said madock has no setting called `restart_policy` and listed forty more, none of them the comment that caused it. Latent until now only because the two commented-out blocks in the file (`<hosts>`, `<jobs>`) happen to be balanced

**v3.9.5**

Upgrading:
- **The shared proxy's request limits become limits.** `proxy/rate_limit` defaulted to 1000 requests a second per address with a burst of 2000, which is not a limit but a permission — it was written to catch a request loop, and the comment in the code said so. The default is now 50 with a burst of 200: an asset-heavy page still loads in one go, while one address can no longer occupy the machine. It remains per address and therefore does nothing against a distributed flood; nothing on this side of the wire does
- **`client_max_body_size` was 2G, hard-coded in every server block.** That is an upload nobody makes through a browser and a cheap way to hold workers and disk. It is `proxy/max_body_size` now, defaulting to 128M, and a project that genuinely needs more sets its own

Added:
- **`proxy/conn_limit`, the half of resource exhaustion nothing answered.** A request that never finishes spends no rate at all, so a few hundred slow connections hold every worker the proxy has while staying under any per-second limit. 100 simultaneous connections per address by default, where a browser needs six to eight
- **`proxy/livereload/publish` and `proxy/vite/publish`, both on by default.** The shared proxy publishes LiveReload on 35729 and Vite on 5173 as fixed numbers, so they fall outside the 17000-19999 range the firewall guard closes — and they are published whether or not anything can serve them, since Vite needs nodejs a project may not run. On a laptop that is the point of them; on a server it is a development server answering the internet, which is where one was found. `publish` rather than `enabled`, because that is all it does: the project still runs the tool and still publishes its own allocated port, which the guard covers. What goes away is the proxy's fixed entry point, the one that routes by Host so the same number works for every project. The neighbouring `mailpit/enabled` means something else — there it decides whether a container exists at all

**v3.9.4**

Fixed:
- **An installation could stop receiving templates altogether, and look healthy doing it.** The guard added in 3.9.3 skips extraction when the installation directory holds a `go.mod`, on the reasoning that such an install is a clone and git delivers `docker/`. That is true of madock and false of an installation that imports it: such an install directory is a clone with `go.mod` at the root, but its `docker/` is in `.gitignore` on purpose, because the assets belong to the imported module and arrive by extraction. So extraction switched itself off in the one installation where nothing else brings the templates in, and the tree stopped moving — measured on the development install, `.embedded_version` read **3.6.7** against a **3.9.3** module, with 47 templates still written in the syntax the engine replaced in 3.9.1. Nothing announced it, because the renderer converts the old syntax on the fly and warns: every command worked, from templates two years old. A customer install, being a bare binary with no `go.mod`, was unaffected — so the breakage was confined to the installation a layer built on madock is developed and tested on, which is the worst place for it to hide
- The test is now a file in the tree it is a statement about: `docker/embed.go`, the embed declaration. It exists wherever the templates are source, and it appears in no `//go:embed` pattern — those name asset directories — so extraction cannot write it and cannot make an extracted tree pass for a checkout. A test pins the path, because a rename would turn the guard off silently and bring back the reverted-edits defect it was written for

**v3.9.3**

Added:
- **`db/memory`, one budget that sizes whichever database engine the project runs.** The numbers used to be written into `my.cnf` by hand — `innodb_buffer_pool_size = 512M` and `innodb_log_buffer_size = 256M`, 768 MB reserved by every MySQL before it holds a single row — and there was no setting for them at all. The only way to change one was to copy the shipped `my.cnf` into a project's `.madock/docker/db/`, which is a frozen copy that then drifts from the file it was taken from, silently and for as long as nobody compares them. Measured on a demo server: two `mysqld` holding 732 and 409 MB of 3819, with the container limits unable to reach them
- **The engines are not the same problem, which is why one number is divided rather than passed through.** MySQL takes two thirds as its buffer pool and one third as its log buffer, so the default of `768M` renders exactly the two lines that were there before — the golden `my.cnf` does not move. PostgreSQL had never been given anything and sat on its stock 128MB `shared_buffers`; it now takes a quarter of the budget there and three quarters as `effective_cache_size`, which buys no memory but tells the planner what to expect. MongoDB is the one that had to be told: left alone, WiredTiger sizes its cache from the RAM it can see, which is the **host's** and not the container's limit, so one `mongod` on a large machine quietly reserves gigabytes. It takes half the budget, with MongoDB's own 0.25 GB floor
- Templates can do the arithmetic themselves — `memShare` for a fraction of the budget in a given unit, `memShareGB` for MongoDB's bare decimal. Fractions rather than percentages so the numbers land where a person would have written them: two thirds of 768M is exactly 512M, where 67% is 514M and every generated file would differ from the one before it for no reason
- A golden fixture for MongoDB, which had none. Rendering `--wiredTigerCacheSizeGB` correctly is exactly the kind of thing that is wrong once and then wrong forever
- **`--db-type`, so a scripted setup can choose an engine.** `--db` names a version — or a repository and a version, when it carries a colon — and the engine was asked for interactively, which under `--yes` meant every scripted project got MariaDB. It also made an end-to-end test of PostgreSQL or MongoDB impossible: changing `db/type` afterwards leaves the first engine's data directory in the volume and the second refuses to start on it. Three e2e tests come with it, one per engine, each asking the running server what it actually got
- The engine flag works alongside an explicit version, which took two fixes of its own. The platform setups asked for the engine only when no version was given, on the reasoning that `--db` answers the whole question — it does not, a version says nothing about an engine. And a version carried over from the general configuration belongs to the engine that was there before: asking for MongoDB produced `FROM mongo:10.6`, the MariaDB default and a tag that does not exist, so a default from another engine's list is now dropped rather than reused

Fixed:
- **A PostgreSQL 18 project could not start at all.** The image keeps a major-version directory under `/var/lib/postgresql`, so that `pg_ctlcluster` and `pg_upgrade` can see two versions at once; madock mounted the volume at the older `/var/lib/postgresql/data`, and finding a database in what it now treats as an unused mount makes the image refuse outright. The mount follows the version now. It had been hiding behind another defect: under `--yes` the version silently stayed at the MariaDB default, and `postgres:10.6` exists, so a scripted postgres project quietly came up on a seven-year-old release rather than failing — and once the version selection was fixed, 18 is what a new project gets. A golden fixture holds the mount and an end-to-end test starts a real 18 container and asks it a query
- **A development binary reverted edited templates in the source tree.** The embedded `docker/` is extracted over the installation whenever the binary's version differs from the `.embedded_version` beside it — and for an installation made by `install.sh`, the installation *is* the clone, so the extraction writes a build-time snapshot over the working copy. A binary built before an edit therefore undoes it, silently, and `version` is enough to trigger it because the check runs before any command. Measured the expensive way: three edited database templates disappeared mid-session, and an end-to-end test then passed against the reverted files while reporting the number the engine had chosen for itself. Extraction now skips a source checkout entirely — that install gets its templates from git, and only a binary installation has no other way to get them
- **`--db postgres:16` set the repository and left the engine at MySQL.** The colon form writes `db/repository` and `db/version`, but `db/type` came from the engine question, which nobody answered under `--yes` — so the generated compose rendered the MySQL service block around a postgres image and set `MYSQL_*` on it. An explicit repository now decides the engine, being the more specific thing the user said

Fixed:
- **An argument containing shell syntax never reached the program it was meant for.** Every passthrough command — `cli`, `magento`, `composer`, `node`, `n98`, `shopware`, `claude` and the rest, twenty-one of them — joins the arguments back into one string and hands it to `bash -c` in the container. Argv arrives already split by the caller's shell with the quoting removed, so the join makes the container's shell split it a second time, by its own rules rather than the ones that were typed:

  ```
  $ madock cli node -e "console.log(process.version)"
  bash: -c: line 1: syntax error near unexpected token `('
  ```

  The parentheses never reached node. An argument was quoted only when it contained a space or an `=`, which is neither brackets, nor `|`, `;`, `&`, `*`, `>`, `$`, backticks, `#`, `~`, nor a newline — and the quoting used was double quotes, which leave `$` and backticks live, so `madock cli echo '$(id -u)'` ran the substitution instead of printing it. Values also had quote characters stripped off both ends. Every argument is now single-quoted, which is the one form that carries anything.
- Two behaviours are kept, and both are load-bearing. A single argument is still passed through untouched, because `madock cli "ls -la | grep conf"` is how a pipeline has always been run and there is no way to both quote that string and leave it a pipeline — one argument means a script, several mean argv. And `NAME=value` keeps its shape with only the value quoted: bash reads an assignment only when the `=` is unquoted, so quoting the whole word would turn `madock cli APP_ENV=dev php bin/console` into a search for a command called `APP_ENV=dev php`.
- Arguments are no longer trimmed of surrounding whitespace on the way through. A function whose job is to deliver an argument unchanged has no business editing it.
- Measured on a real container before and after, not only in tests: the reported command errors on 3.9.2 and prints the string here, `echo 'a|b' 'c;d' '$HOME' "it's"` arrives whole, `madock cli echo --json hello` still passes its flags through rather than madock eating them, and the pipeline idiom still pipes.

**v3.9.2**

Added:
- **`madock template:convert`**, for anyone keeping their own docker templates under `.madock/docker/`. An override written in the old `<<<if>>>` syntax already keeps working — it is converted as it is read — but the warning that says so could only tell people to rewrite it by hand or to run `go run ./tools/tmplconvert`, which is an answer for somebody who installed from source and no answer at all for somebody holding a downloaded binary. The command rewrites in place, reports every file, has `--dry-run`, and running it twice is a no-op. It is the same conversion the renderer applies at read time, so the two cannot drift
- **The warning now names the file on disk and the command that fixes it.** It named the template — `nginx/conf/default.conf` — which says which template and not which file: the shipped copy and the project's override are both that, and only one of them is the reader's to edit

Upgrading:
- **The default timezone for a *new* project created on an installation from source becomes UTC**, where it was Europe/Kiev. Existing projects are untouched: `setup` writes `timezone` into the project's own configuration, so every project already created carries its own value. The reason it changed is below — the two files of defaults disagreed, and this is the one key where they disagreed on a value rather than on existence

Fixed:
- **madock had two files of defaults and they had drifted apart.** `config_defaults.xml` is compiled into the binary and is the only source an installation from a downloaded release has; the `config.xml` at the repository root is what `install.sh` leaves on disk, and it is read **over** the embedded defaults. So the copy that is easiest to forget is the one with the last word — and it had been forgotten: a strict subset missing seventy-three keys, among them all of `php/sendmail`, `proxy/mailpit`, `memcached`, `artemis`, `search/meilisearch`, `permissions/umask` and every storefront block. The visible consequence was two installations of the same version disagreeing about the timezone. The root copy is now identical, and a test compares them byte for byte so they cannot drift again — bytes rather than keys, because that file is what the documentation points a user at to read the available settings, so its comments have to be current too
- **A project's configured SSH key was never offered when an agent was running.** `remote:sync:*` built the agent and `ssh/key_path` as two entries in the client's auth list, and to the protocol both answer to the name `publickey` — which is what the client marks as tried, by name. So an agent that had no key the server would accept did not fall back to the key file: it closed that path too. Measured on a live sshd, the server log held exactly one attempt, with a key from the agent, and none with the key the project had been told to use. The visible symptom was `ssh host` working while `remote:sync:media` failed on the same host, from the same machine. They are now one method, agent keys first and the key file after, so every key is tried
- **Two things that had to come with it, or the fix would have been worse than the defect.** The key file is still not read while an agent key is in play: the signer built for it finds its public half without a passphrase — from the `.pub` beside it, from the key itself when it is not encrypted, or from the cleartext public key an encrypted OpenSSH key carries inside — and reads the private half only once the server has said it would accept that key. A key whose public half cannot be found that way is not offered at all, because the handshake dereferences it before anything can check it. And an RSA key file now signs `rsa-sha2-256`: a plain signer is assumed to manage only `ssh-rsa`, which is SHA-1 and refused by every OpenSSH since 8.8, so one silent refusal would have been traded for another on the commonest key type
- The same defect was fixed earlier in an extension that replaces the whole client configuration and so was never on this path. This is the same fix for everyone else

**v3.9.1**

Upgrading:
- **The `<<<if>>>` template syntax is deprecated.** Every file under `docker/` is now a Go `text/template` with `{{{ }}}` delimiters, documented in [Customizations](docs/customizations.md). A project's own override under `.madock/docker/` written in the old syntax keeps working — it is converted as it is read — but madock names the file in a warning on every generation, and the conversion goes away in a later release. `go run ./tools/tmplconvert -dir <path>` converts a tree in place
- **Generated files move in whitespace.** Blank lines that came from the line an `{{{include}}}` tag sat on are gone, eighteen in a row at the end of a default compose file among them. Nothing about a container changes; a diff of `aruntime/projects/<name>/` after an upgrade will not be empty

Fixed:
- **golang.org/x/crypto updated to 0.52.0**, clearing seventeen advisories, worst critical. Not theoretical here: it is a direct dependency and `remote:sync` imports `ssh`, `ssh/agent` and `ssh/terminal` to pull a production database down over SSH, while two of the CVEs are exactly that code path — agent constraints not dropped when keys are forwarded (CVE-2026-39832) and key constraints not enforced (CVE-2026-39833). `x/sys` and `x/term` come along as the versions it now requires; no source change was needed
- **A project's block in the shared proxy was rendered with another project's configuration.** `proxy.conf` is built by walking every registered project, and the substitution pass was handed the name of whichever project happened to be starting — so the mftf locations in one project's server block followed a different project's setting. It follows its own now
- **A snippet that includes itself no longer spins forever.** The include pass was a regex looped "while a match remains", with no cycle detection of any kind

Added:
- **`nginx/enabled`, for a project that answers no request.** A queue worker, a bus consumer, the service that owns a shared database schema while its neighbours take their own webhooks — madock gave all of them a web server. `false` leaves out the container, the vhost, the block in the shared proxy, the name in the shared certificate and the two reserved ports. Removing the project's `<hosts>` was the obvious way to ask for this and did none of it: the container still started, and a project with no hosts has `loc.<name>.com` invented for it, so its proxy block was renamed rather than removed and the ports stayed held. The cached block is deleted rather than skipped, or the next start of any other project would put it back
- **A template can compare two values, so four settings that were never settings are gone.** `db/type_is_mysql`, `db/type_is_postgresql`, `db/type_is_mongodb` and `db/use_default_auth_plugin` were booleans computed in Go and written into the config map as though a user had set them, because the old engine's only test was "does the substituted text contain the word false" — which also meant a path or an image name containing `false` flipped a branch. Conditions are expressions now: `{{{- if and (eq .db.type "mysql") (versionLt .db.version "8.4")}}}`
- **Loops, so a compose file's indentation is not decided in Go.** The hosts used to be joined into one string with the YAML indentation of the file they were going into baked into the separator; they are a list a template ranges over
- **A template that does not parse stops the run and names the file and the line.** The old engine located a closing tag by counting openings, so one unbalanced tag — including one inside a comment — made it abandon the whole file with every conditional unresolved and write the result out anyway. That produced an nginx configuration with six server blocks where one belonged, and nothing said a word
- **Two tests over the whole template tree**: every embedded template parses, and every setting a template reads is a setting madock has. The second is what replaces `missingkey=error`, which cannot be used — a shared snippet asks about `memcached/enabled` on platforms whose configuration has never heard of memcached, so an absent key has to stay falsy. It checks all eleven platforms in a second, where a render could only ever check the one somebody happened to run

**v3.9.0**

Upgrading:
- **The front door follows the language, not every enabled runtime.** A project with php switched on beside another runtime used to render one nginx server block per runtime, all on the same listen and server_name — nginx kept the php one and warned about the rest, so the other runtime's route silently answered from php's document root. Now there is one block and `language` chooses it. If a project runs php alongside node, python, ruby or go, check which one is meant to answer
- **Static files are served `no-cache` instead of a month of `immutable`.** Only files actually present in `public_dir`, which nginx serves itself. Nothing breaks; there are more conditional requests, answered `304` with no body. An installation that wants the long cache back can override the snippet per project from `.madock/docker/snippets/nginx/`
- **Commands refuse to run outside a project.** The project name comes from the directory name, so `stop`, `cli`, `status` and the rest used to act on whatever generated files carried that name. They now say so and exit non-zero. **Scripts are what this breaks**: anything invoking madock from a wrapper directory rather than the project's own. `setup`, `project:clone`, `project:list`, `proxy:logs`, `help`, `version` and `mcp` still run anywhere

Released:
- **The first published release since v3.8.6.** Everything between the two shipped as `-norelease` tags — usable by layers built on madock, invisible to anyone who installs from a GitHub Release — so a user upgrading from v3.8.6 receives thirty-seven versions, a hundred and two commits, at once. The bump is minor rather than patch because that range is not only fixes: it adds `project:list`, `proxy:logs`, `cli --service`, the end-to-end suite that now gates every push, and it changes behaviour a project can notice — the front door follows the main service instead of every enabled runtime, static files are served `no-cache`, and commands refuse to run outside a project. The sections below stand unchanged; this entry exists because the version number is what a user sees, and a jump from 3.8.6 to 3.8.51 says nothing about the size of what arrived
- No code changes of its own beyond the version constant

**v3.8.51**

Fixed:
- **`project:list` was blind to exactly the projects it was written to find.** It listed the registry with `os.ReadDir` and kept the entries whose `IsDir()` was true — and that answers about the entry, not its target, so an entry that is a symlink to its project reported false and was dropped before anything read its configuration. On a cluster VM with four projects running, one release after the command shipped, it answered "No projects are registered in this installation": the single wrong answer that reads as good news. Symlinked entries are how an installation looks whenever a project was set up from a temporary checkout, which is also where forgotten entries come from — so `--stale`, whose whole purpose is finding what nobody remembers, could not see the likeliest cases. The predicate now stats the target, and a symlink pointing at nothing is skipped rather than reported, which is right for an entry whose directory is gone
- **Same predicate, same blindness, in `paths.GetDirs`** — and everything that walks `projects/` is built on it: the migrations from v1.4 to v2.4, `project:clone`'s name check, and the project list itself. A symlinked project silently missed a migration. Fixed in the one place, with a test for a real directory, a symlink to one, a plain file and a broken symlink

**v3.8.50**

Added:
- **`project:list`, and it says which entries are no longer real.** Three commands in an extension told the user to run it when a provider name was not found, and it did not exist. Worse, the registry drifts and nothing said so: an entry whose source directory has been deleted stays, keeps its port reservations, and keeps a server block in the shared proxy routing its hosts at containers that cannot exist. Measured on the machine this was written on: two of fifty-eight entries were in that state, both still in the generated proxy configuration, one of them holding four ports. `--stale` lists only those and exits non-zero so a script can ask; `--json` for anything that parses. The proxy generator now names them once while it writes the file, which is where the consequence is created. It reports and changes nothing: a stopped project keeps its routing on purpose, and a directory that is not there right now is also what an unmounted disk looks like — removing an entry stays `project:remove`, which refuses unless it is run from the directory the entry records

Fixed:
- **`status` printed `exit status 1` and threw away the sentence that said why.** `docker compose ps` runs through `CombinedOutput`, so docker's own error was already in hand — and `logger.Fatal(err)` reported only the exit code. That one line meant a missing compose file, a daemon that is not running, and a compose file docker refuses to parse, with nothing to tell them apart. It cost about an hour on a server and ended in looking at docker directly, which is the thing madock exists to avoid: the answer, once a diagnostic build printed it, was `open /opt/madock/aruntime/projects/shiplab-shopify-2/docker-compose.yml: no such file or directory` — a ghost project left in the registry after its source was removed, resolved and never mentioned. The path, the error and docker's output are now all in the message. The handler a few lines below, the one that parses the JSON, had always done this correctly, so it was one missed case rather than a habit
- Related, and already in 3.8.49: a command run in a directory that is not a project now says so instead of failing on generated files that happen to carry the directory's name. That covers the first of the three meanings above; this release covers the other two

**v3.8.49**

Fixed:
- **The project guard added in 3.8.48 refused the machine commands of layers built on madock.** That guard is a property of a command's definition, and a layer built on madock registers definitions madock never sees — around a hundred and ten of them in one such layer, whole families of which act on the host rather than on a project: `server:*`, `firewall:*`, `dns:*`, `disk:*`, the systemd `service:install|remove|status`, `webhook:*`, `mail:*`, `dashboard:tls:*`, `license:reset`, `init`, and the `:all` group. Measured on such a binary built against 3.8.48: `firewall:status` and `version` both answered "This directory is not a madock project", and on a server nobody stands in a project directory. `command.AddScopeResolver` lets the layer that owns those commands answer for them, as a rule rather than a list of aliases; the flag stays the fallback, so an unmarked command of madock's own is still project-scoped and a forgotten check still fails loudly. A resolver may also pin a command as project-scoped, which matters where a family is shared: the layer's `service:install` is the machine, madock's `service:enable` is a project's containers, and a prefix would have freed both

**v3.8.48**

Added:
- **`proxy:logs`.** The shared proxy is the only container with no way to read its log, and its log is the only place the reason for a 502 is written down — `madock logs` addresses a *project's* container, and the proxy is not a project. Diagnosing one meant reaching past madock to docker, which is the thing the tool exists to avoid. `--service` picks nginx or mailcatcher, `--follow` streams, `--tail` bounds it. An empty log and a healthy proxy print differently: silence is reported as "logged nothing yet" or "not running", because the two are not the same answer. It found the case it was written for within a minute — the reason a livereload port answered 502 was `connect() failed (111: Connection refused)` naming an upstream nothing was listening on
- **`cli --service <name>`.** `cli` always ran in the project's main service, and `bash --service` takes a service but no command (`-c` answers `unknown argument`), so a command in any other container was reachable only by setting `MADOCK_SERVICE_NAME`. The flag is parsed by hand and only in first position, because everything after it belongs to the container and has flags of its own — `madock cli php -v -d memory_limit=1G` still passes both through untouched. An explicit flag beats the environment variable

Fixed:
- **`project:remove` deleted the current directory on a name match alone.** The project name comes from the directory name, `--force` only checks that the caller repeated it, and the removal ends with `RemoveAll` on the directory it was run in. Nothing verified that a project by that name existed, or that this directory was its own: a leftover runtime directory with no configuration was enough to make any same-named directory look removable — and one such leftover was the madock installation itself, whose runtime `src` was a symlink back to the source tree. `project:remove --force --name madock` there would have deleted madock, its git history and every other project's configuration. Three refusals now come before anything is touched — the installation, a directory that is not the project's own (the recorded `path` disagrees), and a project with no configuration — and the list of what is about to go is printed even under `--force`
- **Commands acted on directories that are not projects.** `start` checked and refused; `stop`, `cli`, `bash`, `status`, `info`, `config`, `install`, `composer`, `snapshot:*`, `scope:*` and a dozen more did not, so in a directory whose name happened to match generated files under `aruntime/projects/`, they drove docker compose with those files. In the madock source tree — a directory called "madock" beside leftovers from a version long gone — `restart` failed with `'services[nodejs].extra_hosts' bad host name ''`, blaming a service in a project that does not exist. The dispatcher now refuses a project command outside a project, naming the leftover directory when there is one, and pointing at `setup` when there is not. Commands that belong to no project are marked `Global` (`setup`, `project:clone`, `help`, `version`, `mcp`, `proxy:logs`) — project-scoped is the default, because forgetting the flag on a global command fails loudly while forgetting a check inside a project command fails silently
- **Three platforms never shipped in a built binary.** The `go:embed` list in `docker/embed.go` is written by hand and was last touched when Saleor arrived; BigCommerce, Spree and Sylius came later. From source everything worked, because the templates are read off disk — but a released binary extracts what is embedded, so `madock start` on those platforms died with `docker config file not found: docker-compose.yml`, and Spree and Sylius are first-class entries in the defaults. A test now compares the directory against the embedded filesystem and fails when they disagree
- **One unbalanced conditional tag silently disabled every conditional in a template.** `processConditionals` finds the closing tag by counting openings, so a single unmatched `<<<if` — including one written inside a comment — made it abandon the file with nothing resolved and the result written out as-is. Measured: a generated nginx configuration with raw `<<<iffalse>>>` in it and six server blocks where one belonged. Generation now stops and names the line, and a test walks every embedded template checking the tags balance, so an author's mistake surfaces before any project renders anything
- **`Connection: upgrade` was sent on every request, not only on a WebSocket handshake.** Recreating those hop-by-hop headers is what makes a socket survive a proxy, but as a literal it also told the application that an ordinary GET was switching protocol — malformed, and refused outright by strict runtimes: workerd/Miniflare answers "invalid connection header", undici and Bun the same. The value now comes from a table, "upgrade" only when the client really asked, and nginx does not send a header whose value is empty. Same fix in the shared proxy's livereload and vite listeners, where the constant sat beside the correct map
- **The scheme was rewritten to http on every proxied request.** TLS terminates on the shared proxy; a project's nginx listens on plain 80 inside its container, so `X-Forwarded-Proto $scheme` overwrote the `https` the proxy had correctly reported. Applications then built http URLs for an https request: redirect loops, mixed content, and an OAuth `redirect_uri` Shopify refuses. The proxy's answer now wins, with `$scheme` as the fallback for a request that arrived at the published project port directly
- **The port disappeared from `Host`.** `$host` is the hostname without it, and both hops used `$host` — so an application reached on any port other than the default was told it was reached on the default one, and every absolute URL it generated pointed at port 80. Both now pass the header through, with `$host` kept as the fallback for a request that carries no `Host` at all
- **Static files were served with a month of cache and `immutable`.** The headers landed only on files actually present in `public_dir` — that is, precisely the ones somebody edits by hand — and `immutable` stops the browser revalidating even on reload, so a changed file kept serving its old copy. A long cache is right for names carrying a content hash, and that location matches every `.css` and `.js` by extension. It is now `no-cache`: the file is still stored, and an unchanged one costs a 304 with no body
- **The hidden-file rule answered 403 to ordinary URLs and missed the files it was for.** `location ~* (\.htaccess$|\.git)` is unanchored, so any URI merely containing ".git" was denied — `/media/catalog/logo.github.png` among them — while `.env` was not covered at all, and in one snippet the static-file block matched first, so `/.git/config.css` skipped the rule entirely. Replaced by one rule per template, first among the regex locations, matching a dot only after a slash and exempting `/.well-known/` so an ACME challenge stays reachable. Magento, Shopware and Sylius had no such rule at all; WooCommerce had one but no exemption, and its document root is the project root
- **One nginx server block was emitted per enabled runtime, all on the same listen and server_name.** The templates asked which services were switched on, while the project's own rule for who answers the front door is the language. So php enabled beside another runtime produced two identical listeners, nginx kept the first and warned about the rest, and the route to the application answered 404 from a document root with no index.php — silently. The front door now follows the main service, one include instead of six. `resolveMainServiceEnabled` was answering a blanket "true" for python, golang, ruby and app while every one of them is rendered into compose behind its own switch, which is how `depends_on` came to name a service the file did not contain
- **`@proxy` spoke HTTP/1.0 to the application** while the `location /` beside it spoke 1.1, so every asset not present on disk opened a new connection and a chunked response had to be delimited by closing it. It now speaks 1.1, and `X-Forwarded-Host` is sent beside the other forwarded headers
- **The php platforms told the application every request was secure.** `fastcgi_param HTTPS on` was a constant in WooCommerce, Shopware and Sylius, with `SERVER_PORT "443"` beside it in the last two — so a stand reached over plain http at its published port built https URLs, set secure cookies and redirected accordingly. HTTPS now follows the request (`off` rather than an empty value, which WordPress reads as secure), and the hardcoded port is gone: `fastcgi_params` sets it from the request
- **`worker_priority -10` never once applied, and said so twice per start.** Lowering a nice value needs `CAP_SYS_NICE`, which is not in a container's default capability set, so every proxy start logged `[alert] setpriority(-10) failed (13: Permission denied)` per worker — alert being the loudest level short of emerg, in the one log where a real fault has to be visible. The proxy ran at ordinary priority throughout. Removed rather than granted the capability: nginx here is epoll and I/O, what starves under load is php-fpm and the database, and the container-native way to express priority is a cgroup weight

**v3.8.47**

Fixed:
- **A named platform version installed the wrong Composer — on two platforms.** `setup --platform-version=2.4.8` left Composer at the default for an *unknown* version, which is the empty string: the table that knows ≥2.4.2 needs Composer 2 was read only when the version was detected from the project or came from a preset. Magento 2.4.8 under Composer 1 cannot resolve a single package, so twenty minutes of downloading ended with every package "could not be found". Shopware had the same hole one condition further along — its table was read only while PHP was still empty, so naming a version *and* a PHP version skipped it and left Composer, the database and the search engine unset. Every install driven by a script or by CI goes through exactly that flag
- **`madock setup -d` never downloaded a Medusa project.** The download runs after the containers are up, because git runs inside the node container — and starting them makes the daemon create the bind-mount sources that do not exist yet, `storefront/` among them, owned by root. The emptiness check then said "not empty" about a directory madock had just created, skipped the clone, and left the install to run against nothing: yarn had no package.json and the failure surfaced two commands later as "npm error could not determine executable to run". On a clean directory, which is the only way anybody starts. The storefront clone was skipped for the same reason and left a project with a backend and no shop. Those directories are now created by madock before the stack starts, so they belong to whoever ran it, and an empty directory is no longer mistaken for a project
- **Node dev servers ran as root, and the files they wrote could not be deleted.** The images remap their `node` user to the host uid — that is what makes files come out owned by the developer — but nothing ever switched to it, so `yarn dev` ran as root and everything it produced, `.medusa/client/` included, belonged to root inside the user's own project. `project:remove`, whose whole promise is to leave nothing behind, then stopped with "permission denied". The entrypoint now keeps root only for the part that needs it — waiting for code madock writes after the container starts — and drops to `node` for the long-running command, which is the arrangement php-fpm has always had here. Same change in the storefront image; `project:remove` reclaims ownership before deleting, for projects created by the old behaviour
- **`start --with-chown` failed on every project without PHP.** The directories to chown are declared per platform and chained into one command, and `custom` declares `/var/www/.composer` — which does not exist in an image with no PHP. The chain stopped there and took the command with it, so the flag exited 1 *after* the containers were already up. Each directory is now chowned only if it is there; a chown that genuinely cannot run still fails
- **`db:import --reset-gtid` could not work on any default project.** The flag issues `RESET MASTER`, and madock's database images run with binary logging off, so the server answers `ERROR 1186: Binlog closed` — whereupon the import stopped, having restored nothing, printing `exit status 1` with the server's own message discarded. It now says there is no GTID state to reset and carries on with the import, and the interactive "run RESET MASTER and retry" branch names the option that does work instead of dying the same way
- **`proxy:reload` reported success with the proxy stopped.** `nginx -s reload` execs inside a container that has to be running already; with it down the exec failed, the configuration on disk was not applied, and the command printed `Done` and exited 0 regardless
- **`db:info` allocated ports while describing a project.** It asked the registry for "the port, or a new one", so asking about a project that had never started reserved a port for every service it might one day run — and then printed one nothing was listening on. It now looks the port up and says "not published yet" when there is none, which is what `madock info` already did

**v3.8.46**

Fixed:
- **`db:execute` has never worked against PostgreSQL.** It ran `psql -U … -h … <db> -c <query>` and offered no password, which psql does not accept on the command line — so every query ended in `fe_sendauth: no password supplied`. `db:export` and `db:import` already passed `PGPASSWORD` and worked; this one call site did not, which is why the gap survived. Found on our own Packeton server, where the answer to any database question was to open a shell in the container by hand
- **A quote in a password, or in a query, broke the command it sat in.** The PostgreSQL paths build a shell line, and every value went into it raw: an apostrophe ended the string early and handed the rest to the shell. For `db:execute` the query is the sharper case — `WHERE name='x'` is ordinary SQL and would have been mangled. Quoting now goes through `src/helper/cli/shell`, one place with tests that hand the result to a real `/bin/sh`

**v3.8.45**

Fixed:
- **`debug:enable` reported success on projects it cannot debug.** Every debug command writes `php/xdebug/*`, so on a nodejs, python, golang or ruby project it set a value nothing reads, rebuilt the project, and finished with a tick — debugging absent, and the command that was supposed to arrange it saying otherwise. It now says the language has no debugger wired up and changes nothing. Wiring the others up is a piece of work rather than an oversight: xdebug connects out to the IDE, while Node, Python, Ruby and Go debuggers listen, so each needs a published port, an allocation from the registry, and its process started under the debugger — and Go additionally needs `SYS_PTRACE`

**v3.8.44**

Fixed:
- **`status` answered the cron question from the configuration.** It reported "Cron is running" whenever `cron/enabled` was set, which says what was asked for and not what happened — and starting cron is a command executed inside the container, which can fail. A project could have nothing on a schedule and a status that said otherwise, with the consequence surfacing whenever somebody noticed a mail or a reindex missing. It now asks the container. `--json` gains `cron_running` beside `cron_enabled`, because the two are different questions and their disagreement is the interesting case; the text says "Cron is enabled but not running" when they disagree

**v3.8.43**

Fixed:
- **`rebuild` reported success while a service it had just started was already dead.** `start` has said this for a while; rebuild did not, and rebuild is what runs when a service is enabled — the moment a new service first shows whether it can run at all. Found with an image published only for amd64: on an arm64 host the container was created, started, and killed on exec, and the rebuild finished with a tick. It now lists services that are not running, with their exit code, and points at `madock logs`. The check waits two seconds first: a container that cannot exec its entrypoint is reported as started and is gone a breath later, so asking immediately sees it running and gives exactly the answer the check exists to prevent

**v3.8.42**

Fixed:
- **`start` reported success while creating nothing.** It wakes existing containers when the configuration has not changed, and waking nothing succeeds: the command returned in a fraction of a second, said the project was started, and left the machine empty. The fallback only ran when the wake failed, which it never does. Any project whose containers were removed while its configuration stayed put was affected; a freshly cloned project always was, since `project:clone` removes them to load the copied data. `start` now creates containers when there are none to wake — and does not count the snapshot helper, which lives in the same compose project, is not a service of the project proper, and is exactly what clone leaves behind

**v3.8.41**

Fixed:
- **A removed project stayed in the proxy.** Its server block, pointing at a container that no longer existed, survived until something else happened to regenerate the file. Removal is the one moment routing should change: a stopped project keeps its block on purpose, because it is coming back and rewriting the configuration every other project is served through would be churn for nothing. The regeneration runs on behalf of a project that still exists — naming the removed one brings its registry entry and its port reservation straight back, which is how both of those were found
- **`project:clone` could not copy a running database.** It read the source's live containers deliberately, so as not to interrupt it, and the check added for snapshots then refused the torn result — so clone stopped working for any project with a database, which is every project worth cloning. The source now stands still for the copy and is read from the helper container, the same trade `snapshot:create` makes
- **`--domain-suffix` documented a form that cannot work.** The suffix usually starts with a dash, and `-s -update` is read as two flags: "missing value for -s". The help now shows `-s=-update`

**v3.8.40**

Fixed:
- **`status` reported a stack with exactly one service as empty.** Compose prints one JSON object per line when asked for a stack's status, so the count decides the shape of its output, and the parser only wrapped it into an array when it could see a `}{` boundary between two of them. With one service the bare object failed to decode into a list — and the error was discarded, so the answer was "No services found" rather than a complaint. Reported from a server where disabling mailpit left the proxy with nginx alone: `status` called the proxy empty while every site it was serving stayed up. The parser now handles none, one, many and an already-formed array, and a decode failure is said out loud instead of being turned into "nothing is running"

**v3.8.39**

Fixed:
- **Every `db:*` command authenticated as root, which a shared database refuses.** For a project's own server that is right — the client runs inside the container, root is reachable on localhost, and export needs to lock tables while import needs to create them. For a database belonging to another project the client connects over the network from a different container, and MySQL grants root to localhost only: the refusal arrives before any password is checked, as `Host '172.21.0.2' is not allowed to connect`, which reads like a network fault and is an account one. `db:execute`, `db:export` and `db:import` now use the account `shared-db:connect` created and granted. Export adds `--single-transaction` for a shared database, because a consumer is not granted LOCK TABLES and a snapshot read is the better choice on a server other projects are using anyway

**v3.8.38**

Added:
- **`php/sendmail/from`** — the envelope sender. msmtp refuses to send without one (`envelope-from address is missing`, exit 78) and there is no msmtprc in the image to hold a default, so a plain four-argument `mail()` call failed while Magento and Laravel were fine: a mail transport passes its own sender. Anyone testing their site reaches for `mail()` first, gets exit 78, and has no reason to suspect the sender is the missing part. Empty by default, because no address is right for every project and a wrong one costs more in deliverability than a clear failure does

**v3.8.37**

Added:
- **`configs.SetDefaultOverride`** — a seam for builds whose answer to a setting differs from madock's own. It applies after the embedded defaults and before the user's `config.xml`, which is the only layering that works: the build chooses the default and whoever edits the file still overrides it, so turning something back on never needs a different binary. Written for mailpit, which an extension for servers disables by default — a mail interceptor with no authentication is what a developer wants and the opposite of what a server wants

**v3.8.36**

Fixed:
- **`sendmail_path` was written into php.ini whatever the configuration said**, hardcoded to mailpit's port. With mailpit disabled every `mail()` call handed the message to msmtp, which connected to a port nobody was listening on: mail did not arrive and nothing said so, because the setting looked correct and only the port was wrong. It is now written only when `php/sendmail/enabled` is on, and `php/sendmail/host` and `php/sendmail/port` point it somewhere real — port 25 on the host for a local postfix, for instance. Editing php.ini inside a running container was never an alternative: the image is rebuilt from a template and the edit goes with it, which is how a working mail configuration disappears at the next rebuild
- **Mailpit's web interface was published on every interface.** It has no authentication and shows every message every project has sent, so on a server that is everyone's mail readable by anyone who can reach the port. It now binds to loopback, and `proxy/mailpit/interface_ip` opens it deliberately for those who want it open. The SMTP port stays on every interface and has to: the php containers reach it through `host.docker.internal`, which resolves to the host gateway rather than to loopback. What arrives there is stored and never forwarded, so an open SMTP port means somebody can fill a developer's inbox, not relay through it

**v3.8.35**

Fixed:
- **The certificate fix in 3.8.34 covered half the problem.** The check sat in the branch taken when the proxy is already running, and the more common case is the other one: `restart` is a stop followed by a start, stopping the last project takes the proxy down with it, and the `conf-cache` marker survives — so nothing reissued the certificate. A project whose host was edited kept serving the old name. The host set is now compared before that branch, so both halves are covered
- **`./test/e2e/e2e.sh run -run 'A|B'`** passed the pattern into a shell unquoted, so anything after a pipe was run as a command

**v3.8.34**

Fixed:
- **A second project got a route but no certificate.** The TLS certificate covers every project at once, and it was only ever issued when the proxy started for the first time. `proxy.conf` is regenerated and reloaded on every start, so a newly added project was routed immediately — and served over HTTPS with a certificate that did not name it, which every browser refuses. It is now reissued whenever the set of hosts changes, and the proxy reloads to pick it up. Found by the end-to-end suite on the first run that started two projects
- **`setup -y` was not non-interactive.** On a machine without `certutil` the SSL step printed a question and waited on stdin, so `madock setup -y` in a provisioning script hung with nobody there to answer. The flag is read there now, and an unreadable stdin means "continue without SSL" rather than a fatal error — skipping SSL leaves a working project, installing packages nobody agreed to does not
- **A debug log that could not be written ended the command.** It was placed next to the binary, ignoring `MADOCK_EXEC_DIR`, and a failed write called `log.Fatal` — so an installation directory without write permission turned every error into `open debug.log: read-only file system` and hid the error being reported. It now goes to the installation directory, and a failure warns once on stderr

Added:
- **An end-to-end suite** in `test/e2e`: it creates a project with the real binary, starts it, asks whether it is running, talks to its database, checks the proxy serves the right certificate, and takes it down. It runs in a Lima VM rather than on the developer's machine, because the proxy stack is named in the templates rather than derived — a test that starts a project operates on the same containers your own work uses. `./test/e2e/e2e.sh up`, then `run`. See [docs/testing.md](docs/testing.md)

**v3.8.33**

Fixed:
- **On the `custom` platform the Node container's Dockerfile was generated only for PHP projects.** The `nodejs` service is rendered into docker-compose.yml whenever `nodejs/enabled` is set, whatever the language — so a Python, Go, Ruby or language-less project with Node enabled had a compose service pointing at a file nobody wrote: missing on a fresh project, and worse on an older one, where a copy left over from an earlier madock was silently built instead. It is now generated whenever the service exists, except when the language is `nodejs` — there the Node container *is* the main service, its Dockerfile already comes from the language template, and that template carries cron where the service one does not

**v3.8.32**

Added:
- **`nodejs/script` and `nodejs/script_type`** — the Node container can be told what to run instead of having it guessed. `script_type` is `auto` (a name `package.json` declares is a script, anything else is a command, and madock says which it chose), `package` (always a script — a missing one stops the container with an explanation instead of failing at exec) or `command` (always a shell command; a path to a file is a command). A script still goes through the package manager the lockfile names
- **`nodejs/browser_libs` and `php/browser_libs`** install the shared libraries a headless Chromium needs, off by default. The list is not written down: the image asks Playwright for it at build time, because the package names differ per distribution and move between releases — `libasound2` became `libasound2t64` in Debian trixie and Ubuntu 24.04, so a hand-pinned list breaks the build the day the base image is bumped. Installing them at runtime cannot work anyway: madock execs as a non-root user, so Playwright stops at a sudo password prompt, and apt's work is lost at the next rebuild

Fixed:
- **The Node entrypoint always preferred `dev`, which is the wrong process on a server.** For a Shopify app `dev` is `shopify app dev` — it prints a verification code and waits for a human. Nobody logs in, it gives up, and the container dies with it, because that command is its main process. Now `start` is preferred when `NODE_ENV` is `production`
- **`nodejs/env` replaces a hardcoded `NODE_ENV: "development"`** in the compose file. It was set that way for every project, laptop and server alike, so the entrypoint had nothing to read and libraries that branch on it were always in development mode
- **`start` no longer reports success when a container is already dead.** `docker compose up` returning zero only says the containers were created; a main process that is not a daemon is gone seconds later. Services that are not running are now listed with their exit code, and `madock logs -s <service>` is offered. Until now the only signal was the log, and nothing pointed at it — `status`, asked in between, honestly answered "running"

**v3.8.31**

Fixed:
- **The proxy.conf extension point was a single slot, and a second consumer would have silently disabled the first.** `SetProxyConfTransformer` was last-writer-wins, which is fine for one caller and a trap for two — and two is the normal case, since routing and TLS have nothing to do with each other and both need the generated file. `AddProxyConfTransformer` appends instead, transformers run in registration order each seeing the previous one's output, and a transformer returning an empty string no longer truncates the file for the ones after it. `SetProxyConfTransformer` is kept for callers that mean "this and nothing else"

**v3.8.30**

Changed:
- **`snapshot:create` stops the project's containers, copies, and starts them again.** It reads from the helper container that mounts the same volumes — the mirror of what `snapshot:restore` already did. A database's data directory copied out of a running server comes out torn: an archive that looks like a backup and may refuse to start. There is no way around that from inside the running container, so the project stands still for the length of the copy. A project that was already stopped is left stopped
- Containers are **stopped, not removed**, so coming back is a start and not a rebuild. `docker.Stop` and `docker.Start` are new for this; only `Down`, which removes them, existed before
- `project:clone` still reads the source project's live containers on purpose — cloning must not interrupt whatever the source is doing — so it accepts the risk `snapshot:create` refuses

Fixed:
- [docs/snapshot.md](docs/snapshot.md) claimed snapshots are stored in `~/.madock/projects/{name}/snapshots/`, that the database part is a dump, and that `vendor/` and generated files are excluded. The path is `{madock_dir}/projects/{name}/backup/snapshot/{snapshot_name}/`, the database part is a copy of the data directory, and nothing is filtered out of the project directory — a snapshot is the size of the project, which the old table hid

**v3.8.29**

Fixed:
- **`snapshot:create` failed on a project whose files changed while it ran.** tar exits 1 when a member was written while being read — the archive is complete, those members are not — and the command treated it as a fatal error. Worse, the shell chain was `tar -czf /tmp/x.tar.gz . && cat /tmp/x.tar.gz`, so exit 1 skipped the `cat` and produced an empty archive alongside the error. A project with its containers up rotates a log or writes a cache file, which was enough
- tar now streams to stdout instead of writing a second copy inside the container and cat-ing it, so its exit status reaches madock rather than being swallowed. Status 1 is interpreted; 2 and above stay errors, and `--ignore-failed-read` is deliberately not passed, so an unreadable file cannot arrive disguised as a changed one
- **Project files and the database data directory are treated differently, on purpose.** For the files, a changed member is expected and the snapshot is kept with a warning. For a data directory it is not survivable: those pages only mean anything together, so the archive is deleted, the run stops, and it points at `db:export` for a dump that can be relied on. Keeping it would have left something indistinguishable from a good snapshot for `snapshot:restore` to write back
- `cd` into the directory is checked separately, so a missing path cannot land in the exit-1 branch and pass off an empty archive as a complete one

**v3.8.28**

Fixed:
- **`--with-chown` and `snapshot:create` reached into a `php` container on projects that run none.** Both hardcoded the service name, so on a Node, Python, Go or Ruby project they died with `No such container` — `snapshot:create` unconditionally, `--with-chown` whenever containers had to be recreated. They now resolve the service that runs the application code. Verified on a `language: none` project, where the main service is `app`
- The rule that maps a language to its main service lived in two copies, in packages that could not import each other. It is now `configs.ResolveMainService`, and both copies delegate — the copy that did not get updated is how this bug existed at all
- **A `--db-service-name` that is not a database service is now named as such.** Only `db` and `db2` hold one; anything else used to be assumed to exist, and the user got Docker's `No such container` instead of the actual mistake. Resolvers are still asked first, so an installation that adds a database under another name keeps working
- **`db:export` from a shared database no longer calls the file `local_`.** The dump sits in this project's backup directory but holds another project's schema — and everything every other consumer keeps in it. The name now says `shared-<provider>_`, which matters before that file is restored or uploaded somewhere
- `snapshot:create` on a project whose database is shared now names the provider and says why the snapshot stops at the files

**v3.8.27**

Fixed:
- `Fingerprint` answered with the hash of the empty set for a project whose stack had never been generated. That is a stable, plausible-looking value, and `RecordApplied` would happily store it as "what the containers were built from" — after which the first real render read as a change and rebuilt a project that had only just been created. A missing runtime dir now has no fingerprint, and nothing records a non-answer
- `nodejs/major_version` survived when `nodejs/version` was empty, so a value left over from an older config decided which Node got installed while looking deliberate. The derived key is dropped when there is no source: the placeholder stays unsubstituted and the image build fails where the mistake is

**v3.8.26**

Fixed:
- **`config:set` was only picked up by `rebuild`.** The generator returned early whenever the `conf-cache` marker existed, and only `rebuild` and `project:clone` removed it, so `start` and `restart` kept the previously rendered Dockerfile. The change sat in `config.xml`, invisible to docker, and the environment ran the old one until somebody happened to rebuild. The compose files and build context are now rendered on every up — it is deterministic file IO over a few dozen templates
- **Rendering alone was not enough.** `docker compose start` reads the compose file for names, not for content: it wakes the existing containers and ignores a changed image or service definition. `start` now compares a fingerprint of the generated stack against the one the containers were created from, and recreates them when they differ, saying so first
- The fingerprint hashes the **generated files**, not the config, so a key no template reads — an SSH host, a cron flag — renders identically and costs nothing. Symlinks out of the runtime dir (the project source, `~/.composer`, `~/.ssh`) are skipped: following them would make every source edit look like a stack change
- A project with no recorded fingerprint is adopted silently rather than treated as changed, so upgrading madock does not rebuild every project on its next start
- The same early return silently ignored a newly added `docker-compose.<GOOS>.yml`, which [docker_compose_override.md](docs/docker_compose_override.md) says is picked up on every start. It now is

Changed:
- **`nodejs/major_version` has one owner.** It was written by twelve platform presets at setup, recomputed by two generators while rendering, and stored in `config.xml` where it could only go stale. It is now derived from `nodejs/version` on every config read, and `config:set nodejs/major_version` is refused with the option to set instead — it used to look accepted and change nothing

**v3.8.25**

Fixed:
- **The default OpenSearch version was `2.5`, a tag no registry publishes.** `opensearchproject/opensearch` ships `x.y.z` only, and the value goes straight into `image:` and into the data volume name, so a project that took the default failed its first `start` on the pull. Now `2.19.1`. This is not cosmetic: `service:enable opensearch` does not ask for a version, so whatever sits in the defaults is what gets pulled
- **A first-time setup overwrote the platform's version matrix with the embedded defaults.** `tools.PopulateFromConfig` exists to show a reconfigured project the versions it already runs, but it ran on new projects too — where the caller has no project config and passes the general config, which starts from those defaults. A Shopware 6.7 project came out pinned to the default OpenSearch and Elasticsearch versions instead of the 2.8.0 and 8.11.14 its matrix names. It is now a no-op outside reconfigure mode, which is set exactly when the project already has a `config.xml`

**v3.8.24**

Added:
- `src/helper/dbtarget` — one place that answers which container a database command runs in and with which host and credentials. `Register` lets an installation answer it instead, which is how a project whose database is owned by another project gets working `db:*` commands without every command learning about it

Fixed:
- `db:execute`, `db:export` and `db:import` built the container name from the current project and died with Docker's `No such container` on a project that does not run its own database. All three now go through `dbtarget`, so they follow the database wherever it lives
- `db:info` printed `host: db` and empty credentials for such a project instead of admitting there is nothing there. It now describes the real target, marks a shared one with its provider, and omits a `db2` block for a project that has no `db2`
- `--db-service-name db2` connected to `db2` with `db`'s root password and `db`'s schema name — the commands read `db/*` for credentials no matter which service was asked for. Each service's own keys are used now
- `snapshot:create` aborted on a project without its own `db` service. It skips the database and says so. A snapshot copies a container's data directory, so a database owned by another project is deliberately not included: restoring that copy would overwrite the data every other consumer of that server reads

**v3.8.23**

Changed:
- Builds against Go 1.25. The 1.23 line went out of support on 2025-08-12 and 1.24 on 2026-02-10 — Go keeps only the two newest majors alive and has no security-only tail, so both were already receiving nothing. The `toolchain` directive is gone with the bump: it named the same version as `go`, and `go mod tidy` drops it as redundant. Building now needs Go 1.25 or newer, which `GOTOOLCHAIN=auto` fetches by itself; the published binaries are unaffected

**v3.8.22**

Fixed:
- `remote:sync:db`, `remote:sync:media` and `remote:sync:file` could not use a passphrase-protected SSH key. The client never looked at `SSH_AUTH_SOCK`, so it asked for the passphrase itself and died with `operation not supported by device` wherever there is no TTY — a cron job, a hook, an agent-driven session. Plain `ssh host` works on the same host because ssh-agent holds the key, which is what made the gap easy to miss. The agent is now offered as the first auth method, with the key file kept as a fallback
- The key-file method is built lazily when an agent is present. It used to be constructed up front, which meant reading and parsing the key — and prompting for its passphrase — before the handshake ever reached the agent, so ordering the methods alone would have fixed nothing
- `AgentAuth()` is exported: an extension replaces the whole `ssh.ClientConfig` through `SetSSHConfigProvider`, so a fix confined to madock's own path would have left every installation of that extension prompting

**v3.8.20**

Added:
- `madock version` (also `madock --version`, `madock -v`) — the version was only reachable by reading the binary's own migration output before. Supports `--json`

Fixed:
- `madock <command> --help` and `-h` printed a bare "help requested by user" instead of the command's help. go-arg answers both with a sentinel error rather than output, and it was going straight to the fatal logger. Both spellings now render the same block as `madock help <command>`

**v3.8.19**

Added:
- Memcached as a first-class service, off by default: `madock service:enable memcached` / `service:disable memcached`. Container `memcached` on port 11211, reachable from the other containers by service name, not published to the host. Joins the `isolated` network in isolation mode. Included in every platform's compose file, so enabling it is never a silent no-op
- Configurable via `memcached/repository`, `memcached/version` (`1.6.39-alpine` by default, also selectable interactively or with `service:enable memcached --version`), `memcached/memory` (`-m`, 256 MB) and `memcached/max_connections` (`-c`, 1024)
- `php{version}-memcached` is installed into the PHP image only while the service is enabled, and tolerates a missing package — ondrej lags a release behind for the newest PHP versions and a hard failure there would break the image for everyone. Documented in [docs/memcached.md](docs/memcached.md)

Fixed:
- `service:enable <svc> --version` never worked: go-arg intercepts `--version` before it reaches the struct field and aborts with "version requested by user", so valkey, artemis and xdebug could only be versioned through the interactive picker. The flag is now `--service-version`

**v3.8.17**

Fixed:
- PHP image Node.js install: fail fast when the NodeSource setup script cannot be fetched instead of silently falling back to the Debian `nodejs` package (which ships without npm and broke `npm install -g grunt-cli` with `npm: command not found`). Repo setup, `apt-get update` and the install now run in one layer, with an `apt-get install -y npm` fallback and a `node -v` / `npm -v` sanity check

**v3.7.15**

Fixed:
- Add MariaDB 11.8 to setup wizard version picker (Magento 2.4.9 default, was missing)

**v3.7.14**

Fixed:
- Add PHP 8.5 to setup wizard PHP version picker (was missing despite Magento 2.4.9 defaulting to it)

**v3.7.13**

Changed:
- Setup wizard: platform picker puts Custom first, drops recommended marker — madock is multi-platform, no single choice should be highlighted
- Setup version pickers: refresh all language/runtime/service choices after platform detection
- Interactive selector: clamp box to terminal width, truncate long options so TUI doesn't wrap on narrow terminals

Fixed:
- ProcessSnippets: support nested includes, fix cron snippet
- BigCommerce Catalyst: bump default Node to 24.10.0
- BigCommerce stencil install: run global stencil-cli install as root
- Shopify laravel-shopify Download: pass --no-scripts to composer create-project
- Setup Download: run all scaffolding inside project containers (fixes code-not-mounted race)
- Shopware: init-chown, permissive umask, scheduled-task cron, messenger sidecar

**v3.7.12**

Added:
- BigCommerce platform support with 4 SDK/framework presets:
  - `--preset catalyst` (Node 22 + Catalyst monorepo) — official headless Next.js storefront. Pnpm + turbo monorepo. Install pre-installs pnpm globally in the nodejs image, clones `bigcommerce/catalyst`, runs `pnpm install` across workspaces, rewrites root `scripts.dev` to filter to `./core` with `-H 0.0.0.0` forwarded via `--` (turbo rejects bare `-H`), and parks `scripts.dev` as `scripts.dev:catalyst` so the container stays up until the user adds real store credentials to `core/.env.local` and runs `npm run dev:catalyst` (Catalyst's pre-dev `generate` step needs the store hash to fetch the GraphQL schema)
  - `--preset stencil` (Node 22 + Stencil CLI) — Cornerstone-based theme dev. Clones `bigcommerce/cornerstone`, runs `npm install`, installs `@bigcommerce/stencil-cli` globally, parks `scripts.dev` (Stencil needs interactive `stencil init` + API token entry)
  - `--preset api-php` (PHP 8.3 + MariaDB + Redis) — `bigcommerce/api` Composer SDK for backend integrations. `composer init` scaffolds pinned to `^3.3`, `composer install` (or update when no lock yet)
  - `--preset app-node` (Node 22) — `bigcommerce/sample-app-nodejs` (Express + Next.js with OAuth handshake) clone. Parks `scripts.dev` as `scripts.dev:bc` (app dev needs interactive Developer auth + ngrok tunnel)
- `madock bigcommerce <cmd>` (alias `madock bc`) — preset-aware container exec. Routes to nodejs container for catalyst/stencil/app-node, php container for api-php
- BigCommerce env writer mirrors Shopify's preset-branching: Node-only presets drop PHP/DB/Redis; PHP preset keeps full stack. Default DB name `bigcommerce` for the PHP preset, redis on by default with project-level override honored
- Auto-detection: composer.json with `bigcommerce/api` or legacy `bigcommerce/bigcommerce-api-php` → api-php preset. package.json with `@bigcommerce/catalyst-core` / `-client` / `checkout-sdk` → catalyst, with `@bigcommerce/stencil-cli` or `name=cornerstone` → stencil
- `docker/bigcommerce/nodejs/Dockerfile` pre-installs pnpm globally so the entrypoint's `pnpm dev` works without the `corepack enable` root-permission dance
- `docker/bigcommerce/nginx/conf/default.conf` swaps between FastCGI (PHP backend) and a Node-only proxy block based on `php/enabled` / `nodejs/enabled`. Node branch uses an in-block `map $http_upgrade $node_connection_upgrade` for Connection-header handling (matches the Shopify Node-preset pattern). For catalyst / stencil / app-node `main_service_port=3000`
- `MakeConfBigcommerce` materialises only the Dockerfiles the selected preset uses — Node-only presets skip PHP/DB/Redis Dockerfiles entirely. Same pattern as `MakeConfShopify`

Docs:
- `docs/bigcommerce.md` — preset matrix, install pipeline per preset, services-per-preset table, switching presets, gotchas (Missing store hash, turbo -H bug, stencil auth, app-node CLIENT_ID)
- `README.md` — BigCommerce added to supported platforms list and key features

**v3.7.11**

Shopify presets — post-tracer hardening:
- Hydrogen now renders `/` end-to-end. Two issues that fought the
  initial tracer:
  - Hydrogen's Oxygen plugin ignores user-set `server.allowedHosts`
    in vite.config.ts. Install now also patches Vite's internal
    `isHostAllowedInternal` in `node_modules/vite/dist/node/chunks/
    node.js` to short-circuit to `true`. Marker-gated so re-running
    install is idempotent. Pure dev convenience — patches
    node_modules only
  - Hydrogen's Miniflare/undici client rejects `Connection: upgrade`
    on non-WS requests ("invalid connection header"). Project nginx
    for Node-only presets now uses an in-block `map $http_upgrade
    $node_connection_upgrade { default upgrade; '' ''; }` so the
    Connection header is empty for plain HTTP and only forwarded as
    `upgrade` for genuine WS handshakes
- app-remix template clone switched from `npm init @shopify/app@latest`
  to `git clone shopify-app-template-remix` — the npm init argument
  parser changed across CLI versions in 2024 and was producing an
  empty directory. Install also parks the template's `dev` script
  (which is `shopify app dev`, an interactive Partner-CLI command)
  as `dev:shopify` and replaces `dev` with `sleep infinity` so the
  container stays up after install; users start the real dev server
  via `madock bash` + `npm run dev:shopify` (needs interactive
  Shopify Partner auth + tunnel — can't run from a non-tty container)
- laravel-shopify install now correctly rewrites Laravel 11+
  `.env` files where the DB_* lines ship commented out by default
  (Laravel switched to SQLite default in 2024). Sed patches handle
  both `^DB_*=` and `^# *DB_*=` forms
- api-php composer require pinned to `^6.0` (v7 isn't published yet
  on Packagist). Install also picks `composer install` vs `composer
  update` based on whether composer.lock exists — fresh `composer
  init` projects only have composer.json so update is correct
- `docker/shopify/php/Dockerfile` no longer hand-rolls the yarn
  install via GPG keyserver (which was failing with `gpg: keyserver
  receive failed` on every fresh build). Uses the shared
  `snippets/dockerfile/php/nodejs` snippet that installs Node + Yarn
  via npm when `php/nodejs/enabled` / `php/yarn/enabled` are set

Added:
- Shopify platform now ships with 4 SDK/framework presets so users can pick a stack at setup time instead of inheriting the legacy PHP-only default:
- Shopify platform now ships with 4 SDK/framework presets so users can pick a stack at setup time instead of inheriting the legacy PHP-only default:
  - `--preset hydrogen` (Node 22 + Remix on Vite, TypeScript) — official headless storefront, deploys to Shopify Oxygen
  - `--preset app-remix` (Node 22 + Remix + Prisma/SQLite) — official embedded Shopify App template
  - `--preset api-php` (PHP 8.3 + MariaDB + Redis) — raw `shopify/shopify-api` Composer SDK for backend integrations
  - `--preset laravel-shopify` (PHP 8.3 + Laravel + Node + MariaDB + Redis) — full Shopify App on Laravel via `Kyon147/laravel-shopify`
  Interactive preset wizard mirrors the Medusa/Saleor/Spree/Sylius flow. Aliases honored (`node` → hydrogen, `app`/`remix` → app-remix, `php`/`api` → api-php, `laravel` → laravel-shopify)
- Shopify env writer rewires the container stack per preset. Node-only presets (hydrogen, app-remix) drop PHP/MariaDB/Redis entirely — no zombie containers and no `FROM mariadb:{{{db/version}}}` build errors when the DB block is skipped. PHP presets keep the legacy full stack
- Shopify install handler dispatches per preset:
  - Hydrogen: `npm install`, patches `package.json` (adds `--host` to the `dev` script so Vite binds 0.0.0.0 instead of 127.0.0.1), patches `vite.config.ts` (adds `server.allowedHosts: true` so the project's `*.test` host doesn't trip Vite's host-header guard), then restarts the nodejs container
  - app-remix: `npm install` + `npx prisma generate && npx prisma migrate deploy` (Prisma uses SQLite by default — no DB container needed)
  - api-php: `composer install` (or `composer update` when no lock present) against a `composer init`-generated project pinned to `shopify/shopify-api:^6.0`
  - laravel-shopify: rewrites Laravel `.env` (APP_URL, DB_CONNECTION=mysql, DB_HOST=db, DB credentials from project config), `composer install`, `composer require kyon147/laravel-shopify`, `php artisan key:generate`, `migrate`, `vendor:publish --tag=shopify-config --tag=shopify-routes`
- Per-preset `DownloadShopify` scaffolders:
  - hydrogen: `npm create -y @shopify/hydrogen@latest -- --path . --quickstart --language ts --no-install-deps`
  - app-remix: `git clone --depth 1 https://github.com/Shopify/shopify-app-template-remix.git .` (the npm init argument parser changed across CLI versions in 2024 and was producing an empty directory; cloning the upstream template is the same content without the wizard step)
  - api-php: `composer init --no-interaction --require=shopify/shopify-api:^6.0`
  - laravel-shopify: `composer create-project --no-install laravel/laravel .`

Changed:
- `docker/shopify/docker-compose.yml` wraps the DB/Redis/RabbitMQ/Grafana service block in `<<<if{{{php/enabled}}}>>>` so Node-only presets don't try to build a DB image with un-substituted `{{{db/version}}}` templates
- `docker/shopify/nginx/conf/default.conf` swaps between FastCGI (PHP backend) and a Node-only proxy server block based on `php/enabled` / `nodejs/enabled`. The Node block declares an in-block `map $http_upgrade $node_connection_upgrade { default upgrade; '' ''; }` so the `Connection` header is empty on plain HTTP (Hydrogen's Miniflare/undici rejects `Connection: upgrade` on non-WS requests with "invalid connection header") and only `upgrade` for genuine WS handshakes. For hydrogen / app-remix the env writer pins `main_service_port=3000` to match the dev server upstream
- `MakeConfShopify` only materialises the Dockerfiles the selected preset actually uses (PHP, NodeJS, DB, Redis are now conditional), so Node-only presets don't ship a half-substituted db.Dockerfile that breaks `docker compose build`
- Added `nodejs.yml` snippet include to `docker/shopify/docker-compose.yml` + `docker/shopify/nodejs/Dockerfile` so the Node service has a real Dockerfile to build from

Docs:
- `docs/shopify.md` rewritten: preset matrix, install pipeline per preset, per-preset services table, switching presets, gotchas (Hydrogen Vite allowedHosts, Remix Partner auth, Laravel routes 404)

**v3.7.10**

Added:
- Sylius platform support: `madock setup --platform sylius` (PHP 8.3 / Symfony + MariaDB + Redis + Node + Yarn baked into the PHP image for Webpack Encore). `madock sylius <cmd>` runs `php bin/console <cmd>` inside the PHP container. `madock install` writes `.env.local` (DATABASE_URL with `serverVersion=mariadb-<major.minor.patch>` so Doctrine 3 doesn't reject the lockfile, MAILER_DSN, MESSENGER_TRANSPORT_DSN, SYLIUS_STORE_URL), runs `composer install`, `doctrine:database:create`, `doctrine:migrations:migrate`, `sylius:install --no-interaction`, `sylius:fixtures:load default` (channels, taxa, products, promotions, demo customers/orders/payments — always runs because the storefront 500s with "Channel could not be found!" without it), updates `sylius_channel.hostname` to the project's nginx host (Sylius resolves channels by hostname; the default fixtures use `localhost`/wildcards that don't match `*.test`), then `yarn install` + `yarn build` for the admin/shop/app Encore bundles, plus `assets:install` and cache warmup. Auto-detection via `composer.json` / `composer.lock` declaring `sylius/sylius` or `sylius/sylius-standard`. See [docs/sylius.md](docs/sylius.md)
- Sylius presets: `--preset 2` (Latest, Sylius 2.0.x / PHP 8.3 / MariaDB 11.4 / Redis 7.4 / Node 22), `--preset 1` (Stable, Sylius 1.13.x / PHP 8.2 / MariaDB 10.11 / Redis 7.2 / Node 20). Interactive preset wizard mirrors the Medusa/Saleor/Spree flow

Sylius — post-tracer hardening:
- `--sample-data` flag now toggles the fixture suite (`default` with the flag, `minimum` without). The previous build always loaded `default`, which seeded ~87 products + sample orders even when the user just wanted a bare storefront
- Admin credentials no longer hardcoded to `sylius`/`sylius` — read from the central `magento/admin_*` config (same defaults as Magento/Shopware/PrestaShop). Install hashes the password via Symfony's `security:hash-password` (Argon2id) and updates the seeded admin row in `sylius_admin_user`. Single source of admin truth across platforms
- `madock install` is now idempotent. A `.madock-installed` marker file in the project root suppresses the first-run-only `sylius:install` + `sylius:fixtures:load` steps on subsequent runs (those commands create new rows every time without checking for existing data — re-running them duplicates the catalog). Everything else (composer, migrations, channel hostname pin, admin patch, yarn, cache warmup) still runs every time so it stays in sync with the latest config. Delete the marker to force a full re-install
- `service:enable messenger` — optional Symfony Messenger consumer container (reuses the PHP image). Auto-consumes the well-known Sylius 2 transports (`main`, `payment_request`, `catalog_promotion_removal`). Override with the `SYLIUS_MESSENGER_TRANSPORTS` env var on the service
- `service:enable encore` — optional Webpack Encore watcher container running `yarn watch` against the project src. Admin/shop/app bundles rebuild on save. `WATCHPACK_POLLING=true` keeps it responsive on macOS bind mounts
- `MAILER_DSN` now points at `smtp://host.docker.internal:1025` instead of `smtp://mailpit:1025`. Mailpit runs as a shared `aruntime-mailcatcher-1` container on the host (not on per-project networks), so the in-network hostname was unreachable from the PHP container
- PostgreSQL DSN support — install handler picks the DSN scheme + serverVersion format from `db/type` config. MariaDB stays the default (`mysql://...?serverVersion=mariadb-X.Y.Z`); PostgreSQL emits `postgresql://...?serverVersion=X.Y.Z`; plain MySQL emits `mysql://...?serverVersion=X.Y.Z` without the mariadb prefix
- Elasticsearch / OpenSearch wiring honors `search/elasticsearch/enabled` / `search/opensearch/enabled` config instead of hardcoding `false`. Project-level Dockerfile generator now materialises both engine images. Enable with `madock service:enable elasticsearch` / `opensearch`
- API Platform endpoints verified: `/api/v2/shop/products`, `/api/v2/shop/channels`, `/api/v2/shop/taxons` return 200 + JSON-LD out of the box (no manual config). `/api/v2/admin/*` returns 401 without OAuth — same as upstream

Changed:
- `php/nodejs` Dockerfile snippet now installs Yarn as well when `php/yarn/enabled=true`. PHP-based platforms with Webpack/Encore pipelines (Sylius today; Shopware/PrestaShop tomorrow if they opt in) get yarn in the same image as composer instead of needing a separate container
- `service` registry expanded with `spree/sidekiq`, `spree/storefront`, `sylius/messenger`, `sylius/encore` mappings so `madock service:enable <short>` resolves correctly

**v3.7.9**

Added:
- Spree Commerce platform support: `madock setup --platform spree` (Ruby on Rails admin + auto-provisioned Next.js storefront + PostgreSQL + Redis). `madock spree <cmd>` to run `bundle exec rails <cmd>` inside the ruby container. `madock install` writes `.env` (DATABASE_URL, REDIS_URL, RAILS_ENV, SECRET_KEY_BASE, BINDING, PORT, admin credentials), pins `.ruby-version` + Gemfile.lock RUBY VERSION line to the container's actual Ruby, patches `config/environments/development.rb` with `assume_ssl = true` for nginx TLS termination, `bundle install`, `rails db:prepare`, `spree:admin:tailwindcss:build`, `spree:search:reindex`, `spree_sample:load` (211 products, 20 customers, sample orders, publishable API key). Default admin: `admin@example.com` / `spree123`. Auto-detection via `Gemfile` / `Gemfile.lock` containing `spree`. See [docs/spree.md](docs/spree.md)
- Spree presets: `--preset 5` (Spree 5.x / Ruby 4.0 / PostgreSQL 16 / Redis 7.2 / Rails 8), `--preset 4` (Spree 4.10.x / Ruby 3.2 / PostgreSQL 15 / Redis 7.0 / Rails 7.1). Interactive preset wizard mirrors the Medusa/Saleor flow
- Spree storefront auto-provisioned. `madock setup -d` clones `spree/storefront` (official Next.js 16 / TypeScript storefront) into `./storefront/` alongside the backend. `madock install` extracts the publishable key from `Spree::ApiKey` via `rails runner`, writes `storefront/.env.local` (SPREE_API_URL=http://ruby:3000, SPREE_PUBLISHABLE_KEY, NEXT_PUBLIC_SITE_URL, country/locale/store_name), and runs `yarn install`. nginx splits the public host: `/admin|/admin_user|/api|/up|/rails|/assets|/webhooks|/oauth|/cable` to `ruby:3000`, everything else to `storefront:3001`. Lazy DNS via Docker's embedded resolver (127.0.0.11) so nginx survives early boot. Storefront defaults: `spree/storefront/enabled=true`, `path=storefront`, `workdir=/var/www/html/storefront`, `country=us`, `locale=en`, `version=22.20.0` (Node), `git_url=https://github.com/spree/storefront.git`. Override any of those in `config.xml`. Set `spree/storefront/enabled=false` to fall back to backend-only nginx config (storefront URL then 301-redirects to `/admin`)
- `service:enable sidekiq` — optional Sidekiq worker container (same ruby image as backend, runs `bundle exec sidekiq` against the project's Gemfile.lock, connects to Redis at `redisdb:6379/0`)
- Smart Ruby entrypoint in the spree ruby container: waits for `Gemfile`, then for `bundle check` to pass (gem deps fully installed for current Gemfile.lock), sources `.env` right before exec, cleans up stale `tmp/pids/server.pid`, prefers `bin/rails server` and falls back to `bundle exec rails server`. Idles with a clear message when project code or deps are missing
- Smart storefront entrypoint variant for the Spree Next.js storefront: same wait-for-install-marker pattern as the Medusa storefront entrypoint, sources both `.env` and `.env.local` before exec
- `DetectFromGemfile` — Gemfile / Gemfile.lock scanner that matches `gem "spree"` declarations and `    spree (X.Y.Z)` resolved lockfile entries. Wired into the same auto-detection chain as composer / package.json / pyproject

Fixed:
- Saleor python entrypoint sourced `.env` at the wrong point. The file is written by `madock install` AFTER the container starts, so sourcing at boot found nothing — DATABASE_URL / REDIS_URL / SECRET_KEY never landed in process env and uvicorn / runserver fell back to psycopg's localhost default, serving 502. Moved `set -a; . ./.env; set +a` to right before exec, after the wait-for-deps loop has proven the install completed. Same fix pattern as the Medusa nodejs entrypoint

**v3.7.8**

Added:
- Medusa storefront is now auto-provisioned. `madock setup -d` clones `medusajs/nextjs-starter-medusa` into `storefront/` alongside the backend; `madock install` writes `storefront/.env.local` (with `MEDUSA_BACKEND_URL=http://nodejs:9000`, `NEXT_PUBLIC_MEDUSA_BACKEND_URL=https://loc.<project>.com`, default region, publishable key) and runs `yarn install` inside the storefront container, then restarts it. nginx routes `/health|/app|/store|/admin|/auth` to the backend on `nodejs:9000` and everything else to `storefront:8000` (lazy DNS via Docker's embedded resolver so nginx survives early boot). Storefront defaults: `medusa/storefront/enabled=true`, `path=storefront`, `workdir=/var/www/html/storefront`, `region=gb`, `git_url=https://github.com/medusajs/nextjs-starter-medusa.git`. Override any of those in `config.xml`. Set `medusa/storefront/enabled=false` to fall back to the single-upstream backend-only nginx config
- Medusa publishable API key seeding. `madock install` polls `/health`, reuses the publishable key bound to the default sales channel (the one `db:setup` seeds), creates and binds one if none exist, and writes `NEXT_PUBLIC_MEDUSA_PUBLISHABLE_KEY=…` into both the backend `.env` and `storefront/.env.local`. Eliminates the manual key-creation step that Medusa v2 otherwise requires for any `/store/*` request (would 400 with "A valid publishable key is required")
- Medusa starter seed auto-runs. When `package.json` defines a `seed` script (the default in `medusa-starter-default`), `madock install` invokes `yarn seed` after `db:setup` to populate the Europe region, sales channel, shipping options, and demo products — without it the Next.js storefront middleware errors out with "No regions found"

Fixed:
- Medusa `db:setup` left migration scripts pending. `madock install` previously called `db:migrate` and Medusa boot then hit `relation tax_provider does not exist` until a separate `db:migrate:scripts` run. Switched to `npx medusa db:setup --db <name>` (umbrella command that runs migrations, migration scripts, and link sync) and added an explicit container restart after install so PID 1 doesn't race the final migration scripts
- Medusa Admin "Blocked request" / 403 (Vite 5 host gate). `madock install` patches `medusa-config.ts` to add `admin: { vite: () => ({ server: { allowedHosts: true } }) }` if not already present, so the `*.test` project host loads the admin UI without manual config edits
- Backend chokidar reload loop triggered by storefront installs. Medusa's `develop.js` hardcodes the watcher ignore list and only ignores top-level `node_modules`. With the storefront cloned into `./storefront/`, every file written by `yarn install` in the storefront triggered a backend reload. `madock install` now patches `node_modules/@medusajs/medusa/dist/commands/develop.js` to inject regex ignores for `/storefront/` and any `/node_modules/` segment. The patch is idempotent and survives until the next backend `yarn install` (re-run `madock install` to re-apply)
- `medusa/storefront/public_backend_url` derivation. The host parser stores host strings as `domain.test:code` (where `code` namespaces nginx/hosts/<code>/name). Previously the storefront's `NEXT_PUBLIC_MEDUSA_BACKEND_URL` came out as `https://medusa.test:base` because we used the raw value. Now the trailing `:code` is stripped before building the URL
- Storefront entrypoint sources `.env` and `.env.local` right before exec so the Next.js dev server sees `NEXT_PUBLIC_MEDUSA_PUBLISHABLE_KEY` etc. Same wait-for-deps marker pattern as the backend entrypoint (yarn 4 install-state.gz, yarn 1 integrity, npm package-lock, pnpm modules.yaml) so the dev server starts the moment `yarn install` completes
- Backend `.env` line gluing when `medusa db:setup` rewrites the file without a trailing newline (it appends `DB_NAME=<db>`). The publishable key write now prepends `\n` so it can't end up concatenated onto the previous line

**v3.7.7**

Fixed:
- `madock setup -d -i` for Medusa and Saleor: the Node.js / Saleor python entrypoints used to `exec sleep infinity` when `node_modules` / `.venv` was missing, then `madock install` populated those folders inside the same container via `docker exec`, but PID 1 stayed asleep. The dev server never started and nginx returned 502 Bad Gateway. The entrypoint now poll-waits for deps and exec's `yarn dev` / `uvicorn` / `manage.py runserver` the moment they appear
- Medusa and Saleor `setup` controllers now honour `-d` (download) and `-i` (install) flags. Previously only Magento setup looked at them, so `madock setup -d -i -s` on a Medusa/Saleor project rebuilt containers and exited without cloning the starter or running migrations. Medusa setup clones `medusajs/medusa-starter-default`; Saleor setup clones `saleor/saleor` at the branch derived from the selected version

**v3.7.6**

Added:
- Saleor platform support: `madock setup --platform saleor` (Python 3.12 + PostgreSQL + Redis + uvicorn/runserver). `madock saleor <cmd>` to run `manage.py` inside the python container (uses `uv run` when `uv.lock` is present). `madock install` writes `.env` (SECRET_KEY, DATABASE_URL, REDIS_URL, CELERY_BROKER_URL, ALLOWED_HOSTS, PUBLIC_URL), runs `uv sync --frozen` (or `pip install` for older releases), `manage.py migrate`, and `manage.py populatedb --createsuperuser` for the default `admin@example.com` / `admin` account. Auto-detection via `pyproject.toml` / `uv.lock` / `poetry.lock` / `requirements.txt`. See [docs/saleor.md](docs/saleor.md)
- Saleor presets: `--preset latest` (Saleor 3.23 / Python 3.12 / PostgreSQL 15 / Redis 7.2), `--preset stable` (Saleor 3.20). Interactive preset wizard mirrors the Medusa flow
- `service:enable dashboard` — optional Saleor Dashboard SPA container (`ghcr.io/saleor/saleor-dashboard:3.23`), host port auto-allocated via `{{{port/saleor_dashboard}}}`, `API_URL` wired to the project nginx host
- `service:enable worker` — optional Celery worker (with beat embedded) sharing the python image, runs `celery -A saleor --app=saleor.celeryconf:app worker --loglevel=info -B`
- Smart Python entrypoint in the saleor python container: sources `.env` (Saleor reads config from `os.environ`, does NOT auto-load `.env`), detects `manage.py` + `saleor.asgi:application` and prefers `uvicorn` for ASGI, falls back to `manage.py runserver`. Idles with a clear message when dependencies are missing
- `ProxyConfTransformer` extension point (`src/helper/configs/aruntime/proxytransform/`) — lets downstream consumers post-process the fully assembled `proxy.conf` before it lands on disk. Symmetric with the existing `DockerTransformer` hook for `docker-compose.yml`. Use case: add-ons rewriting service location prefixes (e.g. suffixing `/phpmyadmin/` with a per-project hash), adding extra server blocks for cross-domain admin tools, injecting `auth_request` directives, etc. API: `proxytransform.SetProxyConfTransformer(t ProxyConfTransformer)` where `ProxyConfTransformer.TransformProxyConf(content string) string`. Default behaviour unchanged when no transformer is registered

Changed:
- `docker.Down` / `docker.Kill`: label-based fallback (`com.docker.compose.project=madock_<name>`) so containers/volumes/networks/images get cleaned even when the compose file is missing. Previously these were silent no-ops when the project state directory had already been removed
- `GetProjectName`: resolve symlinks (`filepath.EvalSymlinks`) before comparing the stored project `path` against the current working directory. On macOS `/tmp` is a symlink to `/private/tmp`, so revisiting a project through the symlinked path no longer auto-suffixes the name to `<project>-2`. Also tightens the suffix loop to actually exit on a match

**v3.7.5**

Added:
- Medusa.js platform support: `madock setup --platform medusa` (Node.js + PostgreSQL + Redis), `madock medusa <cmd>` to run the Medusa CLI inside the nodejs container, `madock install` scaffolds `.env` + runs `db:migrate` + creates an admin user. Auto-detection via `package.json` (`@medusajs/medusa` or `@medusajs/framework`). Default versions: Node 20.18, PostgreSQL 16.4, Redis 7.2, Yarn 4.5. See [docs/medusa.md](docs/medusa.md)
- Medusa setup presets: `--preset latest` (Medusa 2.x: Node 22, Postgres 17, Redis 7.4), `--preset stable` (Medusa 2.0 baseline), `--preset legacy` (Medusa 1.x: Node 18, Postgres 14, Redis 7.0). Interactive preset wizard in `madock setup --platform medusa` mirrors the Magento flow
- `service:enable meilisearch` — Meilisearch as an opt-in search engine container across all platforms (`getmeili/meilisearch:v1.11.3`, master key `masterKey`). Wired into the Medusa compose template
- `service:enable storefront` — optional Next.js storefront container for Medusa v2. Mounts the project's `<project>/storefront/` folder into `/var/www/storefront`, internal port 8000, host port auto-allocated via `{{{port/storefront}}}`. Env vars wire `MEDUSA_BACKEND_URL` to the internal `nodejs:9000`. Configurable via `medusa/storefront/*` keys in `config.xml`

Changed:
- Port allocator now also probes the host (`net.Listen`) and consults `docker inspect HostConfig.PortBindings` for every running and stopped container before handing out a port. The registry remains the primary source of truth; the extra probes defend against ports that something outside madock claimed (other docker stacks, leftover containers, non-docker listeners)
- Default DB credentials changed from `magento`/`magento`/`magento` to DDEV-style `db`/`db`/`db` (`db/root_password` stays `password`). Affects new projects only; existing projects keep their stored values
- New V375 migration backfills `db/user`/`db/password`/`db/database` = `magento` for projects whose `config.xml` relied on the previous embedded defaults, so their Docker volumes and DB users keep working after the upgrade
- Default `timezone` switched from deprecated `Europe/Kiev` to `UTC`. IANA renamed `Europe/Kiev` to `Europe/Kyiv` in tzdata 2022b; UTC is the standard server default and avoids DST surprises in logs. Existing projects keep their stored timezone
- Shared nginx `proxy.conf` no longer hardcodes upstream port `3000`. It now uses `{{{main_service_port}}}`, resolved per platform from the project config (Medusa env writer sets it to `9000`; existing custom/nodejs projects fall back to `3000`, matching the old behaviour)

**v3.7.4**

Added:
- Magento 2.4.9 support: PHP 8.5 + Xdebug 3.5.0, MariaDB 11.8, RabbitMQ 4.2, Valkey 9.0.0. OpenSearch 3.0.0 was already wired. Composer stays on the `"2"` major (ondrej apt resolves the latest 2.9.x). Project and proxy nginx bumped to 1.28
- ActiveMQ Artemis 2 as an opt-in service. Enable with `madock service:enable artemis` — wired on all platforms (magento2, shopware, prestashop, woocommerce, shopify, custom). Defaults: `apache/activemq-artemis:2.42.0`, user/password `artemis/artemis`. Not part of the `setup` wizard
- `service:enable --version <ver>` flag. For services that have a version (currently `valkey`, `artemis`, `xdebug`), enable prompts an interactive version picker (same selector as `setup`) unless `--version` is given, then persists `<service>/version` to the project config

Changed:
- `setup` wizard no longer prompts for Valkey version. The Valkey container stays opt-in via `service:enable valkey [--version <ver>]`, matching the new pattern. Existing `<valkey>` config blocks remain unchanged
- `project:clone` now requires `--domain-suffix` / `-s`. The suffix is inserted before the TLD dot of each cloned host (e.g. `shop.test` + `-update` → `shop-update.test`), so the proxy nginx no longer aborts the clone with "Duplicate domains found" right after copying the source config
- PHP 8.5 build support: `php8.5-opcache` and `php8.5-xmlrpc` (not shipped as separate packages by ondrej PPA) are now installed in their own optional `apt-get` lines that tolerate a missing package. The pecl mcrypt skip branch in the php Dockerfile snippets now covers PHP 8.4 and any newer version (`>= 8.4`) instead of being hardcoded to 8.4 only
- `setup --preset` list: new `Magento 2.4.9 (Latest)` preset (PHP 8.5, OpenSearch 3.0, MariaDB 11.8, RabbitMQ 4.2, Valkey 9.0.0). The previous "Latest" entry for 2.4.8 is relabelled to `(Previous)`
- `patch:create` now detects `cweagans/composer-patches` major version from `composer.lock` and writes the matching format: v1 keeps the existing `"vendor/pkg": { "Title": "path" }` map, v2 writes the new `"vendor/pkg": [ { "description": "Title", "url": "path" } ]` array-of-objects shape. Applies to `extra.patches` in `composer.json` and to `patches.json`

Fixed:
- Fix `host not found in upstream "php_without_xdebug:9000"` nginx error caused by the `<<<if{{{main_service_enabled}}}>>>` block in `nginx.yml` always being stripped — `main_service` and `main_service_enabled` placeholders are now substituted before `ReplaceConfigValue` runs `processConditionals`, so the conditional sees the concrete value (`true`/`false`) instead of an unresolved placeholder. Without this fix the `depends_on: php` block in nginx was always removed, letting nginx start before `php_without_xdebug` and fail upstream DNS resolution. Affects all projects on 3.7.2/3.7.3, regardless of `php/enabled` value ([#40](https://github.com/faradey/madock/issues/40))
- Unlock the ImageMagick PDF coder in php Dockerfile snippets — default Debian/Ubuntu `/etc/ImageMagick-6/policy.xml` blocks PDF reads, which breaks Imagick-based PDF preview generation in PHP apps (e.g. Magento label rendering). The `rights="none" pattern="PDF"` policy is now switched to `rights="read|write"` during image build

**v3.7.3**

Fixed:
- Fix `host not found in upstream "php_without_xdebug:9000"` nginx error after upgrading to 3.7.2 with `php/enabled=false` and `php/xdebug/enabled=true` — nginx confs in all platform templates now gate the `fastcgi_backend_xdebug_true` upstream on the same dual condition (`php/enabled` AND `php/xdebug/enabled`) used by the `php_without_xdebug` compose snippet ([#40](https://github.com/faradey/madock/issues/40))

**v3.7.2**

Fixed:
- Fix `service "nginx" depends on undefined service "php"` and `service "php_without_xdebug" depends on undefined service "php"` errors when project config lacks `php/enabled` — nginx `depends_on` is now gated by a new `main_service_enabled` placeholder, and the `php_without_xdebug` snippet now requires both `php/enabled` and `php/xdebug/enabled` ([#40](https://github.com/faradey/madock/issues/40))
- Use full `php bin/magento cache:flush` instead of the `c:f` shorthand inside `madock c:f` to avoid Symfony console ambiguity in setup-only mode

Changed:
- V366 migration now also covers `woocommerce` and `shopify` platforms
- New V372 migration backfills `php/enabled=true` for projects upgraded from versions in the 3.6.7..3.7.1 range, which the V366 trigger (`< 3.6.7`) had missed

**v3.7.1**

Fixed:
- Fix nodejs language Dockerfile build failure: `chown 501:20 /var/www` failed because `node` base image has no `/var/www` directory — `mkdir -p /var/www` added before chown
- Suppress noisy `cron: unrecognized service` stderr from cron stop probe — `service cron status` now runs silently when used as availability probe

Added:
- Cron support in nodejs language container: `apt-get install -y cron` added to nodejs Dockerfile, enabling `cron.enabled=true` and `cron/jobs/*` for nodejs-only projects

**v3.7.0**

Added:
- `madock mcp` — built-in MCP (Model Context Protocol) server for AI assistants (Claude Code, Cursor, VS Code). Provides 30 tools: container lifecycle, configuration, database operations, service management, Composer/Magento CLI, remote sync, and more. See [docs/mcp.md](docs/mcp.md)
- WooCommerce platform support: `madock setup --platform woocommerce`, WP-CLI via `madock wp`, auto-detection by `wp-config.php`
- JetBrains IDE plugin: [Madock Integration](https://plugins.jetbrains.com/plugin/31208-madock-integration)

**v3.6.9**

Added:
- `--quiet` / `-q` flag available on all commands — suppresses Docker build/pull output (useful in JediTerm and other IDEs to avoid flood output). Affects `start`, `rebuild`, `setup`, `debug:enable`, `debug:disable` and any other command that triggers Docker operations
- `db:import` now detects MySQL `GTID_PURGED cannot be changed` errors and offers an interactive resolution: run `RESET MASTER` (or `RESET BINARY LOGS AND GTIDS` on MySQL 8.4+) and retry, or retry with GTID statements stripped from the dump on the fly
- `--reset-gtid` flag for `db:import` to perform the GTID reset automatically before import (useful for CI/scripts)
- `db:import` now detects MySQL `ERROR 1062 Duplicate entry` errors and offers to retry the import in force mode (`-f`) so duplicate-row errors are skipped instead of aborting

Fixed:
- `db:import` now restores `FOREIGN_KEY_CHECKS=1` even when the import fails
- `db:import` stderr is now captured for analysis while still being streamed to the terminal

**v3.6.8**

Changed:
- Rename `DockerSecretsInjector` interface to `DockerTransformer` — more general name for the Docker file transformation hook, backward-compatible `SetSecretsInjector` wrapper retained

**v3.6.5**

Fixed:
- Fix search engine config not applied when using presets — setup controllers now pass search engine type to project config generators
- Remove trailing slash from root path variables in nginx configs
- Use host-gateway instead of outbound IP for container host resolution — removes unreliable `GetOutboundIP()` UDP dial, uses Docker's built-in `host-gateway`
- Bump version.go to 3.6.5 (was stuck at 3.6.1 since v3.6.2–v3.6.4)

**v3.6.1**

Fixed:
- Fix `MADOCK_USER` environment variable not working with `madock bash` — the bash controller now respects env overrides via `GetEnvForUserServiceWorkdir`

**v3.6.0**

Changed:
- Move database credentials from Dockerfile ENV to docker-compose environment — passwords are no longer baked into Docker image layers (visible via `docker history`), instead passed at runtime through docker-compose environment variables. Affects mysql, postgresql, mongodb, and db2 services.

**v3.5.9**

Fixed:
- Fix db/type migration not running for users upgrading from v3.4.0+ — migration was guarded by `< "3.4.0"` and version.go was not bumped, so the migration never executed for existing users
- Bump version.go to 3.5.9

**v3.5.8**

Added:
- v3.4.0 migration: adds `db/type` field to existing project configs based on `db/repository` (mysql, postgresql, mongodb)
- Sync `config_defaults.xml` with `config.xml`: add `db/type`, `db/pgadmin`, `db/mongo_express` defaults

**v3.5.7**

Fixed:
- Fix remaining `.madock/config.xml` write paths — `SetEnvForProject` (setup) and `GetCurrentProjectConfigPath` (scope:set/add) now correctly write to `projects/<projectname>/config.xml`

**v3.5.6**

Added:
- Mailpit (mailcatcher) is now a toggleable service — disabled via `madock service:disable mailpit --global`, enabled by default for backward compatibility

Changed:
- `.madock/config.xml` is now read-only for madock — all automatic config changes (`service:enable/disable`, `config:set`, `debug:enable/disable`, `cron:enable/disable`) write to `projects/<projectname>/config.xml` instead. This allows `.madock/config.xml` to be committed to the repository without unexpected modifications on servers

**v3.5.5**

Fixed:
- Fix nodejs version in PHP container ignoring project config — `customPhpConfig` used `generalConf` directly instead of `GetOption`, always defaulting to 18.x regardless of project settings

**v3.5.4**

Added:
- `llms.txt` — structured context file for AI agents (Claude Code, Cursor, Copilot) with full command reference, config format, and architecture overview

**v3.5.3**

Fixed:
- Fix XML config parser losing data when adding keys to empty scope — `<default></default>` (empty element) blocked `SetParam` from writing nested keys. Now empty leaf nodes are promoted to branch nodes when nested keys are added.

**v3.5.2**

Added:
- Embed `docker/` and `scripts/` into the binary via `go:embed` — the binary is now self-contained
- Auto-extract embedded assets to disk on first run or version change (`.embedded_version` marker)
- `src/helper/embedded` package with `ExtractIfNeeded()` for version-aware asset extraction

**v3.5.1**

Added:
- Per-option confirmation in setup reconfigure mode: when re-running `madock setup` on a project with existing config, each option shows "Current: X — Change? [y/N]" instead of re-asking everything from scratch
- `PopulateFromConfig` helper to fill ToolsVersions from existing project config
- `SetReconfigure` flag to enable/disable reconfigure mode in setup tools
- `Language()` now accepts current value parameter for correct display in reconfigure mode

Changed:
- `SelectInteractive` shows "Change?" confirmation in reconfigure mode, skipping selector if user declines
- `hostsCustom` in custom platform converted to use `SelectInteractive` for consistent reconfigure behavior
- All platform setup handlers (Magento, Custom, Shopware, Shopify, PrestaShop) call `PopulateFromConfig` before interactive questions

**v3.4.0**

Added:
- PostgreSQL support: docker-compose snippet, Dockerfile, `db:export` via `pg_dump`, `db:import` via `psql`, `db:info` with type display
- MongoDB support: docker-compose snippet, Dockerfile, `db:export` via `mongodump`, `db:import` via `mongorestore`
- Database engine selector in `madock setup`: MariaDB, MySQL, PostgreSQL, MongoDB
- `db/type` config key for explicit database type (`mysql`, `postgresql`, `mongodb`) with auto-detection from `db/repository` for backward compatibility
- Template flags `db/type_is_mysql`, `db/type_is_postgresql`, `db/type_is_mongodb` for conditional docker-compose/Dockerfile sections
- pgAdmin service (`db/pgadmin`) for PostgreSQL admin UI
- Mongo Express service (`db/mongo_express`) for MongoDB admin UI
- `remote:sync:db` support for PostgreSQL (`pg_dump`) and MongoDB (`mongodump`)
- `DbType` field in `ToolsVersions` struct
- Version selectors: MySQL (9.2, 9.1, 8.4, 8.0), PostgreSQL (17, 16, 15, 14, 13), MongoDB (8.0, 7.0, 6.0, 5.0)

Changed:
- `db:export`, `db:import`, `db:info` commands now dispatch by database type from config
- All platform env writers set `db/type` and `db/repository` based on selected engine
- `MakeDBDockerfile` skips `my.cnf` generation for non-MySQL databases
- `db.yml` docker-compose snippet wrapped in `<<<if{{{db/type_is_mysql}}}>>>` conditional

**v3.3.0**

Added:
- Exported `GetDefaultConfigXML()` in `configs` package — returns raw embedded config defaults for config layering in extensions
- Exported `version.Version` constant in `src/version/` package so downstream consumers can read the madock version without hardcoding it
- Tests for `GetOriginalGeneralConfig()` merge behavior (embedded-only, file-over-embedded, empty-value gap-fill)

Changed:
- `main.go` uses `version.Version` instead of local `appVersion` var
- `<<<else>>>` support in template engine for conditional blocks (`<<<if>>>...<<<else>>>...<<<endif>>>`)
- Centralized service credentials in `config.xml` for RabbitMQ, Grafana, Redis, Valkey, Elasticsearch, OpenSearch
- Auth config blocks (`auth/enabled`, `auth/user`, `auth/password`) for Grafana, Redis, Valkey, Elasticsearch, OpenSearch
- Secret key registration for all new service passwords
- RabbitMQ docker snippet now uses `{{{rabbitmq/user}}}` and `{{{rabbitmq/password}}}` placeholders instead of hardcoded `guest:guest`
- Grafana docker snippet uses `<<<if>>><<<else>>>` conditional for anonymous vs credential-based auth
- Grafana RabbitMQ exporter uses config placeholders for RabbitMQ credentials
- MySQL exporter config uses `{{{db/root_password}}}` placeholder instead of hardcoded password
- Migration guide for PWA Studio projects to custom+nodejs platform
- Snippet-based Dockerfiles for all languages (Python, Go, Ruby, Node.js, None) using reusable common snippets
- Common Docker snippets: `header-ubuntu`, `cron`, `mkdir`, `chown`, `cleanup`, `footer`
- `php/enabled` conditional guard for PHP services in docker-compose
- Dynamic `depends_on` in nginx with `{{{main_service}}}` placeholder
- Interactive version selectors for Python, Go, Ruby during `madock setup`
- Nginx snippet system (`php.conf`, `proxy.conf`) for language-specific configurations
- Migration v3.3.0 for automatic config key migration
- Moved PHP Dockerfile from `docker/custom/php/` to `docker/languages/php/`
- Renamed config key `php/timezone` → `timezone` across all platforms
- Split `nodejs/enabled` into standalone (language) and `php/nodejs/enabled` (embedded in PHP container)
- All languages now use unified fallback chain through `docker/languages/<language>/`
- Moved `<timezone>` from `<php>` to top level in default config.xml

Removed:
- PWA as a standalone platform (use custom+nodejs instead)

**v3.2.0**

Added:
- Multi-language support for custom platform: PHP, Node.js, Python, Go, Ruby, and language-less (`none`) projects
- Configurable cron jobs support for all platforms
- `info:ports` command to show allocated ports for the project
- File path argument support for `db:import` command
- JSON output support for CLI commands (`--output=json`)
- MySQL 8.4+ support, removed deprecated `db/type` config
- VPS installation script
- `xdg-utils` to base PHP image for all platforms
- Hot reload ports for Shopware storefront
- Port mappings for proxy services (Grafana, Kibana, OpenSearch Dashboards, phpMyAdmin, Selenium, Varnish)
- RabbitMQ monitoring dashboard to Grafana
- Deployment guide for Magento 2 and Shopware
- Documentation for Magento, PrestaShop, Shopware, custom cron jobs, JSON output

Refactored:
- Command registry pattern replacing switch statement in `main.go`
- Platform handler interface to eliminate code duplication
- Split `docker.go` into focused modules
- `SetXmlMap` refactored to use recursion instead of hardcoded switch cases
- Path builder utility to centralize path construction
- Replaced `panic(err)` with `log.Fatal` for proper error handling
- Reuse `removeCronJobsFromConfig` in install function

Fixed:
- `patch:create` command to work without TTY
- `cron:enable/disable` not saving config status
- Duplicate project entries in domain check
- Varnish proxy configuration
- Nginx proxy configuration issues
- Network configuration for dashboard services
- Grafana configuration for dashboards and networking

Improved:
- Instant key response for setup confirmation prompt
- Increased proxy rate limit defaults
- Verbose CLI output for Shopify cron enable/disable
- Auto-detect artisan location for Shopify cron setup
- Duplicate domain error messages now show all affected projects

**v3.1.0**

Added:
- Improved documentation for media sync, cron, snapshots, isolation, environment variables, and configuration
- Interactive setup wizard with ASCII banner, progress indicators, arrow keys navigation, styled selectors, configuration summary, inline validation, help hints, and confirmation prompts
- `proxy:reload` command for graceful nginx configuration reload without downtime
- `--yes` flag to setup command for auto-confirmation (skip prompts in CI/CD)
- `--preset` flag for quick setup with preset configurations (e.g., `magento-248`, `magento-247`)
- Auto-detection of Magento version from composer.json
- Progress indicator for database import
- On-demand port allocation system for better resource management
- Configurable proxy settings
- Timestamp to debug.log entries
- Magento 2.4.9 support with OpenSearch 3.0.0
- `shopware:bin` command for Shopware CLI operations
- Unit tests for core packages
- RabbitMQ monitoring dashboard in Grafana (queues, connections, channels, message rates)
- RabbitMQ exporter for Prometheus metrics collection
- Port mappings for Grafana, Kibana, OpenSearch Dashboards, phpMyAdmin, Selenium, Varnish

Improved:
- Nginx proxy security and performance
- Updated nginx from 1.21.4 to 1.26
- Grafana stack configuration with proper datasource UIDs for dashboard compatibility

Fixed:
- Section padding panic in setup wizard
- Non-deterministic XML config output order
- Nested conditional processing in config templates
- MariaDB exec file compatibility
- Composer install command for Shopify platform
- Various potential bugs across the codebase
- Nginx http2 directive deprecation warning (nginx 1.25+)
- Duplicate upstream and global directive errors in nginx proxy
- Varnish network connectivity with backend nginx
- Grafana subpath proxy configuration

**v3.0.0**
- Introduced a generic diff command: `madock diff --platform <code> --old <ver> --new <ver> [--path <publicDirFromSiteRoot>]`
- Added store scopes documentation split into a dedicated file `docs/store_scopes.md` and linked from README
- Added Valkey key-value DB
- Minor fixes and refactors in diff scripts (path handling and directory creation)

**v2.9.1**
- Added Magento 2.4.8 support
- Fixed the restart policy for aruntime containers

**v2.9.0**
- Added the env variable MADOCK_TTY_ENABLED (0/1). MADOCK_TTY_ENABLED is enabled by default
- Fixed SSH volume
- Fixed "install" command for prestashop platform
- Fixed docs
- Added logo
- Fixed GetRunDirPath function for outside executors
- Added php8.4 support
- Fixed incorrect version comparison for MariaDB
- Fixed arguments for the Setup command
- Fixed Magento2 install subcommands
- Fixed livereload
- Fixed apt-get to apt and added --allow-releaseinfo-change
- Added php-redis library to php installation
- Fixed RabbitMQ recommended version for Magento 2.4.7-p5 and later
- Added the restart policy

**v2.8.0**
- Added **PrestaShop** as a separate service
- Fixed "composer" command for Shopify service
- Improved custom commands and documentation

**v2.7.0**
- Fixed the creation of patches
- Fixed the cron for Shopify platform
- Fixed TODO comments
- Fixed NodeJs major version for php.Docker file
- Added http2 in the nginx configuration

**v2.6.0**
- Added Grafana as a service
- Added Grafana dashboards for Loki, Mysql and Redis
- Support for snippets in configuration files has been added. This has allowed us to eliminate repetitive code and settings.
- Added the new option `--shell` for `madock bash` command. It can be used `bash` or `sh` as a shell.

**v2.5.0**
- Added supporting of Shopware
- Fixed mailcatcher configuration with MP_SMTP_AUTH_ACCEPT_ANY and MP_SMTP_AUTH_ALLOW_INSECURE
- Fixed documentation
- Fixed the media synchronization public path
- Added --db-host, --db-port, --db-name, --db-user, --db-password as options for the remote:sync:db command

**v2.4.4**
- Fixed opensearch-dashboards
- Added new command `madock project:clone` [more](docs/project_clone.md)
- Added php/nodejs service to the php container
- Fixed documentation
- Fixed bug with the `madock cli` command
- Added custom commands [more](docs/custom_commands.md)

**v2.4.3**
- Added interactive options for the `madock setup` command
- Added an isolation mode [more](docs/isolation.md)
- Added Varnish cache [more](docs/varnish.md)
- Refactoring code


**v2.4.2**
- Support Magento 2.4.7 and Adobe Commerce 2.4.7
- Updated docker-compose version to 3.8
- Fixed DB host for the service db2
- Fixed GetActiveProjects method
- Fixed start/stop project
- Fixed db:export
- Fixed node grunt exec:<theme>
- Fixed documentation
- Added "RUN npm install -g grunt-cli" to docker file
- Fixed bug with "cache" folder
- Fixed if/else in config files
- Fixed project configuration
- Fixed Snapshot container
- Added snapshots functionality for the project
- Fixed .madock/config.xml
- Update PHP mcrypt version
- Fixed OpenSearch env variables



**v2.4.1**
- Added command scope:add to add a new scope and activate it
- Added the ability to store the madock configuration within a project in the .madock folder. To do this, you need to manually create a .madock folder and transfer configuration files and database backups to it, if necessary
- Added full support for creating patches for cweagans/composer-patches
- Added full support for creating patches for vaimo/composer-patches
- Added logger with stack trace
- Fixed the config cache
- Fixed the bug with the enable/disable services
- Fixed compatible version magerun n98 and PHP
- Fixed Adobe Cloud commands
- Fixed project path
- Fixed db:import
- Fixed bug with config.xml and the setup of a new project
- Fixed missing dir aruntime/projects
- Fixed working commands Start, Stop, Restart without internet
- Fixed madock info
- Fixed xdebug profile for PHP 7.1 or less


**v2.4.0**
- Added the new option PUBLIC_DIR in the project configuration. Each platform can have a different path of public folder therefore this option will be specified as a public folder in the container.
- Fixed host for phpmyadmin2
- Fixed mcrypt extension for PHP
- Fixed mail for CLI
- Improve command "madock c:f"
- Added --force option for the command "madock rebuild". Removes running containers without waiting for them to complete correctly and creates new containers.
- Added new library for CLI commands
- Replaced Mailhog to Mailpit
- The configuration file format would be changed from .txt to .xml. The project configuration file env.txt has been renamed to config.xml. The old configuration files have been preserved so that if you have problems with the new version of Madock, you can roll back to the old version.
- Configuration scopes for the project have been added. Now switching between configurations has become convenient and there is no need to create a copy of the project in a neighboring folder. The database is also separate for each scope.
- Added the new command "madock scope:list" for listing all scopes of the project.
- Added the new command "madock scope:set" for switching between scopes of the project.
- The commands "remote:sync:media", "remote:sync:db" and "remote:sync:file" have received an additional option "--ssh-type" which specifies the prefix of the name of the ssh settings in the project configuration. This way you can specify which ssh settings to use when executing the command.
- Added aruntime configuration caching. Now Madock will parse files less when starting and rebuilding a project.
- Added the new command "madock config:cache:clean" for cleaning Madock aruntime cache.
- Added the new command "madock open" for opening the project in the browser.
- Improve documentation of Madock

**2.2.0**
- Shopify support
- Custom PHP project support
- Relocated setup option "Specify Magento version" to top
- Added CONTAINER_NAME_PREFIX option in config. This option will allow you to run a madock project independently of other docker builds in the space with the default madock_ prefix. For already configured projects, the space will have an empty prefix to prevent projects from breaking.
- Added --ignore-table for "db:export" and "remote:sync:db" commands. Ignore the table when exporting. The specified table will not be included in the backup file. To specify multiple tables, specify this option multiple times.
- Updated OS Ubuntu for containers from 20.04 to 22.04. This will only affect those projects that will be installed after updating this build.
- Improve documentation for new commands
- Fixed some problems with NodeJs
- Fixed issue #9

Thanks @artmouse @serhii-chernenko

**2.1.0**
- Support the Magento Functional Testing Framework (MFTF)
- Fixed multiline commands

**2.0.1**
- Fixed the setup with Hosts
- Fixed the setup with the version Redis and rabbitMQ
- Fixed "madock status" command
- Fixed the DB host description

**2.0.0**
- PWA Studio as a separate service.
- Backward incompatible changes were made to the code. Code changes allow new platforms to be added in the future.
- At the moment, PWA Studio has been added as a separate service.
- There are plans to add Shopify and Shopware in the future.

**1.9.1**
- Fixed command project:remove
- Removed "restart: on-failure:3" from Elasticsearch service of docker-compose
- Installed libssh2-1-dev libssh2-1 php-ssh2 for PHP
- Removed the restart_if_failure option for the DB service of docker-compose
- Improved removing project. Now deletion is more transparent. Before execution, you will see the items that will be deleted and only after your confirmation will they be deleted.
- Fixed files permission with --with-chmod

**1.9.0**
- Added
  - Support Magento 2.4.6
  - Support sample data with the setup command
  - OpenSearch
  - Support PHP 8.2 and xdebug
  - Improved patcher for creating patches from the whole folder
  - Updated phpmyadmin version from 5.2.0 to 5.2.1
  - Increased UPLOAD_LIMIT for phpmyadmin. Now it is 2GB
  - Custom DB repository in the config
  - PHP 8.2 to the setup process
  - Xdebug profile
  - Increased PHP Max Input Vars Limit by default
  - Enabled log_bin_trust_function_creators for DB
  - New option for DB commands "--service-name DB container name. Optional. Default container: db. Example: db2"
  - Support overriding /docker/nginx/conf/default-proxy.conf
  - Command "install"
  - Support n98-magerun
  - Support the second DB
  - Support proxy as a service

- Fixed
  - Default_server for the nginx proxy configuration
  - Remove --single-transaction option from the mysqldump command
  - Remove the innodb_log_file_size option for MySQL 8.x
  - Improved elasticsearch plugins installation
  - Cron
  - Bug with the start/stop command of the proxy server
  - FOREIGN_KEY_CHECKS for the import DB
  - Project setup with Redis and rabbitMQ versions
  - Bug with the media synchronization
  - Proxy port and the starting script
  - Livereload location in nginx proxy
  - DEFINER for the DB import/export
  - Issue with permissions of .ssh folder #8

**1.8.2**
- Fixed generation env.php file with rabbitmq password

**1.8.1**
- Fixed starting the Nginx proxy containers

**1.8.0**
- Added a new command "patch:create"
- Added a new param "--name" for "db:export" and "remote:sync:db" 
- Added a new command setup:env for generating env.php file
- Changed domain .loc to .test by default
- Optimization for MariaDB 10.4
- Prune the volumes with option --with-volumes. For example Madock prune --with-volumes
- Added the ability to specify a custom repository and version of docker images when you set up the project
- Added "--with-chown" option for some commands. Reset permissions for files and folders
- Improved "db:import" command. Now, the Madock can read DB files from any folder of the Magento project. The name of the DB file must contain ".sql" in any part of the name
- Fixed the problem with the same project folder names from different locations
- Added a new command project:remove
- Added stopping proxy containers if there are no active projects
- Refactoring code

**1.7.4**
- Additional changing external IPs for containers from 0.0.0.0 to 127.0.0.1

**1.7.3**
- Changed external IPs for containers from 0.0.0.0 to 127.0.0.1
- Fixed bug with CLI options and arguments

**1.7.2**
- Fixed bug with the docker compose

**1.7.1**
- The internal command "docker-compose" was replaced by "docker compose"

**1.7.0**
- All commands are brought to uniformity. Now they match the Magento approach
- Added the support of Magento cloud
- Added the support of automatically creating composer patches
- Added the new command "cli"
- Fixed some bugs
- Some code improvements

**1.6.0**
- Added the LiveReload plugin and NodeJs  
- Added automatic start of containers after project setup 
- Added the ability to download a specific file from a remote server (for example: madock remote sync file --path app/etc/config.php)    
- Now changed project configuration is applied only after setup or rebuild commands   
- Fixed some bugs and added some improvements 

**1.5.0**
- Added new options for the setup command:    
  - --download - Download the specific Magento version from Composer to the container
  - --install - Install Magento, Shopware, etc. from the source code
- Added new command madock db info. This command prints data for connecting to the database. The output contains a port (permanent) for connecting such database programs as HeidiSQL, MySQL Workbench, and others
- Support Windows OS

**1.4.0**
- Added
  - Kibana  
  - CHANGELOG.md    
  - MADOCK_VERSION in global config.txt 
  - new functionality with services. For example: madock service phpmyadmin on  
- Fixed   
  - text of warning with DB import selecting

**1.3.0**
- For media, js, css requests it was added a new container without Xdebug. This improvement decreases load when you debug your code

**v1.2.0**
- Added a new command for displaying the status of the project   
  - madock status

**v1.1.0**
- Added support for PHP 8.1
- Added support for SSL certificates. Now you can use HTTPS in local development

**v1.0.3**
- Fixed remote sync DB

**v1.0.2**
- Added  
  - Additional logging for sync
  - Validation of project folder name  
- Fixed  
  - Mapping for the general config  
  - Remove compression for an image in png format   
  - Improve sync media files    

**v1.0.1**
- Remove the unison container for macOS

**v1.0.0**
- change docs