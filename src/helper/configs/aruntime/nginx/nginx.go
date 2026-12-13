package nginx

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/proxytransform"
	"github.com/faradey/madock/v4/src/helper/dockertransform"
	"github.com/faradey/madock/v4/src/helper/finder"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/ports"
	"github.com/faradey/madock/v4/src/helper/setup/tools"
)

// warnedUnparsableProject dedupes the skip warning so a project with a broken
// config.xml is named once per render, not once per loop that reads it.
var warnedUnparsableProject sync.Map

// projectUnparsable reports whether a project's config.xml does not parse, and
// names it once per render when so. The proxy.conf builder reads every project's
// config; one project's unparsable file used to abort the render through
// GetProjectConfig's Fatalln — and NginxEnabledFor's — taking the start, clone
// or stop of every other project with it. The broken project is skipped; the
// rest are built.
func projectUnparsable(name string) bool {
	if err := configs2.ProjectConfigParses(name); err != nil {
		if _, loaded := warnedUnparsableProject.LoadOrStore(name, true); !loaded {
			fmtc.WarningIconLn("Skipping project \"" + name + "\" while building the shared proxy: its config.xml does not parse (" + err.Error() + "). Other projects are unaffected.")
		}
		return true
	}
	return false
}

// safeProjectConf returns a project's config for the shared-proxy render, or
// (nil, false) when its config.xml does not parse.
func safeProjectConf(name string) (map[string]string, bool) {
	if projectUnparsable(name) {
		return nil, false
	}
	return configs2.GetProjectConfig(name), true
}

func MakeConf(projectName string) {
	// The shared proxy.conf lists every project's routing, so it must be
	// regenerated on every up — otherwise a freshly added/started project never
	// appears in the proxy until a rebuild clears the cache. The per-project
	// "<name>-proxy.conf" cache (used inside makeProxy) keeps this cheap: only
	// the current project's block is re-rendered, the rest are reused.
	//
	// conf-cache absent means a full reset is wanted (first start / rebuild /
	// clone remove it): drop the per-project caches so every block regenerates
	// from scratch. The proxy.go hash gate then reloads only if proxy.conf
	// actually changed, so regenerating on an unchanged start is a no-op.
	if !paths.IsFileExist(paths.CacheDir() + "/conf-cache") {
		cleanProxyCache()
	}

	paths.MakeDirsByPath(paths.GetExecDirPath() + "/projects/" + projectName + "/docker/nginx")
	setPorts(projectName)
	makeProxy(projectName)
	makeDockerfile(projectName)
	makeDockerCompose(projectName)
}

// cleanProxyCache removes old proxy config cache files
func cleanProxyCache() {
	cacheDir := paths.CacheDir()
	if paths.IsFileExist(cacheDir) {
		cacheFiles, _ := os.ReadDir(cacheDir)
		for _, f := range cacheFiles {
			if strings.HasSuffix(f.Name(), "-proxy.conf") {
				os.Remove(cacheDir + "/" + f.Name())
			}
		}
	}
}

func setPorts(projectName string) {
	// A project without a web server publishes nothing, so reserving the two
	// ports would hold them against every other project on the machine for a
	// container that is never created.
	if !configs2.NginxEnabledFor(projectName) {
		return
	}

	// Use the new ports package - it handles everything
	// Just ensure the project is registered
	_ = ports.GetPort(projectName, ports.ServiceNginx)
}

