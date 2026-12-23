package arg_struct

import "github.com/faradey/madock/v4/src/helper/cli/attr"

type ControllerGeneralHelp struct {
	attr.Arguments
	Command string `arg:"positional" help:"Command name to show detailed help for"`
}

// The commands that embed attr.Output are the ones with a quiet mode: they
// build, pull, or take containers or the proxy up and down. The rest accept -q
// and drop it (attr.Output says why).

type ControllerGeneralSetup struct {
	attr.Arguments
	attr.Output
	Download            bool   `arg:"-d,--download" help:"Download code from repository"`
	Install             bool   `arg:"-i,--install" help:"Install service (Magento, Shopify, Shopware, etc.)"`
	SampleData          bool   `arg:"-s,--sample-data" help:"Sample data"`
	Yes                 bool   `arg:"-y,--yes" help:"Skip confirmation prompts"`
	Platform            string `arg:"--platform" help:"Platform"`
	PlatformEdition     string `arg:"--platform-edition" help:"Platform edition"`
	PlatformVersion     string `arg:"--platform-version" help:"Platform version"`
	Preset              string `arg:"--preset" help:"Use a preset of the platform, by its version or its name (e.g. '2.4.8', 'lts'); 'madock matrix --platform <platform>' lists them. A preset that matches none is refused"`
	AllowAdvisory       string `arg:"--allow-advisory" help:"Magento download only: security advisory ids Composer may install past for this project, comma-separated (e.g. PKSA-w9tt-7782-78jx). Written into the project's composer.json as audit.ignore. Never all advisories"`
	Language            string `arg:"-l,--language" help:"Primary language (php, nodejs, python, golang, ruby, none)"`
	Php                 string `arg:"--php" help:"PHP version"`
	Python              string `arg:"--python" help:"Python version (custom platform, language python)"`
	Ruby                string `arg:"--ruby" help:"Ruby version (custom platform, language ruby)"`
	Go                  string `arg:"--go" help:"Go version (custom platform, language golang)"`
	Db                  string `arg:"--db" help:"DB version"`
	DbType              string `arg:"--db-type" help:"DB engine: mariadb, mysql, postgresql, mongodb"`
	Composer            string `arg:"--composer" help:"Composer version"`
	SearchEngine        string `arg:"--search-engine" help:"Search Engine"`
	SearchEngineVersion string `arg:"--search-engine-version" help:"Search Engine Version"`
	Redis               string `arg:"--redis" help:"Redis version"`
	Valkey              string `arg:"--valkey" help:"Valkey version"`
	RabbitMQ            string `arg:"--rabbitmq" help:"RabbitMQ version"`
	Hosts               string `arg:"--hosts" help:"Hosts"`
	NodeJs              string `arg:"--nodejs" help:"Node.js version"`
	Yarn                string `arg:"--yarn" help:"Yarn version"`
}

type ControllerGeneralStart struct {
	attr.Arguments
	attr.Output
	WithChown bool `arg:"-c,--with-chown" help:"With Chown"`
}

type ControllerGeneralStop struct {
	attr.Output
}

type ControllerGeneralSnapshotCreate struct {
	attr.Arguments
	attr.Output
	Name string `arg:"-n,--name" help:"Name"`
}

type ControllerGeneralSetupEnv struct {
	attr.Arguments
	Force bool   `arg:"-f,--force" help:"Force"`
	Host  string `arg:"-h,--host" help:"Host"`
}

type ControllerGeneralServiceEnable struct {
	attr.ArgumentsWithArgs
	attr.Output
	Global bool `arg:"-g,--global" help:"Global"`
	// Not --version: go-arg intercepts that name before it reaches any struct
	// field and aborts with "version requested by user", so the flag could never
	// be read here.
	Version string `arg:"--service-version" help:"Service version (for services that support it, e.g. valkey, memcached, artemis, kafka, manticore)"`
}

type ControllerGeneralServiceDisable struct {
	attr.ArgumentsWithArgs
	attr.Output
	Global bool `arg:"-g,--global" help:"Global"`
}

type ControllerGeneralServiceRestart struct {
	attr.ArgumentsWithArgs
	attr.Output
}

type ControllerGeneralBash struct {
	attr.Arguments
	Service string `arg:"-s,--service" help:"Service name (php, nginx, db, etc.)"`
	User    string `arg:"-u,--user" help:"User"`
	Shell   string `arg:"--shell" help:"Shell. Example: bash, sh. Default: bash"`
}

type ControllerGeneralCleanCache struct {
	attr.Arguments
	User string `arg:"-u,--user" help:"User"`
}

type ControllerGeneralConfig struct {
	attr.Arguments
	Name   string `arg:"-n,--name" help:"Parameter name"`
	Value  string `arg:"-v,--value" help:"Parameter value"`
	Global bool   `arg:"-g,--global" help:"Write it to the installation's own config, where the shared proxy and other installation-wide settings are read from"`
}

