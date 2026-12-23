package project

import (
	"flag"
	"path/filepath"
	"testing"

	"github.com/faradey/madock/v4/src/helper/testenv"
)

// Run these with -count=1, always:
//
//	go test -count=1 ./src/helper/configs/aruntime/project/...
//
// Go caches a package's test result until one of its .go files changes. These
// tests read their input from docker/ — plain data files the cache knows
// nothing about — so editing a template and re-running reports `ok (cached)`
// and proves nothing. Measured: a deliberately reversed dev/start preference
// passed a cached run and failed immediately with -count=1. The pre-push hook
// passes the flag for this reason.
//
// updateGolden rewrites the expected files instead of comparing against them:
//
//	go test -count=1 ./src/helper/configs/aruntime/project/... -run Golden -update
//
// Review the diff it produces like any other change. A golden file that was
// updated without being read is worse than no test — it records whatever the
// code does today and calls it correct.
var updateGolden = flag.Bool("update", false, "rewrite golden files")

// Golden tests render a project's whole docker configuration and compare it,
// file by file, against a committed copy.
//
// They exist because most of what breaks in madock breaks here. Of the eight
// defects found in the week these were written, four were generation: a Node
// entrypoint that preferred `dev` where a server needs `start`, a Dockerfile
// that was never written for a Node service on a non-PHP project, a config
// change that did not reach the generated files until a rebuild, and an
// OpenSearch default pointing at a tag that does not exist. All four are the
// kind of thing a diff of the rendered output shows immediately.
//
// The point of a golden file over an assertion is that it fails on changes
// nobody thought to assert. An assertion answers the question you asked; a
// golden file answers the one you did not.
type goldenCase struct {
	name      string
	overrides map[string]string
}

