// Package toolports keeps the published ports of an isolated project open
// without giving the containers behind them a way out.
//
// Under isolation/enabled a tool such as Grafana or phpMyAdmin sits on an
// internal network only, and docker publishes no port of a container on such a
// network — measured on docker 29: `docker port` is empty and the host's port
// refuses. Until 4.8.6 the tools kept the ordinary network beside the internal
// one, which published the port and was a route to the internet as well.
//
// So one small container stands on both networks, has the ports published on
// itself and hands each connection to its service. It forwards inward, to the
// addresses in its configuration and nowhere else: code in the project gets
// nothing from it that it could not reach directly.
//
// Which services need it is read from the compose files: one that sits on the
// internal network only and declares `ports:`. That is how a service the
// project adds itself is found, with no list of names to be on.
package toolports

import (
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// Service is the container the ports are published on.
	Service = "tool-ports"
	// CtxFile is its configuration, in the project's ctx/.
	CtxFile = "tool-ports.conf"
	// Dockerfile is its image, beside it: the base and nothing added. Built
	// rather than named in the compose file, because project:remove takes every
	// image the file names, and the base is every other project's nginx too.
	Dockerfile = "tool-ports.Dockerfile"

	internalNetwork = "isolated"
)

// closed are madock's own services whose ports isolation has always kept shut:
// the databases, the search engines and the application's development ports.
// The templates declare them for a project that is not isolated. A port the
// project's override file adds to one of these stays shut as well: docker has
// been ignoring it, and an upgrade must not open a database to the network.
var closed = map[string]bool{
	"db": true, "db2": true, "php": true, "php_without_xdebug": true, "nodejs": true,
	"meilisearch": true, "manticore": true, "storefront": true, "dashboard": true,
}

type forward struct{ published, port, service, target string }

// Inject moves the ports to a service of their own. It returns both compose
// files and that service's configuration, which is empty when there is nothing
// to move; the files then come back as given.
//
// A service that is on another network as well publishes its port itself and is
// left alone. A file that does not parse is left to docker, which says why.
func Inject(compose, override string) (newCompose, newOverride, conf string) {
	base, ok := parse(compose)
	if !ok || len(base) == 0 {
		return compose, override, ""
	}
	extra, ok := parse(override)
	if !ok {
		return compose, override, ""
	}
	if _, taken := base[Service]; taken || extra[Service].defines() {
		return compose, override, ""
	}

	isolated := map[string]bool{}
	for name, s := range base {
		isolated[name] = onlyInternal(append(append([]string{}, s.networks...), extra[name].networks...))
	}
	for name, s := range extra {
		if _, there := base[name]; !there {
			isolated[name] = onlyInternal(s.networks)
		}
	}

	var forwards []forward
	listening := map[string]bool{}
	take := func(services map[string]service) []edit {
		var edits []edit
		for _, name := range inOrder(services) {
			s := services[name]
			// A name from the list is madock's only when madock's file has it.
			if _, ours := base[name]; !isolated[name] || ours && closed[name] {
				continue
			}
			moved, e := s.take(name, listening)
			forwards = append(forwards, moved...)
			edits = append(edits, e...)
		}
		return edits
	}
	baseEdits := take(base)
	extraEdits := take(extra)
	if len(forwards) == 0 {
		return compose, override, ""
	}

	lines := []string{
		"  " + Service + ":",
		"    init: true",
		"    build:",
		"      context: ctx",
		"      dockerfile: " + Dockerfile,
		"    ports:",
	}
	for _, f := range forwards {
		lines = append(lines, `      - "`+f.published+":"+f.port+`"`)
	}
	lines = append(lines,
		"    volumes:",
		"      - ./ctx/"+CtxFile+":/etc/nginx/nginx.conf:ro",
		"    networks:",
		"      - opened",
		"      - "+internalNetwork,
		"    restart: "+restartPolicy(base, forwards),
	)
	newCompose, newOverride = appendService(apply(compose, baseEdits), lines), apply(override, extraEdits)
	// The project's file is written by hand, and its text is edited by lines. An
	// anchor in what was taken out would leave a file docker refuses; closed
	// ports are better than that.
	for _, content := range []string{newCompose, newOverride} {
		if _, ok := parse(content); !ok {
			return compose, override, ""
		}
	}
	return newCompose, newOverride, config(forwards)
}