type ControllerGeneralConfigUnset struct {
	attr.Arguments
	Name    []string `arg:"-n,--name" help:"Parameter name. May be given more than once"`
	Global  bool     `arg:"-g,--global" help:"Also remove it from the installation-wide config (config.xml and projects/config.xml), which every project reads"`
	Machine bool     `arg:"-m,--machine" help:"Keep the key out on this machine, even when the project's committed .madock/config.xml sets it (not available in every edition)"`
}

type ControllerGeneralDbExport struct {
	attr.Arguments
	Name          string   `arg:"-n,--name" help:"Name of the archive file"`
	DBServiceName string   `arg:"-s,--service" help:"DB service name. For example: db"`
	IgnoreTable   []string `arg:"--ignore-table" help:"Ignore db table"`
	User          string   `arg:"-u,--user" help:"Ignore db table"`
	// No Json field here: attr.Arguments already carries one. Declared twice,
	// the parser fills the embedded copy while `args.Json` reads the shallower
	// one, so the flag parsed cleanly and did nothing — db:export --json printed
	// the human output and no JSON at all.
}

type ControllerGeneralDbImport struct {
	attr.Arguments
	Force         bool   `arg:"-f,--force" help:"Force"`
	DBServiceName string `arg:"-s,--service" help:"DB service name. For example: db"`
	User          string `arg:"-u,--user" help:"User"`
	ResetGtid     bool   `arg:"--reset-gtid" help:"Reset GTID state before import (RESET MASTER / RESET BINARY LOGS AND GTIDS) to avoid GTID_PURGED conflicts"`
	StripGtid     bool   `arg:"--strip-gtid" help:"Import without the dump's GTID statements, with no prompt"`
	File          string `arg:"positional" help:"Path to database file"`
}

type ControllerGeneralLogs struct {
	attr.Arguments
	// `madock logs php` is what people type, and it used to answer "too many
	// positional arguments at 'php'" — an error about the parser rather than
	// about anything the user did wrong, on a command whose help says it shows
	// container logs. The flag stays: it is what the rest of the commands use.
	Name    string `arg:"positional" help:"Service name; the same thing --service takes"`
	Service string `arg:"-s,--service" help:"Service name (php, nginx, db, etc.)"`
	// The container's stream holds what happened since the container was
	// created, and a rebuild creates a new one. --file reads what the service
	// wrote to the persisted log instead, which is the copy that survives.
	File bool   `arg:"-f,--file" help:"Read the persisted log files instead of the container's stream"`
	Tail string `arg:"--tail" help:"With --file: how many lines from the end of each file (default 200)"`
}

type ControllerGeneralPatch struct {
	attr.Arguments
	File  string `arg:"--file" help:"File path"`
	Name  string `arg:"-n,--name" help:"Parameter name"`
	Title string `arg:"-t,--title" help:"Title"`
	Force bool   `arg:"-f,--force" help:"Force"`
}

type ControllerGeneralDiff struct {
	attr.Arguments
	Platform string `arg:"--platform,required" help:"Platform for diff (e.g., magento)"`
	Old      string `arg:"-o,--old,required" help:"OLD version or path"`
	New      string `arg:"-n,--new,required" help:"NEW version or path"`
	Path     string `arg:"-p,--path" help:"Path output directory relative to site root (default: diffs)"`
}

type ControllerGeneralOpen struct {
	attr.Arguments
	Service string `arg:"-s,--service" help:"Service name"`
}

type ControllerGeneralProxy struct {
	attr.Arguments
	attr.Output
	Force bool `arg:"-f,--force" help:"Force"`
}

type ControllerGeneralProxyLogs struct {
	attr.Arguments
	Service string `arg:"-s,--service" help:"Proxy service (nginx, mailcatcher). Default nginx"`
	Follow  bool   `arg:"-f,--follow" help:"Keep streaming new lines"`
	Tail    string `arg:"--tail" help:"Lines from the end of the log. Default 200, 'all' for everything"`
}

type ControllerGeneralPrune struct {
	attr.Arguments
	attr.Output
	WithVolumes bool `arg:"-v,--with-volumes" help:"With Volumes"`
}

type ControllerGeneralRebuild struct {
	attr.Arguments
	attr.Output
	Force     bool `arg:"-f,--force" help:"Force"`
	WithChown bool `arg:"-c,--with-chown" help:"With Chown"`
	Changed   bool `arg:"--changed" help:"Only the services whose definition or files changed; nginx reloads for a vhost edit. Everything else is left running"`
	NoCache   bool `arg:"--no-cache" help:"Build every image anew, base images pulled again, before anything is stopped. For a security fix in a package an image installs"`
}

type ControllerGeneralRemoteSyncDb struct {
	attr.Arguments
	Name        string   `arg:"-n,--name" help:"Name of the archive file"`
	IgnoreTable []string `arg:"-i,--ignore-table" help:"Ignore db table"`
	SshType     string   `arg:"-s,--ssh-type" help:"SSH type (dev, stage, prod)"`
	DbHost      string   `arg:"--db-host" help:"DB Host"`
	DbPort      string   `arg:"--db-port" help:"DB Port"`
	DbUser      string   `arg:"--db-user" help:"DB User"`
	DbPassword  string   `arg:"--db-password" help:"DB Password"`
	DbName      string   `arg:"--db-name" help:"DB Name"`
}

