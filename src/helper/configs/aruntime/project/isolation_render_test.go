package project

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/testenv"
	"github.com/faradey/madock/v4/src/helper/toolports"
	"gopkg.in/yaml.v3"
)

// everythingOn is every service a platform's compose file can carry, switched on.
func everythingOn() map[string]string {
	return map[string]string{
		"isolation/enabled":                      "true",
		"php/xdebug/enabled":                     "true",
		"db2/enabled":                            "true",
		"db/phpmyadmin/enabled":                  "true",
		"db2/phpmyadmin/enabled":                 "true",
		"nodejs/enabled":                         "true",
		"search/elasticsearch/enabled":           "true",
		"search/elasticsearch/dashboard/enabled": "true",
		"search/opensearch/enabled":              "true",
		"search/opensearch/dashboard/enabled":    "true",
		"search/meilisearch/enabled":             "true",
		"search/manticore/enabled":               "true",
		"redis/enabled":                          "true",
		"valkey/enabled":                         "true",
		"memcached/enabled":                      "true",
		"rabbitmq/enabled":                       "true",
		"artemis/enabled":                        "true",
		"kafka/enabled":                          "true",
		"kafka/ui/enabled":                       "true",
		"varnish/enabled":                        "true",
		"grafana/enabled":                        "true",
		"claude/enabled":                         "true",
		"magento/mftf/enabled":                   "true",
		"worker/enabled":                         "true",
		"worker/programs/queue":                  "php worker.php",
		"shopware/messenger/enabled":             "true",
		"sylius/messenger/enabled":               "true",
		"sylius/encore/enabled":                  "true",
		"medusa/storefront/enabled":              "true",
		"saleor/dashboard/enabled":               "true",
		// Out of the installation's own config.xml, which these fixtures lack.
		"saleor/dashboard/repository": "example/dashboard",
		"saleor/dashboard/version":    "1",
		"saleor/worker/enabled":       "true",
		"spree/sidekiq/enabled":       "true",
		"spree/storefront/enabled":    "true",
	}
}

// TestAnIsolatedProjectHasOneWayIn — under isolation/enabled a service sits on
// the internal network and on nothing else. nginx, and varnish when it stands
// in front of nginx, are the exceptions: the shared proxy has to reach them.
// So is the forwarder that publishes the tools' ports.
//
// Until 4.8.6 eighteen tool containers — Grafana and its collectors, phpMyAdmin,
// RabbitMQ, Kafka, Kibana and the rest — were on the ordinary network as well,
// so they had a route out while docs/isolation.md said nothing but nginx had.
//
// Rendered rather than read from the snippets, with everything on and for every
// platform, so that a service added later is held to it without being named
// here. One with no networks block at all is on `default` too, and fails.
func TestAnIsolatedProjectHasOneWayIn(t *testing.T) {
	cases := map[string]map[string]string{
		"custom-postgresql": {"platform": "custom", "db/type": "postgresql", "db/repository": "postgres", "db/pgadmin/enabled": "true"},
		"custom-mongodb":    {"platform": "custom", "db/type": "mongodb", "db/repository": "mongo", "db/mongo_express/enabled": "true"},
		"custom-python":     {"platform": "custom", "language": "python", "php/enabled": "false", "python/enabled": "true"},
		"custom-golang":     {"platform": "custom", "language": "golang", "php/enabled": "false", "golang/enabled": "true"},
		"custom-ruby":       {"platform": "custom", "language": "ruby", "php/enabled": "false", "ruby/enabled": "true"},
		"custom-none":       {"platform": "custom", "language": "none", "php/enabled": "false", "app/enabled": "true"},
	}
	for _, platform := range []string{"custom", "magento2", "woocommerce"} {
		cases[platform] = map[string]string{"platform": platform}
	}
	// These choose their own language and database, so their config is written
	// by the platform's writer, as setup does.
	ownWriter := map[string]bool{}
	for _, platform := range platformsWithoutAGolden {
		cases[platform] = map[string]string{"platform": platform}
		ownWriter[platform] = true
	}

	seen := map[string]bool{}
	for name, overrides := range cases {
		for _, publish := range []string{"true", "false"} {
			t.Run(name+"-publish-"+publish, func(t *testing.T) {
				env := testenv.SetupWith(t, "isolated", "isolated.test", overrides)
				if ownWriter[name] {
					writePlatformDefaults(t, env.ExecDir, env.ProjectName, name)
				}
				config := &configs.ConfigLines{
					EnvFile:     filepath.Join(env.ExecDir, "projects", env.ProjectName, "config.xml"),
					ActiveScope: "default",
				}
				for key, value := range everythingOn() {
					config.Set(key, value)
				}
				config.Set("ports/publish", publish)
				config.Save()
				configs.CleanCache()
				MakeConf(env.ProjectName)

				// A tool's published port needs the forwarder, and a project
				// that publishes nothing must not get one.
				compose := readCompose(t, env)
				if err := yaml.Unmarshal([]byte(compose), &map[string]any{}); err != nil {
					t.Fatalf("docker would refuse the file: %v", err)
				}
				services := serviceNetworks(compose)
				// Exactly these: a service added later that declares a port
				// opens by itself, and has to be put here on purpose or on the
				// closed list of toolports.
				var want []string
				for _, tool := range []string{"artemis", "grafana", "kafka", "kafka-ui", "kibana", "mongo-express",
					"opensearchdashboard", "pgadmin", "phpmyadmin", "phpmyadmin2", "rabbitmq", "selenium"} {
					if _, rendered := services[tool]; rendered && publish == "true" {
						want = append(want, tool)
					}
				}
				wantForwarder := len(want) > 0
				if got := forwardedTo(readCtx(t, env, toolports.CtxFile)); strings.Join(got, " ") != strings.Join(want, " ") {
					t.Errorf("ports are forwarded to %v, want %v", got, want)
				}
				if _, there := services[toolports.Service]; there != wantForwarder {
					t.Errorf("the tools' forwarder is there: %v, want %v", there, wantForwarder)
				}
				for _, name := range []string{toolports.CtxFile, toolports.Dockerfile} {
					if there := readCtx(t, env, name) != ""; there != wantForwarder {
						t.Errorf("the forwarder's %s is there: %v, want %v", name, there, wantForwarder)
					}
				}

				for service, networks := range services {
					seen[service] = true
					got := strings.Join(networks, " ")
					want := "isolated"
					switch {
					case service == "varnish" && publish == "false":
						want = "opened isolated madock-proxy"
					case service == "varnish" || service == "nginx" || service == toolports.Service:
						want = "opened isolated"
					}
					if got != want {
						t.Errorf("%s is on %q, want %q", service, got, want)
					}
				}
			})
		}
	}

	// A service that was never rendered was never checked.
	for _, service := range []string{"nginx", "varnish", "php", "php_without_xdebug", "db", "db2",
		"phpmyadmin", "phpmyadmin2", "pgadmin", "mongo-express", "elasticsearch", "kibana", "opensearch", "opensearchdashboard",
		"rabbitmq", "artemis", "kafka", "kafka-ui", "selenium", "worker-queue",
		"grafana", "loki", "promtail", "prometheus", "dbexporter", "rabbitmqexporter"} {
		if !seen[service] {
			names := make([]string, 0, len(seen))
			for s := range seen {
				names = append(names, s)
			}
			sort.Strings(names)
			t.Errorf("%s was rendered in no case, so nothing is known about its networks; rendered: %v", service, names)
		}
	}
}