// config is the forwarder's whole nginx configuration.
//
// Plain TCP, so the management pages, AMQP and Kafka go through alike. The
// service's name is looked up per connection, by docker's own resolver: one
// that is still starting, or was recreated with another address, neither stops
// this container from starting nor leaves it with the old address.
func config(forwards []forward) string {
	lines := []string{
		"# generated by madock for " + Service + "; edits here are overwritten",
		"worker_processes 1;",
		"error_log /dev/stderr warn;",
		"pid /tmp/nginx.pid;",
		"events { worker_connections 1024; }",
		"stream {",
		"    resolver 127.0.0.11 valid=5s ipv6=off;",
		"    proxy_connect_timeout 5s;",
		"    proxy_timeout 1h;",
	}
	for _, f := range forwards {
		lines = append(lines,
			"    server {",
			"        listen "+f.port+";",
			"        set $tool "+f.service+";",
			"        proxy_pass $tool:"+f.target+";",
			"    }",
		)
	}
	return strings.Join(append(lines, "}", ""), "\n")
}

// service is what a compose file says of one service, with the places of its
// ports in the text.
type service struct {
	line     int
	keys     int
	built    bool
	networks []string
	restart  string
	portsKey *yaml.Node
	ports    *yaml.Node
}

// defines tells a service of the project's own from an addition to madock's.
func (s service) defines() bool { return s.built }

// edit replaces lines first..last, counted from 1, with text, or removes them
// when it is empty.
type edit struct {
	first, last int
	text        string
}

func parse(content string) (map[string]service, bool) {
	var doc struct {
		Services map[string]yaml.Node `yaml:"services"`
	}
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, false
	}
	lines := strings.Split(content, "\n")
	out := map[string]service{}
	for name, node := range doc.Services {
		s := service{line: node.Line, keys: len(node.Content) / 2}
		if node.Kind != yaml.MappingNode {
			out[name] = s
			continue
		}
		for i := 0; i+1 < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			switch key.Value {
			case "image", "build":
				s.built = true
			case "restart":
				s.restart = value.Value
			case "networks":
				for j, n := range value.Content {
					// A list of names, or a map from name to settings.
					if value.Kind == yaml.SequenceNode || value.Kind == yaml.MappingNode && j%2 == 0 {
						s.networks = append(s.networks, n.Value)
					}
				}
			case "ports":
				// Only where the list stands on lines of its own, so that it
				// can be taken out of the text. In brackets, that is a list
				// that ends on the line it began on.
				own := value.Kind == yaml.SequenceNode && node.Style&yaml.FlowStyle == 0
				if own && value.Style&yaml.FlowStyle != 0 {
					line, _, _ := strings.Cut(lines[key.Line-1], " #")
					own = strings.HasSuffix(strings.TrimSpace(line), "]")
				}
				if own {
					s.portsKey, s.ports = key, value
				}
			}
		}
		out[name] = s
	}
	return out, true
}

