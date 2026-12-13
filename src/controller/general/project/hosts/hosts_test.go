package hosts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
)

// installation is a temporary madock installation; each project gets a source
// directory and a registry entry with one host.
type installation struct {
	t    *testing.T
	exec string
}

func newInstallation(t *testing.T) *installation {
	exec := t.TempDir()
	t.Setenv("MADOCK_EXEC_DIR", exec)
	t.Setenv("MADOCK_RUN_DIR", t.TempDir())
	configs.CleanCache()
	t.Cleanup(configs.CleanCache)
	return &installation{t: t, exec: exec}
}

// add registers name with host, and with ownHost in its committed
// .madock/config.xml when that is not empty.
func (in *installation) add(name, host, ownHost string) {
	in.t.Helper()
	source := filepath.Join(in.t.TempDir(), name)
	if err := os.MkdirAll(filepath.Join(source, ".madock"), 0o755); err != nil {
		in.t.Fatal(err)
	}
	if ownHost != "" {
		in.write(filepath.Join(source, ".madock", "config.xml"), "", ownHost)
	}
	in.write(filepath.Join(in.exec, "projects", name, "config.xml"), source, host)
}

func (in *installation) write(file, path, host string) {
	in.t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		in.t.Fatal(err)
	}
	pathLine := ""
	if path != "" {
		pathLine = "<path>" + path + "</path>"
	}
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            ` + pathLine + `
            <nginx>
                <hosts>
                    <base>
                        <name>` + host + `</name>
                    </base>
                </hosts>
            </nginx>
        </default>
    </scopes>
</config>
`
	if err := os.WriteFile(file, []byte(xml), 0o644); err != nil {
		in.t.Fatal(err)
	}
}

func (in *installation) registryFile(name string) string {
	data, err := os.ReadFile(filepath.Join(in.exec, "projects", name, "config.xml"))
	if err != nil {
		in.t.Fatal(err)
	}
	return string(data)
}

// The case it exists for: a copy restored next to its original carries a
// suffix, and takes the original's name back once the original is gone. While
// the original is there the proxy would refuse both, so nothing is written.
func TestARestoredCopyTakesItsNameBackOnlyOnceTheOriginalIsGone(t *testing.T) {
	in := newInstallation(t)
	in.add("shop", "shop.test", "")
	in.add("shop-r", "shop-r.test", "")

	_, err := apply("shop-r", []string{"shop-r.test=shop.test"})
	if err == nil || !strings.Contains(err.Error(), `Domain "shop.test" is used in projects:`) {
		t.Fatalf("renamed onto a name another project routes: %v", err)
	}
	if !strings.Contains(in.registryFile("shop-r"), "<name>shop-r.test</name>") {
		t.Fatal("the refused rename was written")
	}

	if err := os.RemoveAll(filepath.Join(in.exec, "projects", "shop")); err != nil {
		t.Fatal(err)
	}
	configs.CleanCache()

	done, err := apply("shop-r", []string{"shop-r.test=shop.test"})
	if err != nil {
		t.Fatal(err)
	}
	if got := in.registryFile("shop-r"); !strings.Contains(got, "<name>shop.test</name>") {
		t.Fatalf("the registry still says:\n%s", got)
	}
	configs.CleanCache()
	if got := configs.GetProjectConfig("shop-r")["nginx/hosts/base/name"]; got != "shop.test" {
		t.Fatalf("the project reads its host as %q", got)
	}
	if done.conf["nginx/hosts/base/name"] != "shop.test" {
		t.Fatalf("the configuration handed to the proxy step has %q", done.conf["nginx/hosts/base/name"])
	}
}

// A name in the project's committed file wins over the installation's copy,
// so writing the copy would change nothing anybody reads.
func TestANameFromTheProjectsOwnFileIsRefused(t *testing.T) {
	in := newInstallation(t)
	in.add("shop", "shop.test", "shop.test")

	_, err := apply("shop", []string{"shop.test=new.test"})
	if err == nil || !strings.Contains(err.Error(), "own .madock/config.xml") {
		t.Fatalf("renamed a host the project's own file sets: %v", err)
	}
	if !strings.Contains(in.registryFile("shop"), "<name>shop.test</name>") {
		t.Fatal("the refused rename was written")
	}
}

func TestAHostTheProjectDoesNotHaveIsRefused(t *testing.T) {
	in := newInstallation(t)
	in.add("shop", "shop.test", "")

	_, err := apply("shop", []string{"other.test=new.test"})
	if err == nil || !strings.Contains(err.Error(), "its hosts: shop.test") {
		t.Fatalf("got %v", err)
	}
}

func TestParseSets(t *testing.T) {
	bad := []string{"shop.test", "=new.test", "shop.test=", "shop.test=shop.test", "shop.test=bad host"}
	for _, s := range bad {
		if _, err := parseSets([]string{s}); err == nil {
			t.Errorf("--set %q accepted", s)
		}
	}
	if _, err := parseSets([]string{"a.test=b.test", "a.test=c.test"}); err == nil {
		t.Error("one name renamed twice accepted")
	}
	got, err := parseSets([]string{" a.test = b.test "})
	if err != nil || len(got) != 1 || got[0].from != "a.test" || got[0].to != "b.test" {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestDuplicateWithin(t *testing.T) {
	conf := map[string]string{
		"nginx/hosts/base/name":  "a.test",
		"nginx/hosts/admin/name": "a.test",
	}
	if duplicateWithin(conf) != "a.test" {
		t.Error("a host declared twice in one project was not found")
	}
}