func goldenCases() []goldenCase {
	return []goldenCase{
		{
			// The default shape: Magento on PHP with MariaDB and OpenSearch.
			name: "magento2-php",
		},
		{
			// Node inside the application container. Until 3.9.8 this was
			// php/nodejs/enabled and no golden case turned it on, so the whole
			// half of the php image that installs node was rendered by nothing
			// and compared against nothing.
			name: "magento2-php-embedded-node",
			overrides: map[string]string{
				"nodejs/embedded/enabled": "true",
				"nodejs/yarn/enabled":     "true",
			},
		},
		{
			// redis with a memory cap and an eviction policy. Unset, the redis
			// service has no `command:` and runs the image's own, which every
			// other case here shows; set, both flags reach redis-server.
			name: "magento2-redis-maxmemory",
			overrides: map[string]string{
				"redis/enabled":          "true",
				"redis/maxmemory":        "256mb",
				"redis/maxmemory_policy": "allkeys-lru",
			},
		},
		{
			// Tools and extensions a project adds: the last layers of both php
			// images, after everything projects share.
			name: "magento2-php-packages",
			overrides: map[string]string{
				"php/packages/extra":   "htop tree",
				"php/extensions/extra": "gmp bz2",
			},
		},
		{
			// PHP 8.6 on a custom platform. Its PECL packages reached the PPA
			// after the core ones, so from 8.6 on the extensions are installed
			// one at a time, skipping what the index lacks, and Xdebug comes
			// from xdebug.org, where its first 8.6 release is; every case on
			// 8.5 and below keeps the old lines and their cache keys.
			name: "custom-php86",
			overrides: map[string]string{
				"platform":           "custom",
				"language":           "php",
				"php/version":        "8.6",
				"php/xdebug/version": "3.6.0alpha1",
			},
		},
		{
			// The reason the key was renamed. A Python service with a
			// JavaScript front end needs node in its own image exactly as a PHP
			// one does, and before 3.9.8 there was no way to ask for it.
			name: "custom-python-embedded-node",
			overrides: map[string]string{
				"platform":                "custom",
				"language":                "python",
				"php/enabled":             "false",
				"nodejs/embedded/enabled": "true",
			},
		},
		{
			// The Python the project names, installed by uv. Before 4.7.0
			// python/version was read by nothing and the image got the
			// distribution's python3.
			name: "custom-python-version",
			overrides: map[string]string{
				"platform":       "custom",
				"language":       "python",
				"php/enabled":    "false",
				"python/version": "3.12",
			},
		},
		{
			// The Ruby the project names, compiled by ruby-build; same story
			// as Python.
			name: "custom-ruby-version",
			overrides: map[string]string{
				"platform":     "custom",
				"language":     "ruby",
				"php/enabled":  "false",
				"ruby/version": "3.3",
			},
		},
		{
			// Two databases. The credentials of the second one are its own —
			// reading them from db/* is a defect this pins.
			name: "magento2-db2",
			overrides: map[string]string{
				"db2/enabled":       "true",
				"db2/root_password": "second_root",
				"db2/user":          "second_user",
				"db2/password":      "second_pw",
				"db2/database":      "second",
			},
		},
		{
			// PostgreSQL instead of MySQL: a different db service and a
			// different client in every command that talks to it.
			name: "magento2-postgres",
			overrides: map[string]string{
				"db/type":       "postgresql",
				"db/repository": "postgres",
				"db/version":    "16",
			},
		},
		{
			// PostgreSQL 18, which mounts its volume one level up from every
			// version before it. The image keeps a major-version directory
			// under /var/lib/postgresql, and finding data in the old path makes
			// it refuse to start — so the fixture exists to hold the mount, not
			// the version number.
			name: "magento2-postgres18",
			overrides: map[string]string{
				"db/type":       "postgresql",
				"db/repository": "postgres",
				"db/version":    "18",
			},
		},
		{
			// MongoDB, which is the engine that has to be told a cache size.
			// Left alone, WiredTiger sizes its cache from the RAM it can see —
			// the host's, not the container's limit — so one mongod on a large
			// machine reserves gigabytes nobody asked it to. This fixture is
			// here to hold the --wiredTigerCacheSizeGB the budget produces.
			name: "magento2-mongodb",
			overrides: map[string]string{
				"db/type":       "mongodb",
				"db/repository": "mongo",
				"db/version":    "7",
			},
		},
		{
			// Mail turned off. sendmail_path used to be written whatever the
			// configuration said, so with mailpit disabled every mail() call
			// went to a port nobody was listening on and failed silently. The
			// last step of the Dockerfile must name PHP's own default, not msmtp.
			name: "magento2-no-sendmail",
			overrides: map[string]string{
				"php/sendmail/enabled": "false",
			},
		},
		{
			// With an envelope sender configured. Without one msmtp refuses a
			// plain mail() call, and the argument has to be absent rather than
			// empty when the address is not set. The sender reaches only the
			// last step of the Dockerfile.
			name: "magento2-sendmail-from",
			overrides: map[string]string{
				"php/sendmail/from": "shop@example.com",
			},
		},
		{
			// The sandbox shape — no language at all, so the main service is
			// "app" and there is no PHP container.
			name: "custom-none",
			overrides: map[string]string{
				"platform":    "custom",
				"language":    "none",
				"php/enabled": "false",
				"app/enabled": "true",
			},
		},
		{
			// The packages a project adds, and a project that cuts the first
			// layer down to its own list. extra lands after the timezone, so the
			// layers every project shares stay above it; default replaces the
			// first layer's list whole.
			name: "custom-none-app-packages",
			overrides: map[string]string{
				"platform":             "custom",
				"language":             "none",
				"php/enabled":          "false",
				"app/enabled":          "true",
				"app/packages/default": "locales curl ca-certificates procps",
				"app/packages/extra":   "htop tree",
			},
		},
		{
			// Node as the main service. Its Dockerfile comes from the language
			// template, which carries cron where the service template does not.
			name: "custom-nodejs",
			overrides: map[string]string{
				"platform":       "custom",
				"language":       "nodejs",
				"php/enabled":    "false",
				"nodejs/enabled": "true",
			},
		},
		{
			name: "custom-nodejs-packages",
			overrides: map[string]string{
				"platform":              "custom",
				"language":              "nodejs",
				"php/enabled":           "false",
				"nodejs/enabled":        "true",
				"nodejs/packages/extra": "htop",
			},
		},
		{
			// Global npm packages as settings: the default cut to nothing, and
			// two of the project's own installed after it with the one-by-one
			// fallback.
			name: "custom-nodejs-npm",
			overrides: map[string]string{
				"platform":           "custom",
				"language":           "nodejs",
				"php/enabled":        "false",
				"nodejs/enabled":     "true",
				"nodejs/npm/default": "",
				"nodejs/npm/extra":   "pnpm tsx",
			},
		},
		{
			// A Node service beside a language that is not Node. The compose
			// file renders the service on nodejs/enabled alone, and its
			// Dockerfile used to be written only for PHP projects — so this
			// case existed as a compose service pointing at a missing file.
			name: "custom-none-with-nodejs",
			overrides: map[string]string{
				"platform":       "custom",
				"language":       "none",
				"php/enabled":    "false",
				"app/enabled":    "true",
				"nodejs/enabled": "true",
			},
		},
		{
			// Golang as the main service of a custom project. The proxy points at
			// the main service itself, as every language's does.
			name: "custom-golang",
			overrides: map[string]string{
				"platform":       "custom",
				"language":       "golang",
				"php/enabled":    "false",
				"golang/enabled": "true",
			},
		},
		{
			// The upstream service on a port of its own, not the main service's.
			name: "custom-golang-upstream-port",
			overrides: map[string]string{
				"platform":               "custom",
				"language":               "golang",
				"php/enabled":            "false",
				"golang/enabled":         "true",
				"nginx/upstream/service": "api",
				"nginx/upstream/port":    "8080",
			},
		},
		{
			// The same project with the proxy's upstream named by its own setting.
			name: "custom-golang-upstream",
			overrides: map[string]string{
				"platform":               "custom",
				"language":               "golang",
				"php/enabled":            "false",
				"golang/enabled":         "true",
				"nginx/upstream/service": "api",
			},
		},
		{
			// A php platform of its own. Pins the fastcgi HTTPS parameter, which
			// used to be the constant `on`: the application then believed every
			// request was secure, including one that arrived over plain http at the
			// published project port, and built https URLs and secure cookies for
			// it. Shopware and Sylius hardcoded SERVER_PORT 443 beside it.
			name: "woocommerce-php",
			overrides: map[string]string{
				"platform": "woocommerce",
				"language": "php",
			},
		},
		{
			// PHP switched on beside a language that is not PHP. The nginx
			// templates used to include a snippet per enabled runtime, so this
			// shape rendered two server blocks on the same listen and
			// server_name: nginx kept the php one and warned about the other,
			// and the route to the app answered 404 from a document root that
			// has no index.php. The front door follows the language, so the
			// only server block here proxies to app.
			name: "custom-none-with-php",
			overrides: map[string]string{
				"platform":    "custom",
				"language":    "none",
				"php/enabled": "true",
				"app/enabled": "true",
			},
		},
		{
			// A project that answers no request: the owner of a shared database
			// schema, a queue worker. No nginx container, and nothing that
			// depends on one — the compose file is the whole point of the case,
			// because a service left with `depends_on: nginx` is a file docker
			// refuses to read.
			// ports/publish false: no service publishes a port, and nginx joins
			// madock-proxy so the shared proxy can reach it by name. A `ports:`
			// left behind anywhere is a port reachable around the proxy.
			name: "magento2-no-published-ports",
			overrides: map[string]string{
				"platform":      "magento2",
				"ports/publish": "false",
			},
		},
		{
			// ssh/mount false: the host user's ~/.ssh reaches no container —
			// for code that must not read those keys. A ./ssh line left in any
			// service is the keys handed over.
			name: "magento2-no-host-ssh",
			overrides: map[string]string{
				"platform":  "magento2",
				"ssh/mount": "false",
			},
		},
		{
			name: "custom-none-no-nginx",
			overrides: map[string]string{
				"platform":        "custom",
				"language":        "none",
				"php/enabled":     "false",
				"app/enabled":     "true",
				"nginx/enabled":   "false",
				"varnish/enabled": "true",
			},
		},
		{
			// What a Node project on a server looks like: production, and a
			// named script rather than whatever package.json happens to have.
			name: "custom-nodejs-production",
			overrides: map[string]string{
				"platform":            "custom",
				"language":            "nodejs",
				"php/enabled":         "false",
				"nodejs/enabled":      "true",
				"nodejs/env":          "production",
				"nodejs/script":       "docker-start",
				"nodejs/script_type":  "command",
				"nodejs/browser_libs": "true",
			},
		},
		{
			// Two workers on a platform that has no worker snippet of its own.
			//
			// Until this existed the form was written three times — Shopware,
			// Sylius, Saleor — each locked to its own platform's key, so a
			// Laravel queue or a Node job runner had nowhere to go and ended up
			// as a systemd unit on the host wrapping `madock cli`. Measured on a
			// production machine: the unit knew an application path that the
			// move to Deployer invalidated, every rebuild killed the docker exec
			// under it (restart counter at 74), and `systemctl is-active` said
			// `active` regardless of whether the container was there.
			//
			// The fixture is two programs rather than one on purpose: they are
			// named children of the same element, and one of them alone would
			// not show that each becomes its own service.
			name: "custom-nodejs-worker",
			overrides: map[string]string{
				"platform":                "custom",
				"language":                "nodejs",
				"php/enabled":             "false",
				"nodejs/enabled":          "true",
				"worker/enabled":          "true",
				"worker/programs/queue":   "node build/worker.js",
				"worker/programs/reindex": "node build/reindex.js",
			},
		},
		{
			// opencode beside a php application: three services, two
			// networks, sshd added to the php image and to nothing else.
			// opencode-exec has to stay on the default network, because the
			// main service names none and naming one drops it from there.
			name: "magento2-opencode",
			overrides: map[string]string{
				"opencode/enabled": "true",
			},
		},
		{
			// The same with isolation on, where the main service does name a
			// network: opencode-exec takes it, opencode stays off it.
			name: "custom-none-opencode-isolation",
			overrides: map[string]string{
				"platform":          "custom",
				"language":          "none",
				"php/enabled":       "false",
				"app/enabled":       "true",
				"isolation/enabled": "true",
				"opencode/enabled":  "true",
				"opencode/base_url": "https://llm.example.com/api/v1",
			},
		},
		{
			// Kafka with its UI on a PHP project: the broker's two
			// listeners, the kafkadata volume and php-rdkafka in the image.
			name: "custom-php-kafka",
			overrides: map[string]string{
				"platform":         "custom",
				"language":         "php",
				"kafka/enabled":    "true",
				"kafka/ui/enabled": "true",
			},
		},
		{
			// Manticore Search instead of OpenSearch: both ports on the
			// loopback only, its volume in the project and in the snapshot
			// helper, the readiness check.
			name: "custom-none-manticore",
			overrides: map[string]string{
				"platform":                  "custom",
				"language":                  "none",
				"php/enabled":               "false",
				"app/enabled":               "true",
				"search/opensearch/enabled": "false",
				"search/manticore/enabled":  "true",
			},
		},
	}
}

func TestGoldenGeneratedConfig(t *testing.T) {
	for _, testCase := range goldenCases() {
		t.Run(testCase.name, func(t *testing.T) {
			projectName := "golden"
			env := testenv.SetupWith(t, projectName, "golden.test", testCase.overrides)

			MakeConf(projectName)

			rendered := testenv.Collect(t, filepath.Join(env.ExecDir, "aruntime", "projects", projectName), env)
			if len(rendered) == 0 {
				t.Fatal("MakeConf produced no files")
			}

			goldenDir := filepath.Join("testdata", "golden", testCase.name)
			if *updateGolden {
				testenv.WriteGolden(t, goldenDir, rendered)
				return
			}
			testenv.CompareGolden(t, goldenDir, rendered)
		})
	}
}