// TestAnIsolatedProjectsOwnServiceIsForwarded — a service madock knows nothing
// about, in the project's own override file. That file is rendered apart from
// the main one, so the forwarder has to be given both.
func TestAnIsolatedProjectsOwnServiceIsForwarded(t *testing.T) {
	for _, isolation := range []string{"true", "false"} {
		t.Run("isolation-"+isolation, func(t *testing.T) {
			env := testenv.SetupWith(t, "isolated", "isolated.test", map[string]string{"platform": "custom", "isolation/enabled": isolation})
			own := "services:\n  search-ui:\n    image: example/search-ui\n    ports:\n      - \"8085:80\"\n    networks:\n      - isolated\n"
			file := filepath.Join(env.RunDir, ".madock", "docker", "docker-compose."+runtime.GOOS+".yml")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(own), 0o644); err != nil {
				t.Fatal(err)
			}
			configs.CleanCache()
			MakeConf(env.ProjectName)

			body, err := os.ReadFile(filepath.Join(env.ExecDir, "aruntime", "projects", env.ProjectName, "docker-compose.override.yml"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), "example/search-ui") {
				t.Fatalf("the project's file was not rendered:\n%s", body)
			}
			if want := isolation == "true"; strings.Contains(readCtx(t, env, toolports.Dockerfile), "\nFROM nginx:") != want {
				t.Errorf("the forwarder's Dockerfile, wanted: %v:\n%s", want, readCtx(t, env, toolports.Dockerfile))
			}
			forwarded := strings.Contains(readCtx(t, env, toolports.CtxFile), "set $tool search-ui;") &&
				strings.Contains(readCompose(t, env), `- "8085:8085"`)
			if want := isolation == "true"; forwarded != want || strings.Contains(string(body), "8085:80") == want {
				t.Errorf("forwarded: %v, want %v; the project's file:\n%s", forwarded, want, body)
			}
		})
	}
}

// forwardedTo is the services in the forwarder's configuration, by name.
func forwardedTo(conf string) []string {
	var out []string
	for _, line := range strings.Split(conf, "\n") {
		name, ok := strings.CutPrefix(strings.TrimSpace(line), "set $tool ")
		if name = strings.TrimSuffix(name, ";"); ok && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// readCtx is a rendered file of the project's build context, empty when there is
// none.
func readCtx(t *testing.T, env *testenv.Env, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(env.ExecDir, "aruntime", "projects", env.ProjectName, "ctx", name))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(body)
}

// serviceNetworks reads each service's networks from a rendered compose file.
// A service without the block is on compose's own `default`.
func serviceNetworks(compose string) map[string][]string {
	out := map[string][]string{}
	service, inServices, inNetworks := "", false, false
	for _, line := range strings.Split(compose, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent == 0 {
			inServices = trimmed == "services:"
			continue
		}
		if !inServices {
			continue
		}
		if indent == 2 && strings.HasSuffix(trimmed, ":") {
			service, inNetworks = strings.TrimSuffix(trimmed, ":"), false
			out[service] = nil
			continue
		}
		if strings.HasPrefix(trimmed, "- ") && inNetworks {
			out[service] = append(out[service], strings.TrimPrefix(trimmed, "- "))
			continue
		}
		inNetworks = trimmed == "networks:"
	}
	for service, networks := range out {
		if networks == nil {
			out[service] = []string{"default"}
		}
	}
	return out
}