// proxyPreamble builds everything in the shared proxy configuration that comes
// before the per-project server blocks: worker settings, the http block, and the
// directives that must exist exactly once for all projects.
//
// A function of its configuration and nothing else, so the branches here can be
// asserted without generating a whole installation, which the golden file beside
// this package does end to end.
func proxyPreamble(generalConfig map[string]string) string {
	// worker_priority used to be set to -10 here and never worked: lowering a nice
	// value needs CAP_SYS_NICE, which is not in a container's default capability
	// set, so every start logged two `[alert] setpriority(-10) failed (13:
	// Permission denied)` — alert being the loudest level short of emerg, in the
	// one log where a real fault has to be visible. The proxy ran at ordinary
	// priority while the configuration claimed otherwise.
	//
	// Not worth a capability either: nginx here is epoll and I/O, and what starves
	// under load is php-fpm and the database, so a better-scheduled proxy only
	// accepts requests faster into the same queue. If priority is ever genuinely
	// wanted, the container-native knob is a cgroup weight — cpu_shares/cpus on the
	// proxy service in compose — which needs no extra privilege.
	// The worker and hash-table numbers are settings rather than literals, and
	// one of them is the reason why: nginx **refuses to start** when a hostname
	// does not fit `server_names_hash_bucket_size`, saying so and naming the
	// value to raise. The shared proxy is one per machine, so that refusal takes
	// every project down together — and until now the only cure was editing Go
	// and rebuilding the binary.
	//
	// Defaults are exactly the numbers that were compiled in, so a machine that
	// sets nothing renders the file it rendered before, byte for byte. That is
	// what the golden fixtures check.
	preamble := "worker_processes " + settingOr(generalConfig, "proxy/worker/processes", "2") + ";\n" +
		"worker_rlimit_nofile " + settingOr(generalConfig, "proxy/worker/rlimit_nofile", "200000") + ";\n" +
		"events {\n    worker_connections " + settingOr(generalConfig, "proxy/worker/connections", "4096") + ";\nuse epoll;\n}\n" +
		"http {\n" +
		"server_names_hash_bucket_size  " + settingOr(generalConfig, "proxy/server_names_hash/bucket_size", "128") + ";\n" +
		"server_names_hash_max_size " + settingOr(generalConfig, "proxy/server_names_hash/max_size", "1024") + ";\n" +
		// The proxy is what the internet talks to, and nginx names its exact
		// version in every Server header and error page by default. That turns a
		// scan for one vulnerable release into a lookup. Upstream Server headers
		// never pass through (proxy_pass hides them), so this one line covers
		// every project behind the proxy.
		"server_tokens off;\n"

	// Anything the enterprise edition wants at the top of the http block.
	//
	// The one thing that goes here today is the realip module — the directives
	// that take the client address from a CDN header — and it is deliberately
	// not in this repository. It belongs to the edition that sells the shared
	// proxy's operation, and putting a copy here would mean two implementations
	// of one trust boundary.
	//
	// Position is the whole reason this is a seam rather than a patch applied
	// afterwards. The realip module runs at the post-read phase, before
	// limit_req and limit_conn are evaluated, so whatever it rewrites has to be
	// in the file **before** the two zones below and before the access log
	// format — a hook that edited the finished file would have to find that spot
	// again, and would be one regeneration away from losing it.
	//
	// Community renders nothing here, which is what the empty extension list
	// means: no CDN support, and no half of one either.
	preamble += PreambleExtensions(generalConfig)

	// Global rate limiting zone (defined once for all projects)
	//
	// It was written to catch a request loop rather than an attacker, and the
	// default said so: 1000 requests a second from one address is a permission,
	// not a limit. The number moved; the zone did not need to.
	if generalConfig["proxy/rate_limit/enabled"] == "true" {
		preamble += "# Requests per second, per client address\nlimit_req_zone $binary_remote_addr zone=general:10m rate=" + generalConfig["proxy/rate_limit/rate"] + "r/s;\n"
	}

	// Simultaneous connections per address.
	//
	// The other half of resource exhaustion, and the half nothing answered: a
	// request that never finishes spends no rate at all, so a few hundred slow
	// connections hold every worker the proxy has while staying under any
	// per-second limit.
	if generalConfig["proxy/conn_limit/enabled"] == "true" {
		preamble += "# Simultaneous connections, per client address\nlimit_conn_zone $binary_remote_addr zone=addr:10m;\n"
	}

	// Global gzip settings (defined once for all projects)
	if generalConfig["proxy/gzip/enabled"] == "true" {
		preamble += "# Gzip compression\ngzip on;\ngzip_vary on;\ngzip_proxied any;\ngzip_comp_level 6;\ngzip_min_length 1000;\ngzip_types text/plain text/css text/xml application/json application/javascript application/xml+rss application/atom+xml image/svg+xml;\n"
	}

	// Global map for WebSocket upgrade. Used by Grafana Live AND by
	// the main `location /` proxy in default-proxy.conf so Next.js /
	// Vite / Rails Action Cable HMR sockets pass through unchanged
	// instead of being demoted to plain HTTP. The empty default keeps
	// `Connection:` empty for non-WS traffic so upstream keepalive
	// still works (close would force a new TCP per request).
	preamble += "# WebSocket upgrade map\nmap $http_upgrade $connection_upgrade {\n  default upgrade;\n  '' '';\n}\n"

	// Global log format and access log
	preamble += "# Access log format\nlog_format main '$remote_addr - $host [$time_local] \"$request\" '\n                '$status $body_bytes_sent \"$http_referer\" '\n                '\"$http_user_agent\" $request_time';\n"
	preamble += "access_log /var/log/nginx/access.log main;\n"

	return preamble
}

// safeProjectConfIfRegistered is safeProjectConf for a name that has a
// config.xml in the installation, and nothing for one that does not.
func safeProjectConfIfRegistered(name string) (map[string]string, bool) {
	if !paths.IsFileExist(paths.GetExecDirPath() + "/projects/" + name + "/config.xml") {
		return nil, false
	}
	return safeProjectConf(name)
}

