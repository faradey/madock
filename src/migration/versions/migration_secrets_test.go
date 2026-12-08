package versions

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
)

// A migration that rewrites a config reads it with ParseXmlFile, which
// decrypts, and the file it writes back must hold the secrets encrypted again.
// The 4.7.0 os/version pin and the 3.9.8 renames wrote them in plain text: on a
// live server on 2026-12-08 the pin turned every ENC: password of every
// project into its plain value in the registry config.
//
// madock installs no provider itself, so the tests install one. It only has to
// be reversible and recognisable; the real cipher is not under test here.

const secretValue = "s3cret-pw"

type sealingProvider struct{}

func (sealingProvider) Encrypt(_, plaintext string) (string, error) {
	if plaintext == "" || strings.HasPrefix(plaintext, "ENC:") {
		return plaintext, nil
	}
	return "ENC:" + reverse(plaintext), nil
}

func (sealingProvider) Decrypt(_, ciphertext string) (string, error) {
	if !strings.HasPrefix(ciphertext, "ENC:") {
		return ciphertext, nil
	}
	return reverse(strings.TrimPrefix(ciphertext, "ENC:")), nil
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func withSealingProvider(t *testing.T) {
	t.Helper()
	configs.SetSecretsProvider(sealingProvider{})
	t.Cleanup(func() { configs.SetSecretsProvider(nil) })
}

// assertSealed checks the file, not the parsed map: reading decrypts, so the
// map looks the same whether the file holds ciphertext or the password.
func assertSealed(t *testing.T, path string) {
	t.Helper()
	body := read(t, path)
	if strings.Contains(body, secretValue) {
		t.Errorf("%s holds the password in plain text after the migration:\n%s", path, body)
	}
	if !strings.Contains(body, "<password>ENC:"+reverse(secretValue)+"</password>") {
		t.Errorf("%s lost the encrypted password:\n%s", path, body)
	}
	configs.CleanCache()
	if got := configs.ParseXmlFile(path)["scopes/default/db/password"]; got != secretValue {
		t.Errorf("%s: the password reads back as %q, want %q", path, got, secretValue)
	}
}

func TestV470_ThePinKeepsSecretsEncrypted(t *testing.T) {
	withSealingProvider(t)
	_, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	write(t, registryConfig, strings.Replace(registryWithPath(projectDir),
		"<platform>custom</platform>",
		"<platform>custom</platform>\n            <db><password>ENC:"+reverse(secretValue)+"</password></db>", 1))
	write(t, filepath.Join(projectDir, ".madock", "config.xml"), ownFileWithoutOS)

	V470()

	if got := effectiveOS(t, "shop"); got != osVersionBefore470 {
		t.Fatalf("project builds on %q after the migration, want %q", got, osVersionBefore470)
	}
	assertSealed(t, registryConfig)
}

func TestV398_TheRenameKeepsSecretsEncrypted(t *testing.T) {
	withSealingProvider(t)
	_, registry, _ := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	write(t, registryConfig, strings.Replace(oldSpelling,
		"<platform>custom</platform>",
		"<platform>custom</platform>\n            <db><password>ENC:"+reverse(secretValue)+"</password></db>", 1))

	V398()

	if got := configs.ParseXmlFile(registryConfig)["scopes/default/nodejs/embedded/enabled"]; got != "true" {
		t.Fatalf("the rename did not happen: nodejs/embedded/enabled is %q", got)
	}
	assertSealed(t, registryConfig)
}
