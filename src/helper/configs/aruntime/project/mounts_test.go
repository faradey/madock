package project

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGeneratedFileMountsListsOnlyWhatMakeConfWrote(t *testing.T) {
	runtime := t.TempDir()
	ctx := filepath.Join(runtime, "ctx")
	for name, body := range map[string]string{
		"nginx.conf":             "server {}\n",
		"nginx-vhost.d/a.conf":   "a\n",
		"nginx-vhost.d/b/c.conf": "c\n",
		"users":                  "u\n",
	} {
		p := filepath.Join(ctx, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	config := `{"services": {
		"nginx": {"volumes": [
			{"type": "bind", "source": "` + filepath.Join(runtime, "src") + `", "target": "/var/www/html"},
			{"type": "bind", "source": "` + filepath.Join(ctx, "nginx.conf") + `", "target": "/etc/nginx/conf.d/default.conf"},
			{"type": "bind", "source": "./ctx/nginx-vhost.d", "target": "/etc/nginx/vhost.d"},
			{"type": "bind", "source": "` + filepath.Join(ctx, "users") + `", "target": "/etc/users", "read_only": true},
			{"type": "bind", "source": "` + filepath.Join(ctx, "missing.conf") + `", "target": "/etc/missing.conf"},
			{"type": "volume", "source": "dbdata", "target": "/var/lib/mysql"}
		]},
		"db": {"volumes": [{"type": "bind", "source": "` + filepath.Join(ctx, "nginx.conf") + `", "target": "/elsewhere"}]}
	}}`

	got, err := generatedFileMounts([]byte(config), runtime, "nginx")
	if err != nil {
		t.Fatal(err)
	}

	want := []FileMount{
		{Source: filepath.Join(ctx, "nginx.conf"), Target: "/etc/nginx/conf.d/default.conf"},
		{Source: filepath.Join(ctx, "nginx-vhost.d", "a.conf"), Target: "/etc/nginx/vhost.d/a.conf"},
		{Source: filepath.Join(ctx, "nginx-vhost.d", "b", "c.conf"), Target: "/etc/nginx/vhost.d/b/c.conf"},
		{Source: filepath.Join(ctx, "users"), Target: "/etc/users", ReadOnly: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mounts\n got %+v\nwant %+v", got, want)
	}
}

func TestGeneratedFileMountsOfAnUndeclaredServiceIsNone(t *testing.T) {
	got, err := generatedFileMounts([]byte(`{"services": {}}`), t.TempDir(), "nginx")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, err %v", got, err)
	}
}