// duplicateDomains is the proxy's refusal: one line for every domain that more
// than one of names claims, naming them all. confOf gives a project's
// configuration, or false for one that is not read.
//
// A project with no web server owns none of its domains: it is not routed
// anywhere, so it cannot collide with a project that is.
func duplicateDomains(names []string, confOf func(string) (map[string]string, bool)) []string {
	domainToProjects := make(map[string][]string)
	scanned := make(map[string]bool)
	for _, name := range names {
		if scanned[name] {
			continue
		}
		scanned[name] = true
		conf, ok := confOf(name)
		if !ok || !configs2.NginxEnabled(conf) {
			continue
		}
		for _, host := range configs2.GetHosts(conf) {
			domain := host["name"]
			domainToProjects[domain] = append(domainToProjects[domain], name)
		}
	}

	var lines []string
	for domain, projects := range domainToProjects {
		if len(projects) > 1 {
			lines = append(lines, "Domain \""+domain+"\" is used in projects: "+strings.Join(projects, ", "))
		}
	}
	sort.Strings(lines)
	return lines
}

// DuplicateDomainsIf is what the proxy render would refuse if project's
// configuration were conf: the same lines, read before anything is written.
//
// The render ends the process on a duplicate, and it runs on every start of
// every project — so a name written first and checked at render time stops
// every project on the machine from starting until somebody edits a file.
//
// Every registered project is asked, not only those with a runtime as in the
// render: one that has never started would otherwise take the clash with it and
// refuse at its own first start.
func DuplicateDomainsIf(project string, conf map[string]string) []string {
	names := paths.GetDirs(paths.MakeDirsByPath(paths.RuntimeProjects()))
	for _, entry := range configs2.ListProjects() {
		if entry.State != configs2.ProjectBrokenConfig {
			names = append(names, entry.Name)
		}
	}
	names = append(names, project)
	return duplicateDomains(names, func(name string) (map[string]string, bool) {
		if name == project {
			return conf, true
		}
		return safeProjectConfIfRegistered(name)
	})
}

