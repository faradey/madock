package projects

import (
	"os"
	"testing"

	configs2 "github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/model/versions"
	magento2 "github.com/faradey/madock/v4/src/model/versions/magento2"
)

func TestMagento2ConfigSets(t *testing.T) {
	// Test that Magento2 function sets expected config values
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform:        "magento2",
		PlatformVersion: "2.4.7",
		Php:             "8.3",
		Db:              "10.6",
		Composer:        "2",
		SearchEngine:    "OpenSearch",
		Elastic:         "8.11.4",
		OpenSearch:      "2.12.0",
		Redis:           "7.2",
		RabbitMQ:        "3.13",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "magento",
		"db/password":         "magento",
		"db/database":         "magento",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
		"rabbitmq/enabled":    "false",
	}
	projectConf := map[string]string{}

	// Call the function
	Magento2(config, defVersions, generalConf, projectConf)

	// Verify key settings were applied
	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}

	// Check that config has expected number of settings
	if len(config.Lines) == 0 {
		t.Error("Magento2() should set multiple config values")
	}
}

func TestMagento2WithElasticsearch(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform:        "magento2",
		PlatformVersion: "2.4.5",
		Php:             "8.1",
		Db:              "10.4",
		Composer:        "2",
		SearchEngine:    "Elasticsearch",
		Elastic:         "7.17.5",
		OpenSearch:      "NotCompatible",
		Redis:           "6.2",
		RabbitMQ:        "3.9",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "magento",
		"db/password":         "magento",
		"db/database":         "magento",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
		"rabbitmq/enabled":    "false",
	}
	projectConf := map[string]string{}

	Magento2(config, defVersions, generalConf, projectConf)

	// Function should complete without panic
	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

func TestMagento2WithCustomDbRepo(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform:        "magento2",
		PlatformVersion: "2.4.7",
		Php:             "8.3",
		Db:              "mysql:8.0", // Custom repository:version format
		Composer:        "2",
		SearchEngine:    "OpenSearch",
		Elastic:         "8.11.4",
		OpenSearch:      "2.12.0",
		Redis:           "7.2",
		RabbitMQ:        "3.13",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "magento",
		"db/password":         "magento",
		"db/database":         "magento",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
		"rabbitmq/enabled":    "false",
	}
	projectConf := map[string]string{}

	Magento2(config, defVersions, generalConf, projectConf)

	// Function should handle repository:version format
	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

func TestShopifyConfigSets(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform: "shopify",
		Php:      "8.1",
		NodeJs:   "18.15.0",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"nodejs/version":      "18.15.0",
	}
	projectConf := map[string]string{}

	Shopify(config, defVersions, generalConf, projectConf)

	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

func TestCustomConfigSets(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform: "custom",
		Php:      "8.2",
		Db:       "10.6",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "app",
		"db/password":         "app",
		"db/database":         "app",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
	}
	projectConf := map[string]string{}

	Custom(config, defVersions, generalConf, projectConf)

	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

func TestShopwareConfigSets(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform: "shopware",
		Php:      "8.2",
		Db:       "10.6",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "shopware",
		"db/password":         "shopware",
		"db/database":         "shopware",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
	}
	projectConf := map[string]string{}

	Shopware(config, defVersions, generalConf, projectConf)

	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

// A new Shopware project got the installation's default, Node 18, whatever its
// release asks for; Shopware 6.6 and later refuse to build on it.
func TestShopwareGetsTheNodeOfItsRelease(t *testing.T) {
	general := map[string]string{"nodejs/version": "18.15.0"}
	tests := []struct{ node, want string }{
		{"24.24.0", "24.24.0"},
		{"", "18.15.0"},
	}
	for _, tt := range tests {
		config := new(configs2.ConfigLines)
		Shopware(config, versions.ToolsVersions{Platform: "shopware", NodeJs: tt.node}, general, map[string]string{})
		if got := config.Lines["nodejs/version"]; got != tt.want {
			t.Errorf("matrix node %q: nodejs/version = %q, want %q", tt.node, got, tt.want)
		}
	}
}

func TestPrestaShopConfigSets(t *testing.T) {
	config := new(configs2.ConfigLines)
	defVersions := versions.ToolsVersions{
		Platform: "prestashop",
		Php:      "8.1",
		Db:       "10.6",
	}
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "prestashop",
		"db/password":         "prestashop",
		"db/database":         "prestashop",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
	}
	projectConf := map[string]string{}

	PrestaShop(config, defVersions, generalConf, projectConf)

	if config.Lines == nil {
		t.Fatal("Config lines should not be nil")
	}
}

func TestMagento2_248_ConfigValues(t *testing.T) {
	defVersions := magento2.GetVersions("2.4.8")
	config := new(configs2.ConfigLines)
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "magento",
		"db/password":         "magento",
		"db/database":         "magento",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
		"rabbitmq/enabled":    "false",
	}
	projectConf := map[string]string{}

	Magento2(config, defVersions, generalConf, projectConf)

	expected := map[string]string{
		"php/version":                  "8.4",
		"php/enabled":                  "true",
		"php/composer/version":         "2",
		"db/version":                   "11.4",
		"search/opensearch/enabled":    "true",
		"search/opensearch/version":    "2.19.0",
		"search/elasticsearch/enabled": "false",
		"redis/version":                "8.0",
		"rabbitmq/version":             "4.1",
		"public_dir":                   "pub",
	}

	for key, want := range expected {
		got, ok := config.Lines[key]
		if !ok {
			t.Errorf("config key %q not set", key)
			continue
		}
		if got != want {
			t.Errorf("config[%q] = %q, want %q", key, got, want)
		}
	}
}