type ControllerGeneralRemoteSyncFile struct {
	attr.Arguments
	Path    string `arg:"-p,--path" help:"Path to file on server (from site root folder)"`
	SshType string `arg:"-s,--ssh-type" help:"SSH type (dev, stage, prod)"`
}

type ControllerGeneralRemoteSyncMedia struct {
	attr.Arguments
	ImagesOnly bool   `arg:"-i,--images-only" help:"Sync images only"`
	Compress   bool   `arg:"-c,--compress" help:"Compress images"`
	SshType    string `arg:"-s,--ssh-type" help:"SSH type (dev, stage, prod)"`
}

type ControllerGeneralProjectClone struct {
	attr.Arguments
	attr.Output
	Name string `arg:"-n,--name,required" help:"Name of the project"`
	// The value usually starts with a dash, which a separate argument cannot
	// express: `-s -update` is read as two flags and fails with "missing value
	// for -s". The help says `=` for that reason.
	DomainSuffix string `arg:"-s,--domain-suffix,required" help:"Suffix appended to each host before the TLD dot, written with an equals sign: -s=-update turns shop.test into shop-update.test. Required to avoid domain collisions with the source project"`
	From         string `arg:"--from" help:"Clone from this snapshot of the project instead of from the project as it is now. The project is not stopped or touched. A directory name, or the name given at creation (the newest one carrying it)"`
	Muted        bool   `arg:"--muted" help:"Make a copy that cannot act as its source: clone/muted is set on it, so cron is off and mail() goes to mailpit, and a persisted RabbitMQ is emptied of the source's messages"`
	NoStart      bool   `arg:"--no-start" help:"Only write the clone's files and restore its data; no container of the clone is created or started. madock start creates and starts them"`
	Path         string `arg:"--path" help:"Directory to put the clone in, as <path>/<name>, instead of beside the source. Relative to the current directory; ~/ is the home directory; missing directories are created. Refused when <path>/<name> exists and is not empty, or lies inside the source project"`
}

type ControllerGeneralStatus struct {
	attr.Arguments
	All bool `arg:"--all" help:"List stopped services too, with how they ended, and the proxy's"`
}

type ControllerGeneralVersion struct {
	attr.Arguments
}

type ControllerGeneralMatrix struct {
	attr.Arguments
	Platform string `arg:"--platform" help:"Only this platform's file (e.g., magento2). common.xml is printed either way"`
}

type ControllerGeneralInfoPorts struct {
	attr.Arguments
}

type ControllerGeneralScopeList struct {
	attr.Arguments
}

type ControllerGeneralServiceList struct {
	attr.Arguments
}

type ControllerGeneralProjectOrphans struct {
	attr.Arguments
	Remove string `arg:"--remove" help:"Remove what is left of one project, named as the list prints it. Lists it only, unless --force. Needs allow_destructive_commands"`
	Force  bool   `arg:"-f,--force" help:"With --remove: remove, rather than list what would go"`
}

type ControllerGeneralSystemDf struct {
	attr.Arguments
}

type ControllerGeneralMemory struct {
	attr.Arguments
	Name    string `arg:"positional" help:"Service name; the same thing --service takes. Every running service of the project when omitted"`
	Service string `arg:"-s,--service" help:"Service name (php, db, opensearch, nginx, varnish, ...)"`
	// A container no project owns — a test harness's own OpenSearch — has the
	// same cgroup and the same question, and docker stats is not the answer:
	// it has no peak at all.
	Container string `arg:"-c,--container" help:"Any running container by its docker name, inside a project or not"`
	Watch     bool   `arg:"-w,--watch" help:"Sample usage over time instead of once"`
	Interval  int    `arg:"--interval" default:"500" help:"With --watch: milliseconds between samples, at least 100"`
	Duration  int    `arg:"--duration" default:"60" help:"With --watch: seconds to sample for. Ctrl+C ends it earlier with the summary"`
}
type ControllerGeneralDbExecute struct {
	attr.Arguments
	DBServiceName string `arg:"-s,--service" help:"DB service name. For example: db"`
	User          string `arg:"-u,--user" help:"User"`
	Query         string `arg:"positional,required" help:"SQL query to execute"`
}

type ControllerGeneralDbInfo struct {
	attr.Arguments
	ShowSecrets bool `arg:"--show-secrets" help:"Print the passwords in full where they are withheld by default"`
}

type ControllerGeneralConfigList struct {
	attr.Arguments
	Origin bool `arg:"-o,--origin" help:"Say which file each value comes from, and what this machine keeps out"`
}

type ControllerGeneralTemplateConvert struct {
	attr.Arguments
	Path   string `arg:"positional" help:"Directory of templates to convert (default: .madock/docker in the current project)"`
	DryRun bool   `arg:"--dry-run" help:"Report what would change without writing"`
}