func makeProxy(projectName string) {
	generalConfig := configs2.GetGeneralConfig()
	/* Create nginx default configuration for Magento2 */
	nginxDefFile := ""
	allFileData := proxyPreamble(generalConfig)

	processedProjects := make(map[string]bool) // Track processed projects to avoid duplicates
	projectsNames := paths.GetDirs(paths.MakeDirsByPath(paths.RuntimeProjects()))
	if !finder.IsContain(projectsNames, projectName) {
		projectsNames = append(projectsNames, projectName)
	}

	duplicateErrors := duplicateDomains(projectsNames, safeProjectConfIfRegistered)
	if len(duplicateErrors) > 0 {
		logger.Fatalln("Error. Duplicate domains found:\n" + strings.Join(duplicateErrors, "\n"))
	}

	// A registry entry whose source directory is gone keeps everything it had: its
	// ports stay reserved, and the block written below keeps routing its hosts at
	// containers that cannot exist. Said here because this is where the consequence
	// is created, and said rather than acted on: a stopped project keeps its routing
	// on purpose, and "the directory is not there right now" is also what an
	// unmounted disk looks like. Cleaning up is project:remove, deliberately.
	var withoutSource []string
	for _, entry := range configs2.ListProjects() {
		if entry.State == configs2.ProjectMissingSource {
			withoutSource = append(withoutSource, entry.Name)
		}
	}
	if len(withoutSource) > 0 {
		fmtc.WarningLn("These projects are still routed but their source directory is gone: " + strings.Join(withoutSource, ", "))
		fmtc.ToDoLn("Run madock project:list --stale")
	}

	for _, name := range projectsNames {
		// Skip if already processed (prevents duplicate upstream definitions)
		if processedProjects[name] {
			continue
		}
		processedProjects[name] = true
		pp := paths.NewProjectPaths(name)
		if paths.IsFileExist(paths.GetExecDirPath() + "/projects/" + name + "/config.xml") {
			// A project whose config.xml does not parse is skipped before
			// anything reads it, so one broken file does not abort the render for
			// every other project. NginxEnabledFor below would otherwise Fatalln.
			if projectUnparsable(name) {
				continue
			}
			// A project with no web server has nothing to route to. Its cached
			// block is deleted rather than merely skipped: the cache is what a
			// project keeps while it is stopped, so leaving it there would put
			// the block back into proxy.conf on the next start of any other
			// project — which is exactly how a server_name for a project that
			// had its hosts removed survived on dev for weeks.
			if !configs2.NginxEnabledFor(name) {
				os.Remove(paths.CacheDir() + "/" + name + "-proxy.conf")
				continue
			}
			if !paths.IsFileExist(pp.StoppedFile()) {
				if projectName == name || !paths.IsFileExist(paths.CacheDir()+"/"+name+"-proxy.conf") {
					nginxDefFile = project.GetDockerConfigFile(name, "/nginx/conf/default-proxy.conf", "general")
					projectConf, ok := safeProjectConf(name)
					if !ok {
						continue
					}

					// The upstream is nginx, unless varnish is in front of it.
					upstreamPort := ports.GetPort(name, "nginx")
					if projectConf["varnish/enabled"] == "true" {
						upstreamPort = ports.GetPort(name, "varnish")
					}
					upstreamServer, upstreamResolve := MainUpstream(projectConf, name, upstreamPort)
					upstreamPass, upstreamConnection := mainPass(upstreamServer, upstreamResolve, ports.GetPort(name, "nginx"))

					// HTTP/2 directive (new nginx 1.25+ syntax)
					http2Directive := ""
					if generalConfig["nginx/http/version"] == "http2" {
						http2Directive = "http2 on;"
					}

					// Rate limiting request directive (per-location, conditional)
					rateLimitReq := ""
					if generalConfig["proxy/rate_limit/enabled"] == "true" {
						rateLimitReq = "limit_req zone=general burst=" + generalConfig["proxy/rate_limit/burst"] + " nodelay;"
					}

					// And the connection limit beside it, so a block carries
					// both halves or neither.
					connLimit := ""
					if generalConfig["proxy/conn_limit/enabled"] == "true" {
						connLimit = "limit_conn addr " + generalConfig["proxy/conn_limit/per_ip"] + ";"
					}

					// The proxy block belongs to `name`, and until this was
					// rendered per project it was substituted with the config of
					// whichever project happened to be starting: the mftf
					// locations in one project's block followed another
					// project's setting.
					//
					// The listening ports and the timeouts are the proxy's own
					// and come from the general config, not from the project
					// whose block this is.
					strReplaced := project.Render(name, nginxDefFile, "nginx/conf/default-proxy.conf", map[string]string{
						"main_upstream_server":     upstreamServer,
						"main_upstream_resolve":    upstreamResolve,
						"main_upstream_pass":       upstreamPass,
						"main_upstream_connection": upstreamConnection,
						"nginx/port/unsecure":      generalConfig["nginx/port/unsecure"],
						"nginx/port/secure":        generalConfig["nginx/port/secure"],
						"nginx/http2/directive":    http2Directive,
						"proxy/timeout/connect":    generalConfig["proxy/timeout/connect"],
						"proxy/timeout/send":       generalConfig["proxy/timeout/send"],
						"proxy/timeout/read":       generalConfig["proxy/timeout/read"],
						"proxy/rate_limit/req":     rateLimitReq,
						"proxy/conn_limit/req":     connLimit,
						"proxy/max_body_size":      generalConfig["proxy/max_body_size"],
					})

					err := os.WriteFile(paths.MakeDirsByPath(paths.CacheDir())+"/"+name+"-proxy.conf", []byte(strReplaced), 0755)
					if err != nil {
						logger.Fatalln(err)
					}

					// Transformed here, where the project is known by name, and
					// not written to the cache in that form: the cache holds the
					// rendered block, the suffix is applied on the way into the
					// file so a transformer can change its mind without a stale
					// copy outliving it.
					allFileData += "\n" + proxytransform.ApplyProject(name, strReplaced)
				} else {
					strReplaced, err := os.ReadFile(paths.CacheDir() + "/" + name + "-proxy.conf")
					if err != nil {
						logger.Fatalln(err)
					}
					allFileData += "\n" + proxytransform.ApplyProject(name, string(strReplaced))
				}
			}
		}
	}

	// Build default server block with new http2 directive syntax (nginx 1.25+)
	http2DefaultDirective := ""
	if generalConfig["nginx/http/version"] == "http2" {
		http2DefaultDirective = "\n    http2 on;"
	}
	allFileData += ResolverFor(allFileData)
	allFileData += "\nserver {\n    listen       " + generalConfig["nginx/port/unsecure"] + "  default_server;\n    listen " + generalConfig["nginx/port/secure"] + " default_server ssl;" + http2DefaultDirective + "\n    server_name  _;\n    return       444;\n    ssl_certificate /sslcert/fullchain.crt;\n    ssl_certificate_key /sslcert/madock.local.key;\n    include /sslcert/options-ssl-nginx.conf; \n}\n"
	allFileData += "\n}"
	nginxFile := paths.MakeDirsByPath(paths.CtxDir()) + "/proxy.conf"
	allFileData = proxytransform.Apply(allFileData)
	err := os.WriteFile(nginxFile, []byte(allFileData), 0755)
	if err != nil {
		logger.Fatalf("Unable to write file: %v", err)
	}
	/* END Create nginx default configuration for Magento2 */
}