func TestMagento2_248_ConfigSaveRoundTrip(t *testing.T) {
	defVersions := magento2.GetVersions("2.4.8")
	config := new(configs2.ConfigLines)
	generalConf := map[string]string{
		"timezone":            "UTC",
		"php/xdebug/ide_key":  "PHPSTORM",
		"php/xdebug/enabled":  "false",
		"php/ioncube/enabled": "false",
		"db/root_password":    "password",
		"db/user":             "magento",
		"db/password":         "magento",
		"db/database":         "magento",
		"redis/enabled":       "false",
		"nodejs/enabled":      "false",
		"nodejs/version":      "18.15.0",
		"rabbitmq/enabled":    "false",
	}
	projectConf := map[string]string{}

	Magento2(config, defVersions, generalConf, projectConf)

	// Save to temp file
	tmpFile, err := os.CreateTemp("", "madock-config-*.xml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	configs2.SaveInFile(tmpFile.Name(), config.Lines, "default")

	// Parse back
	parsed := configs2.ParseXmlFile(tmpFile.Name())

	// Verify key values survive the round-trip (stored under scopes/default/)
	checks := map[string]string{
		"scopes/default/php/version":               "8.4",
		"scopes/default/php/enabled":               "true",
		"scopes/default/db/version":                "11.4",
		"scopes/default/search/opensearch/enabled": "true",
		"scopes/default/search/opensearch/version": "2.19.0",
		"scopes/default/redis/version":             "8.0",
		"scopes/default/rabbitmq/version":          "4.1",
		"scopes/default/public_dir":                "pub",
	}

	for key, want := range checks {
		got, ok := parsed[key]
		if !ok {
			t.Errorf("parsed config missing key %q", key)
			continue
		}
		if got != want {
			t.Errorf("parsed[%q] = %q, want %q", key, got, want)
		}
	}
}

// Test version format parsing
func TestDbVersionFormatParsing(t *testing.T) {
	tests := []struct {
		input      string
		expectRepo bool
	}{
		{"10.6", false},
		{"mysql:8.0", true},
		{"mariadb:10.6", true},
		{"percona:8.0", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			// This documents the expected behavior of version parsing
			// The format "repository:version" is split by ":"
			// If no ":" is present, the whole string is the version
			t.Logf("Input %q: hasRepo=%v", tt.input, tt.expectRepo)
		})
	}
}

// A node preset defaults to no database and no Redis, and must not overrule a
// project that asked for them.
//
// The two are different, and this branch used to do the second: whatever the
// project had set was replaced in silence, while the php branch of the same
// function reads the same keys and carries a comment saying it respects them.
//
// Found when our own BigCommerce line was decided — Core is Node with Prisma
// and BullMQ, so it needs both, and the preset forbade exactly that. The
// workaround was `platform custom` with the stack spelled out by hand.
func TestBigcommerceNodePresetDoesNotOverruleTheProject(t *testing.T) {
	defVersions := versions.ToolsVersions{
		Platform:        "bigcommerce",
		PlatformVersion: "catalyst",
		NodeJs:          "22.20.0",
	}
	generalConf := map[string]string{"timezone": "UTC"}

	t.Run("silent by default", func(t *testing.T) {
		config := new(configs2.ConfigLines)

		Bigcommerce(config, defVersions, generalConf, map[string]string{})

		if got := config.Lines["redis/enabled"]; got != "false" {
			t.Errorf("redis/enabled = %q, want false — a storefront needs none", got)
		}
		if got := config.Lines["db/type"]; got != "" {
			t.Errorf("db/type = %q, want empty", got)
		}
	})

	t.Run("what the project asked for survives", func(t *testing.T) {
		config := new(configs2.ConfigLines)

		Bigcommerce(config, defVersions, generalConf, map[string]string{
			"redis/enabled": "true",
			"db/type":       "mysql",
		})

		if got := config.Lines["redis/enabled"]; got != "true" {
			t.Errorf("redis/enabled = %q, want true — the project asked for it", got)
		}
		if got := config.Lines["db/type"]; got != "mysql" {
			t.Errorf("db/type = %q, want mysql — the project asked for it", got)
		}
	})

	t.Run("an explicit no is still a no", func(t *testing.T) {
		// The value equals the default, and that must not make it a special
		// case: a project saying "false" and a project saying nothing are the
		// same outcome for a reason, not by accident.
		config := new(configs2.ConfigLines)

		Bigcommerce(config, defVersions, generalConf, map[string]string{"redis/enabled": "false"})

		if got := config.Lines["redis/enabled"]; got != "false" {
			t.Errorf("redis/enabled = %q, want false", got)
		}
	})
}