// take returns the ports of a service to forward and the edits that take them
// out of its file. A form that cannot be forwarded — a range, UDP, a port of
// docker's choosing, a variable — stays where it is.
//
// The forwarder listens on the published number rather than the service's own:
// phpMyAdmin, its second copy and pgAdmin all listen on 80.
func (s service) take(name string, listening map[string]bool) (moved []forward, edits []edit) {
	if s.ports == nil {
		return nil, nil
	}
	for _, item := range s.ports.Content {
		f, ok := readPort(item)
		if !ok || listening[f.port] {
			continue
		}
		f.service = name
		moved = append(moved, f)
		edits = append(edits, edit{first: item.Line, last: lastLine(item)})
		listening[f.port] = true
	}
	if len(moved) == len(s.ports.Content) && len(moved) > 0 {
		whole := edit{first: s.portsKey.Line, last: lastLine(s.ports)}
		if s.keys == 1 {
			// A service with no keys left is not a service to docker.
			whole.text = strings.Repeat(" ", s.portsKey.Column-1) + "ports: []"
		}
		return moved, []edit{whole}
	}
	if s.ports.Style&yaml.FlowStyle != 0 {
		// Some of a list on one line: it cannot be taken out by lines.
		for _, f := range moved {
			delete(listening, f.port)
		}
		return nil, nil
	}
	return moved, edits
}

// readPort reads `17007:3000`, `127.0.0.1:17007:3000` with an address kept, and
// the long form with target and published.
func readPort(item *yaml.Node) (forward, bool) {
	short := item.Value
	if item.Kind == yaml.MappingNode {
		var long struct {
			Target    string `yaml:"target"`
			Published string `yaml:"published"`
			HostIP    string `yaml:"host_ip"`
			Protocol  string `yaml:"protocol"`
		}
		if err := item.Decode(&long); err != nil || long.Protocol != "" && long.Protocol != "tcp" {
			return forward{}, false
		}
		short = long.Published + ":" + long.Target
		if long.HostIP != "" {
			short = long.HostIP + ":" + short
		}
	}
	short = strings.TrimSuffix(short, "/tcp")
	at := strings.LastIndex(short, ":")
	if at < 0 {
		return forward{}, false
	}
	published, target := short[:at], short[at+1:]
	port := published[strings.LastIndex(published, ":")+1:]
	for _, p := range []string{port, target} {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return forward{}, false
		}
	}
	return forward{published: published, port: port, target: target}, true
}

func onlyInternal(networks []string) bool {
	for _, n := range networks {
		if n != internalNetwork {
			return false
		}
	}
	return len(networks) > 0
}

// restartPolicy is the one madock gives the project's own services.
func restartPolicy(base map[string]service, forwards []forward) string {
	policy := ""
	for _, f := range forwards {
		if policy = base[f.service].restart; policy != "" {
			break
		}
	}
	if policy == "" {
		policy = base["nginx"].restart
	}
	if policy == "" || policy == "no" {
		// Bare, YAML reads it as false.
		return `"no"`
	}
	return policy
}

// inOrder is the services in the order of the file, so that a render repeats.
func inOrder(services map[string]service) []string {
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := services[names[i]], services[names[j]]
		if a.line != b.line {
			return a.line < b.line
		}
		return names[i] < names[j]
	})
	return names
}

func lastLine(n *yaml.Node) int {
	last := n.Line
	for _, c := range n.Content {
		if l := lastLine(c); l > last {
			last = l
		}
	}
	return last
}

func apply(content string, edits []edit) string {
	if len(edits) == 0 {
		return content
	}
	starts := map[int]edit{}
	for _, e := range edits {
		starts[e.first] = e
	}
	lines := strings.Split(content, "\n")
	var out []string
	for i := 1; i <= len(lines); i++ {
		e, there := starts[i]
		if !there {
			out = append(out, lines[i-1])
			continue
		}
		if e.text != "" {
			out = append(out, e.text)
		}
		i = e.last
	}
	return strings.Join(out, "\n")
}

// appendService puts a service at the end of the `services:` block.
func appendService(content string, service []string) string {
	lines := strings.Split(content, "\n")
	in := false
	for i, l := range lines {
		if strings.TrimRight(l, " \t") == "services:" {
			in = true
			continue
		}
		if in && l != "" && !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "#") {
			return strings.Join(append(append(append([]string{}, lines[:i]...), service...), lines[i:]...), "\n")
		}
	}
	return strings.TrimRight(content, "\n") + "\n" + strings.Join(service, "\n") + "\n"
}