// MainUpstream is where the shared proxy sends a project's traffic, and
// whether nginx has to resolve that name itself.
//
// With ports/publish on — every project until that key existed — it is the
// port the project publishes on the host, reached through host.docker.internal.
// With it off nothing is published, and the proxy reaches the project's web
// server (or varnish in front of it) over the madock-proxy network by the
// container's name, at the port inside the container.
//
// A name is looked up per request, through a variable in proxy_pass and the
// resolver ResolverFor adds, and that is not a detail. nginx resolves the names
// in an upstream block when it loads its configuration, and a name it cannot
// resolve is `[emerg] host not found in upstream` — the proxy exits. A stopped
// project keeps its block on purpose, and its container is not in docker's DNS,
// so a plain upstream would take the shared proxy, and every other project behind
// it, down at its next reload.
//
// `resolve` in the upstream block survives that and fails in two other ways.
// nginx keeps the last address through a failed lookup, and a reload keeps it
// too, while docker hands a freed address to the next container that starts.
// Measured 2026-11-05 on nginx 1.28 in a VM with two such projects behind a proxy
// kept up by a third: with the first stopped and the second on its old address,
// 240 requests of 240 for the stopped project's host landed in the other one's
// nginx, with or without a reload; started in the opposite order, the two
// exchanged addresses and 227 of 231 did for 16 to 24 s. And a failed lookup is
// retried after resolver_timeout, 30 s by default, so a project the proxy had no
// address for yet — a new one, or the only one running, whose restart takes the
// proxy down with it — answered 30 s after it was up. Per request, the same runs
// gave 0 of 240, 0 of 4 and an answer as soon as the start returned.
//
// What it costs is the upstream's keepalive, which is what ResolverFor's map and
// the proxy's tcp_tw_reuse are for. Every request becomes a connection to one
// address, and the side that closes it holds the port for a minute: in the same VM
// all 28 230 ports sat in TIME_WAIT and connect() failed, at 555 to 1 107 requests
// a second against 3 000 to 18 000 with keepalive. With both in place, 2 400 to
// 16 000 and no failure, two runs at concurrency from 1 to 256.
func MainUpstream(projectConf map[string]string, projectName string, publishedPort int) (server, resolve string) {
	if projectConf["ports/publish"] != "false" {
		return "host.docker.internal:" + strconv.Itoa(publishedPort), ""
	}
	service, port := "nginx", "80"
	if projectConf["varnish/enabled"] == "true" {
		service, port = "varnish", "6081"
	}
	return containerName(projectConf, projectName, service) + ":" + port, "true"
}

// mainPass is how `location /` reaches the project, for both server blocks of its
// proxy.conf: the directives that send the request, and the value of Connection.
//
// nginxPort only names things. default-proxy.conf declares the upstream under the
// project's nginx port whatever it holds, so with varnish in front the name stays
// nginx's while the server is varnish's: a name built from varnish's port is an
// upstream nothing declares, and nginx refuses the whole file.
func mainPass(server, resolve string, nginxPort int) (pass, connection string) {
	if resolve == "" {
		return "proxy_pass         http://upstreamm_madock_" + strconv.Itoa(nginxPort) + ";", "$connection_upgrade"
	}
	variable := "$madock_upstream_" + strconv.Itoa(nginxPort)
	return "set " + variable + " " + server + ";\n            proxy_pass         http://" + variable + ";", "$connection_upgrade_or_close"
}

// containerName is docker.GetContainerName, which this package cannot import —
// helper/docker imports it. A test in nginx_test holds the two together.
func containerName(projectConf map[string]string, projectName, service string) string {
	scope := ""
	if val, ok := projectConf["activeScope"]; ok && val != "default" {
		scope = strings.ToLower("-" + val)
	}
	return configs2.NormalizeComposeName(projectConf["container_name_prefix"]+projectName+scope) + "-" + service + "-1"
}

// ResolverFor is the resolver lines the proxy needs when any upstream in it is
// resolved at run time, and nothing otherwise — so a machine with no such
// project renders the file it always did. 127.0.0.11 is docker's embedded DNS,
// which answers for containers on the networks the proxy is attached to.
//
// valid bounds how long an address that moved is still used, and how long a name
// that failed stays failed; resolver_timeout bounds how long a request waits on a
// lookup docker has forwarded to a resolver that does not answer. A running
// container is answered by docker itself.
//
// The map asks the project's nginx to close first when there is no keepalive to
// keep, so the port it held is not the proxy's to wait for.
//
// The `server … resolve` form is still matched for a project that carries its own
// copy of default-proxy.conf: its block needs the resolver as much as it ever did.
func ResolverFor(proxyConf string) string {
	if !upstreamResolves.MatchString(proxyConf) {
		return ""
	}
	return "\n# Upstreams named by container are resolved at run time (ports/publish false)\nresolver 127.0.0.11 valid=2s ipv6=off;\nresolver_timeout 2s;\nmap $http_upgrade $connection_upgrade_or_close {\n  default upgrade;\n  '' close;\n}\n"
}

