package docker

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/nginx"
	"github.com/faradey/madock/v4/src/helper/testenv"
)

// twoRenderedProjects is an installation with two projects whose proxy blocks
// are cached, as after both have started, with the general settings below.
func twoRenderedProjects(t *testing.T) (*testenv.Env, *testenv.Env) {
	t.Helper()
	first := testenv.SetupWith(t, "rerenderfirst", "rerenderfirst.test", nil)
	setGeneral("nginx/ssl/enabled", "false") // no openssl, no system keychain
	nginx.MakeConf(first.ProjectName)
	second := testenv.AddProject(t, first, "rerendersecond", "rerendersecond.test", nil)
	nginx.MakeConf(second.ProjectName)
	if err := os.WriteFile(filepath.Join(first.ExecDir, "cache", "conf-cache"), []byte("config cache"), 0755); err != nil {
		t.Fatal(err)
	}
	return first, second
}

func setGeneral(key, value string) {
	configs2.SetParam(configs2.MainConfigCode, key, value, "default", configs2.MainConfigCode)
	configs2.CleanCache()
}

func stubReload(t *testing.T, err error) *int {
	t.Helper()
	calls := 0
	old := reloadProxyConf
	reloadProxyConf = func() error { calls++; return err }
	t.Cleanup(func() { reloadProxyConf = old })
	return &calls
}

// A general setting changed after both projects started reaches both server
// blocks, not only the block of the project the command runs for — a start
// re-renders its own block and reuses the cached ones, which is the gap this
// closes — and the running proxy is reloaded, its applied hash recorded, and
// the cache marker left as it was.
func TestRerenderReachesEveryProjectsBlock(t *testing.T) {
	first, _ := twoRenderedProjects(t)
	calls := stubReload(t, nil)

	setGeneral("proxy/rate_limit/burst", "7")
	if err := RerenderProxy(first.ProjectName); err != nil {
		t.Fatalf("RerenderProxy: %v", err)
	}

	conf, err := os.ReadFile(filepath.Join(first.ExecDir, "aruntime", "ctx", "proxy.conf"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(conf)
	for _, host := range []string{"rerenderfirst.test", "rerendersecond.test"} {
		if !strings.Contains(text, host) {
			t.Fatalf("%s lost its block:\n%s", host, text)
		}
	}
	if strings.Contains(text, "burst=200 ") {
		t.Errorf("a block still carries the old burst:\n%s", text)
	}
	if !strings.Contains(text, "burst=7 ") {
		t.Errorf("no block carries the new burst:\n%s", text)
	}
	if *calls != 1 {
		t.Errorf("reload ran %d times, want 1", *calls)
	}
	hash, err := os.ReadFile(filepath.Join(first.ExecDir, "cache", "proxy-conf-hash"))
	if err != nil || strings.TrimSpace(string(hash)) != proxyConfHash() {
		t.Errorf("applied hash = %q (%v), want the new proxy.conf's", hash, err)
	}
	if _, err := os.Stat(filepath.Join(first.ExecDir, "cache", "conf-cache")); err != nil {
		t.Errorf("the conf-cache marker was not put back: %v", err)
	}
}

// A reload that fails is returned, and the configuration is not recorded as
// applied, so the next start reloads it again.
func TestAFailedReloadIsNotRecordedAsApplied(t *testing.T) {
	first, _ := twoRenderedProjects(t)
	stubReload(t, errors.New("nginx refused it"))

	if err := RerenderProxy(first.ProjectName); err == nil {
		t.Fatal("a failed reload was reported as success")
	}
	if _, err := os.Stat(filepath.Join(first.ExecDir, "cache", "proxy-conf-hash")); err == nil {
		t.Error("the configuration was recorded as applied after the reload failed")
	}
}
