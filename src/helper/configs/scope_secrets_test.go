package configs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// scope:set and scope:add read the registry config with ParseXmlFile, which
// decrypts, and write it back. They wrote the secrets in plain text, the same
// fault as the 4.7.0 migration (found 2026-12-08). The provider here only has
// to be reversible and recognisable; the real cipher is not under test here.

type prefixProvider struct{}

func (prefixProvider) Encrypt(_, plaintext string) (string, error) {
	if plaintext == "" || strings.HasPrefix(plaintext, "ENC:") {
		return plaintext, nil
	}
	return "ENC:x" + plaintext, nil
}

func (prefixProvider) Decrypt(_, ciphertext string) (string, error) {
	return strings.TrimPrefix(ciphertext, "ENC:x"), nil
}

func TestScopeChangesKeepSecretsEncrypted(t *testing.T) {
	for name, change := range map[string]func() bool{
		"scope:set": func() bool { return SetScope("shop", "default") },
		"scope:add": func() bool { return AddScope("shop", "staging") },
	} {
		t.Run(name, func(t *testing.T) {
			execDir := t.TempDir()
			t.Setenv("MADOCK_EXEC_DIR", execDir)
			CleanCache()
			t.Cleanup(CleanCache)
			SetSecretsProvider(prefixProvider{})
			t.Cleanup(func() { SetSecretsProvider(nil) })

			file := filepath.Join(execDir, "projects", "shop", "config.xml")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			body := `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            <db><password>ENC:xs3cret-pw</password></db>
        </default>
    </scopes>
</config>
`
			if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}

			if !change() {
				t.Fatal("the scope change reported failure")
			}

			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), "<password>ENC:xs3cret-pw</password>") {
				t.Errorf("the password is no longer encrypted in the file:\n%s", raw)
			}
		})
	}
}