var upstreamResolves = regexp.MustCompile(`(?m)^\s*(server \S+ resolve\b|set \$madock_upstream_)`)

func makeDockerfile(projectName string) {
	/* Create nginx Dockerfile configuration */
	ctxPath := paths.MakeDirsByPath(paths.CtxDir())

	// The TLS options travel with the generated configuration, not with the
	// certificate: they are derived from settings, and a certificate that still
	// covers the current hosts is not regenerated. See WriteSslOptions.
	WriteSslOptions(ctxPath)

	nginxDefFile := paths.GetExecDirPath() + "/docker/general/nginx/proxy.Dockerfile"
	project.RenderTo(projectName, nginxDefFile, "general/nginx/proxy.Dockerfile", ctxPath+"/Dockerfile", nil)
	/* END Create nginx Dockerfile configuration */
}

// ProxyComposeName is what the compose transform is told this file is called.
// The projects' files are named after themselves — `docker-compose.yml` and its
// overrides — so the proxy needs a name of its own, and one it cannot collide
// with.
const ProxyComposeName = "docker-compose-proxy.yml"

func makeDockerCompose(projectName string) {
	/* Copy nginx docker-compose configuration */
	paths.MakeDirsByPath(paths.CtxDir())
	nginxDefFile := paths.GetExecDirPath() + "/docker/general/nginx/docker-compose-proxy.yml"

	// Through the same transform the projects' compose files go through, and
	// under its own name so an extension can tell which file it has.
	//
	// The proxy's compose was the one generated file nothing could reach: it is
	// written straight to disk here, so an extension that wanted to give the
	// shared proxy a volume — a log that outlives the container, say — had
	// nowhere to do it. Everything else in this repository already offers that
	// seam; this closes the gap rather than adding a new idea.
	//
	// tcp_tw_reuse lets a connection take a port still in TIME_WAIT, in the proxy's
	// own network namespace. Only with a project reached by name, so a machine with
	// none renders the file it always did. A running proxy picks it up when it is
	// next created, and until then it is only short of ports under heavy traffic.
	var extra map[string]string
	if conf, err := os.ReadFile(paths.CtxDir() + "/proxy.conf"); err == nil && upstreamResolves.Match(conf) {
		extra = map[string]string{"proxy/tcp_tw_reuse": "true"}
	}
	rendered := project.Render(projectName, nginxDefFile, "general/nginx/docker-compose-proxy.yml", extra)
	if err := os.WriteFile(paths.ProxyDockerCompose(), []byte(dockertransform.ApplyComposeTransform(ProxyComposeName, rendered)), 0755); err != nil {
		logger.Fatalln("writing the proxy compose file: " + err.Error())
	}
	/* END Create nginx Dockerfile configuration */
}

// sslAltNamesExt builds the openssl extension file that decides which hosts the
// certificate covers. It is derived from every registered project, so it
// changes whenever one is added, removed or has its hosts edited.
func sslAltNamesExt() string {
	projectsNames := paths.GetDirs(paths.MakeDirsByPath(paths.RuntimeProjects()))
	var commands []string
	i := 0
	for _, name := range projectsNames {
		if !paths.IsFileExist(paths.GetExecDirPath() + "/projects/" + name + "/config.xml") {
			continue
		}

		projectConf, ok := safeProjectConf(name)
		if !ok {
			continue
		}
		// Nothing serves those names, so a certificate covering them would be
		// issued for a site that cannot answer.
		if !configs2.NginxEnabled(projectConf) {
			continue
		}
		hosts := configs2.GetHosts(projectConf)
		if len(hosts) == 0 {
			continue
		}

		for _, hostAndStore := range hosts {
			commands = append(commands, "DNS."+strconv.Itoa(i+2)+" = "+hostAndStore["name"])
			i++
		}
	}

	return "authorityKeyIdentifier=keyid,issuer\n" +
		"basicConstraints=CA:FALSE\n" +
		"keyUsage = digitalSignature, nonRepudiation, keyEncipherment, dataEncipherment\n" +
		"subjectAltName = @alt_names\n" +
		"\n" +
		"[alt_names]\n" +
		"DNS.1 = madocklocalkey\n" +
		strings.Join(commands, "\n")
}

