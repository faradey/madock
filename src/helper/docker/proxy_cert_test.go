package docker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs/aruntime/nginx"
	"github.com/faradey/madock/v4/src/helper/testenv"
)

// stubCertificate makes the CA without openssl and the system's store, as an
// installation without one gets it.
func stubCertificate(t *testing.T) *int {
	t.Helper()
	calls := 0
	old := generateSslCert
	generateSslCert = func(ctxPath string, _ bool) {
		calls++
		if err := os.WriteFile(filepath.Join(ctxPath, "madockCA.pem"), []byte("the CA"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { generateSslCert = old })
	return &calls
}

// The first project of a new installation is rendered when there is no CA yet.
func TestTheFirstProjectsBuildContextCarriesTheCA(t *testing.T) {
	env := testenv.SetupWith(t, "firstca", "firstca.test", nil)
	setGeneral("nginx/ssl/enabled", "true")
	calls := stubCertificate(t)
	nginx.MakeConf(env.ProjectName)

	if !renderWithCertificate(env.ProjectName, true, true) || *calls != 1 {
		t.Errorf("the certificate was issued %d times, want once and reported", *calls)
	}
	got, err := os.ReadFile(filepath.Join(env.ExecDir, "aruntime", "projects", env.ProjectName, "ctx", "madockCA.crt"))
	if err != nil || string(got) != "the CA" {
		t.Errorf("the build context holds %q (%v), want the CA: the next start would rebuild the app container", got, err)
	}
}

// A proxy started for the first time gets a certificate whatever the hosts say,
// a running one only when they changed, and a project outside it none.
func TestWhenACertificateIsIssued(t *testing.T) {
	for _, c := range []struct {
		name                        string
		proxied, proxyDown, started bool
		want                        bool
	}{
		{"first start of the proxy", true, true, false, true},
		{"proxy down, started before", true, true, true, false},
		{"proxy up", true, false, false, false},
		{"project without the proxy", false, true, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := testenv.SetupWith(t, "whencert", "whencert.test", nil)
			setGeneral("nginx/ssl/enabled", "false") // so the hosts are covered
			calls := stubCertificate(t)
			nginx.MakeConf(env.ProjectName)
			marker := filepath.Join(env.ExecDir, "cache", "conf-cache")
			if c.started {
				if err := os.WriteFile(marker, nil, 0o644); err != nil {
					t.Fatal(err)
				}
			} else {
				_ = os.Remove(marker)
			}
			if got := renderWithCertificate(env.ProjectName, c.proxied, c.proxyDown); got != c.want || (*calls == 1) != c.want {
				t.Errorf("issued=%v after %d calls, want %v", got, *calls, c.want)
			}
		})
	}
}
