package shopware

import "testing"

// "6.10" >= "6.5" is false as a string, so a two-digit Shopware minor got no
// PHP, no database and no search engine at all — every answer was "".
func TestTwoDigitMinorIsLaterThanOneDigit(t *testing.T) {
	got := GetVersions("6.10.0.0")
	want := map[string][2]string{
		"Php":        {got.Php, "8.4"},
		"Db":         {got.Db, "11.4"},
		"OpenSearch": {got.OpenSearch, "2.17.1"},
		"Composer":   {got.Composer, "2"},
		"Redis":      {got.Redis, "7.2"},
		"RabbitMQ":   {got.RabbitMQ, "3.13"},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("6.10.0.0: %s = %q, want %q", name, pair[0], pair[1])
		}
	}
}

// "engines" of Shopware's administration and storefront (checked 2027-01-01).
func TestNodeIsOneTheReleaseBuildsOn(t *testing.T) {
	for ver, node := range map[string]string{
		"6.7.17.1": "24.24.0", "6.7.0.0": "24.24.0", "6.6.10.5": "22.24.0", "6.6.10.0": "22.24.0",
		"6.6.9.0": "20.20.2", "6.5.8.0": "18.20.8", "6.5.0.0": "18.20.8", "6.4.20.2": "16.20.2",
	} {
		if got := GetVersions(ver).NodeJs; got != node {
			t.Errorf("Shopware %s: Node %q, want %q", ver, got, node)
		}
	}
}

func TestCurrentReleasesAreUnchanged(t *testing.T) {
	tests := []struct{ ver, php string }{
		// The "php" requirement of shopware/core (checked 2027-01-01).
		{"6.7.17.1", "8.4"},
		{"6.7.6.0", "8.4"},
		{"6.7.0.0", "8.4"},
		{"6.6.10.11", "8.4"},
		{"6.6.10.0", "8.4"},
		{"6.6.9.0", "8.3"},
		{"6.6.0.0", "8.3"},
		// Shopware recommends 8.2 for 6.5 (checked 2026-10-15).
		{"6.5.8.0", "8.2"},
		{"6.4.20.2", "8.1"},
		{"6.3.5.0", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := GetPhpVersion(tt.ver); got != tt.php {
			t.Errorf("GetPhpVersion(%q) = %q, want %q", tt.ver, got, tt.php)
		}
	}
}