// SslCertCoversCurrentHosts reports whether the certificate on disk was issued
// for the projects that exist now.
//
// It matters because the certificate is shared by every project, while it used
// to be generated only when the proxy was started for the first time. A second
// project therefore got its route into proxy.conf — which is regenerated and
// reloaded on every start — and no certificate to go with it, so the browser
// refused the site that madock had just reported as running.
func SslCertCoversCurrentHosts(ctxPath string) bool {
	generalConfig := configs2.GetGeneralConfig()
	if val, ok := generalConfig["nginx/ssl/enabled"]; !ok || val != "true" {
		// Nothing to cover. Answering "yes" keeps the caller from regenerating
		// a certificate on every start of an installation that has SSL off.
		return true
	}

	existing, err := os.ReadFile(ctxPath + "/madock.ca.ext")
	if err != nil {
		return false
	}
	return string(existing) == sslAltNamesExt()
}

func GenerateSslCert(ctxPath string, force bool) {
	generalConfig := configs2.GetGeneralConfig()
	if val, ok := generalConfig["nginx/ssl/enabled"]; force || (ok && val == "true") {
		extFileContent := sslAltNamesExt()

		err := os.WriteFile(ctxPath+"/madock.ca.ext", []byte(extFileContent), 0755)
		if err != nil {
			logger.Fatalf("Unable to write file: %v", err)
		}

		WriteSslOptions(ctxPath)

		doGenerateSsl := false
		if !paths.IsFileExist(ctxPath + "/madockCA.pem") {
			doGenerateSsl = true
		} else {
			certificateCreatedTime, err := os.Stat(ctxPath + "/madockCA.pem")
			if err == nil && certificateCreatedTime.ModTime().Unix() < time.Now().Unix()-363*86400 {
				doGenerateSsl = true
			}
		}

		if doGenerateSsl || force {
			cmd := exec.Command("openssl", "req", "-x509", "-newkey", "rsa:4096", "-keyout", ctxPath+"/madockCA.key", "-out", ctxPath+"/madockCA.pem", "-sha256", "-days", "365", "-nodes", "-subj", "/CN=madock")
			err = attr.Run(cmd)
			if err != nil {
				logger.Fatal(err)
			}

			// The application images carry the CA (common/madock-ca), so a new
			// one reaches a container only with its image rebuilt.
			fmtc.WarningLn("madock's CA was created anew. Containers trust it after `madock rebuild` in each project; until then https://*.test from inside them fails verification.")
			fmt.Println("Enter your password for adding an SSL certificate to your system.")

			if runtime.GOOS == "darwin" {
				cmd = exec.Command("sudo", "security", "delete-certificate", "-c", "madock")
				attr.AttachOutput(cmd)
				_ = cmd.Run()

				cmd = exec.Command("sudo", "security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", ctxPath+"/madockCA.pem")
				err = attr.Run(cmd)
				if err != nil {
					logger.Fatal(err)
				}
			} else if runtime.GOOS == "linux" {
				content, err := os.ReadFile("/etc/os-release")
				if err != nil {
					logger.Fatal(err)
				}

				osRelease := string(content)
				var certPath string
				var updateCertCommand []string

				distroPaths := map[string]string{
					"Arch Linux": "/etc/ca-certificates/trust-source/anchors",
					"default":    "/usr/local/share/ca-certificates",
				}

				distroUpdateCert := map[string][]string{
					"Arch Linux": {"update-ca-trust"},
					"default":    {"update-ca-certificates", "-f"},
				}

				if strings.Contains(osRelease, "Arch Linux") {
					certPath = distroPaths["Arch Linux"]
					updateCertCommand = distroUpdateCert["Arch Linux"]
				} else {
					certPath = distroPaths["default"]
					updateCertCommand = distroUpdateCert["default"]
				}

				cmd = exec.Command("sudo", "cp", ctxPath+"/madockCA.pem", certPath+"/madockCA.crt")
				err = attr.Run(cmd)
				if err != nil {
					logger.Fatal(err)
				}

				cmd = exec.Command("sudo", "chmod", "644", certPath+"/madockCA.crt")
				err = attr.Run(cmd)
				if err != nil {
					logger.Fatal(err)
				}

				cmd = exec.Command("certutil", "-H")
				var outb, errb bytes.Buffer
				cmd.Stdout = &outb
				cmd.Stderr = &errb
				err = cmd.Run()
				selected := "y"
				if err != nil && errb.String() == "" {
					// -y reaches here too. Without this the flag stops being
					// true the moment a machine happens to lack certutil, and
					// `madock setup -y` in a provisioning script waits at a
					// prompt nobody will ever answer.
					askAboutCertutil := !tools.IsNonInteractive()

					if askAboutCertutil {
						fmt.Println("You need to install \"certutil\" to proceed with the certificate installation. Continue installation? y - continue. n - cancel certificate generation and continue without ssl.")
						fmt.Print("> ")
						buf := bufio.NewReader(os.Stdin)
						sentence, readErr := buf.ReadBytes('\n')
						if readErr != nil {
							// No terminal to answer with — a pipe, a cron job,
							// a CI step. Skipping SSL leaves a working project;
							// installing packages nobody agreed to does not, so
							// that is the safer reading of silence.
							fmtc.WarningLn("No answer possible on this input, continuing without SSL. Pass -y to install certutil instead.")
							selected = "n"
						} else {
							selected = strings.TrimSpace(string(sentence))
						}
					}

					if selected == "y" {
						cmd = exec.Command("sudo", "apt", "install", "-y", "libnss3-tools")
						err = attr.Run(cmd)
						if err != nil {
							logger.Fatal(err)
						}
					}
				}

				if selected == "y" {
					usr, _ := user.Current()
					// `certutil -A` creates an empty sql: database in an
					// existing directory, so the directory is all it needs.
					if !paths.IsFileExist(usr.HomeDir + "/.pki/nssdb") {
						paths.MakeDirsByPath(usr.HomeDir + "/.pki/nssdb")
					}
					cmd = exec.Command("certutil", "-d", "sql:"+usr.HomeDir+"/.pki/nssdb", "-A", "-t", "C,,", "-n", "madocklocalkey", "-i", ctxPath+"/madockCA.pem")
					err = attr.Run(cmd)
					if err != nil {
						logger.Fatal(err)
					}
				}

				cmd = exec.Command("sudo", updateCertCommand...)
				err = attr.Run(cmd)
				if err != nil {
					logger.Fatal(err)
				}
			}
		}

		cmd := exec.Command("openssl", "req", "-newkey", "rsa:4096", "-keyout", ctxPath+"/madock.local.key", "-out", ctxPath+"/madock.local.csr", "-nodes", "-subj", "/CN=madocklocalkey")
		err = attr.Run(cmd)
		if err != nil {
			logger.Fatal(err)
		}

		cmd = exec.Command("openssl", "x509", "-req", "-in", ctxPath+"/madock.local.csr", "-CA", ctxPath+"/madockCA.pem", "-CAkey", ctxPath+"/madockCA.key", "-CAcreateserial", "-out", ctxPath+"/madock.local.crt", "-days", "365", "-sha256", "-extfile", ctxPath+"/madock.ca.ext")
		err = attr.Run(cmd)
		if err != nil {
			logger.Fatal(err)
		}

		cmd = exec.Command("bash", "-c", "cat "+ctxPath+"/madock.local.crt "+ctxPath+"/madockCA.pem > "+ctxPath+"/fullchain.crt")
		err = attr.Run(cmd)
		if err != nil {
			logger.Fatal(err)
		}
	}
}

// settingOr returns a configured value, or the default when the key is absent
// or empty.
//
// Empty is treated as absent on purpose: a key present with no value is what an
// edited config looks like mid-thought, and rendering an empty directive gives
// nginx a file it refuses to load — on the shared proxy, for every project at
// once.
func settingOr(generalConfig map[string]string, key, fallback string) string {
	if value := generalConfig[key]; value != "" {
		return value
	}
	return fallback
}

// WriteSslOptions writes the TLS options every server block includes.
//
// Written on every generation rather than beside the certificate, and the
// difference is the whole reason this is a function: the file is derived from
// settings, not from the certificate, but it used to be written only inside
// GenerateSslCert — which does nothing when the certificate already covers the
// current hosts. So changing `proxy/ssl/protocols` and starting the project
// left the old file in place and the proxy went on offering what it offered
// before. Measured in the VM: limited to TLSv1.3, the proxy still completed a
// TLS 1.2 handshake, and only the end-to-end test saw it — the generated text
// was correct and unread.
func WriteSslOptions(ctxPath string) {
	generalConfig := configs2.GetGeneralConfig()

	content := "ssl_session_cache shared:le_nginx_SSL:1m;\n" +
		"ssl_session_timeout 1440m;\n" +
		"\n" +
		"ssl_protocols " + settingOr(generalConfig, "proxy/ssl/protocols", "TLSv1.2 TLSv1.3") + ";\n" +
		"ssl_prefer_server_ciphers on;\n" +
		"\n" +
		"ssl_ciphers \"" + settingOr(generalConfig, "proxy/ssl/ciphers",
		"ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305:DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384") + "\";"

	if err := os.WriteFile(ctxPath+"/options-ssl-nginx.conf", []byte(content), 0755); err != nil {
		logger.Fatalf("Unable to write file: %v", err)
	}
}
