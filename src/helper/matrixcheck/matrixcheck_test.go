package matrixcheck

import (
	"strings"
	"testing"
)

func magento247(over map[string]string) map[string]string {
	conf := map[string]string{
		"platform":                  "magento2",
		"language":                  "php",
		"php/version":               "8.3",
		"db/enabled":                "true",
		"db/type":                   "mysql",
		"db/version":                "10.6",
		"search/opensearch/enabled": "true",
		"search/opensearch/version": "2.12.1",
		"redis/enabled":             "false",
		"redis/version":             "9.9",
	}
	for k, v := range over {
		conf[k] = v
	}
	return conf
}

// Magento 2.4.7 supports PHP 8.3 at most (Adobe's requirements, the matrix's
// line). 8.4 is past it and is named; the matrix's own line and anything older
// are not, since the matrix has no floor to hold them against.
func TestAVersionPastTheLineIsNamed(t *testing.T) {
	got := Outside(magento247(map[string]string{"php/version": "8.4"}), "2.4.7")
	if len(got) != 1 || !strings.Contains(got[0], "php/version 8.4 is newer than magento2 2.4.7 supports (8.3") {
		t.Fatalf("got %q", got)
	}

	for _, php := range []string{"8.3", "8.2"} {
		if got := Outside(magento247(map[string]string{"php/version": php}), "2.4.7"); len(got) != 0 {
			t.Errorf("php %s: %q", php, got)
		}
	}
}

// A new Shopware 6.7.6 gets PHP 8.4, and 8.5 is supported as well: the line is
// what the release supports, not what a new project gets.
func TestTheLineIsTheNewestSupportedVersion(t *testing.T) {
	tests := []struct{ shopware, php, line string }{
		{"6.7.17.1", "8.4", ""},
		{"6.7.17.1", "8.5", ""},
		{"6.7.17.1", "8.6", "8.5"},
		{"6.7.5.1", "8.4", ""},
		{"6.7.5.1", "8.5", "8.4"},
		{"6.6.10.11", "8.5", ""},
		{"6.6.10.10", "8.5", "8.4"},
		{"6.6.9.0", "8.4", "8.3"},
	}
	for _, tt := range tests {
		got := Outside(map[string]string{"platform": "shopware", "php/version": tt.php}, tt.shopware)
		if tt.line == "" {
			if len(got) != 0 {
				t.Errorf("shopware %s on php %s: %q", tt.shopware, tt.php, got)
			}
			continue
		}
		if len(got) != 1 || !strings.Contains(got[0], "supports ("+tt.line+" by the matrix)") {
			t.Errorf("shopware %s on php %s: %q, want a warning naming %s", tt.shopware, tt.php, got, tt.line)
		}
	}
}

// Shopware recommends MariaDB 11.4 from 6.6 on, tests on the 11 line and, from
// 6.7.14.0, on 12.3 (checked 2027-01-01). 6.5 stays at 10.11.
func TestShopwareMariaDBLines(t *testing.T) {
	tests := []struct{ shopware, mariadb, line string }{
		{"6.7.17.1", "11.4", ""},
		{"6.7.17.1", "12.3", ""},
		{"6.7.17.1", "12.4", "12.3"},
		{"6.7.13.1", "11.8", ""},
		{"6.7.13.1", "12.3", "11.8"},
		{"6.6.0.0", "11.4", ""},
		{"6.5.8.0", "11.4", "10.11"},
	}
	for _, tt := range tests {
		got := Outside(map[string]string{
			"platform": "shopware", "db/enabled": "true", "db/type": "mysql", "db/version": tt.mariadb,
		}, tt.shopware)
		if tt.line == "" {
			if len(got) != 0 {
				t.Errorf("shopware %s on mariadb %s: %q", tt.shopware, tt.mariadb, got)
			}
			continue
		}
		if len(got) != 1 || !strings.Contains(got[0], "supports ("+tt.line+" by the matrix)") {
			t.Errorf("shopware %s on mariadb %s: %q, want a warning naming %s", tt.shopware, tt.mariadb, got, tt.line)
		}
	}
}

// Shopware recommends OpenSearch 2.17.1 from 6.6 on, runs on any 2.x and, from
// 6.7.3.1, on 3.1 (checked 2027-01-01). 6.5 stays at 2.8.
func TestShopwareOpenSearchLines(t *testing.T) {
	tests := []struct{ shopware, opensearch, line string }{
		{"6.7.17.1", "2.19.1", ""},
		{"6.7.17.1", "3.1.0", ""},
		{"6.7.17.1", "3.2.0", "3.1.0"},
		{"6.7.3.0", "2.19.1", ""},
		{"6.7.3.0", "3.1.0", "2.19.0"},
		{"6.6.0.0", "2.19.1", ""},
		{"6.5.8.0", "2.19.1", "2.8.0"},
	}
	for _, tt := range tests {
		got := Outside(map[string]string{
			"platform": "shopware", "search/opensearch/enabled": "true", "search/opensearch/version": tt.opensearch,
		}, tt.shopware)
		if tt.line == "" {
			if len(got) != 0 {
				t.Errorf("shopware %s on opensearch %s: %q", tt.shopware, tt.opensearch, got)
			}
			continue
		}
		if len(got) != 1 || !strings.Contains(got[0], "supports ("+tt.line+" by the matrix)") {
			t.Errorf("shopware %s on opensearch %s: %q, want a warning naming %s", tt.shopware, tt.opensearch, got, tt.line)
		}
	}
}

// Node is supported by its major, so a later 24 is within "24.24.0"; Redis and
// Valkey go as far as Shopware's own tests do (checked 2027-01-01).
func TestShopwareNodeAndRedisLines(t *testing.T) {
	tests := []struct{ shopware, key, version, line string }{
		{"6.7.17.1", "nodejs", "24.99.0", ""},
		{"6.7.17.1", "nodejs", "25.3.0", ""},
		{"6.7.17.1", "nodejs", "26.0.0", "25"},
		{"6.7.4.0", "nodejs", "25.3.0", "24.24.0"},
		{"6.6.10.5", "nodejs", "24.1.0", ""},
		{"6.6.10.0", "nodejs", "24.1.0", "23"},
		{"6.6.0.0", "nodejs", "22.24.0", "20.20.2"},
		{"6.5.6.0", "nodejs", "20.20.2", ""},
		{"6.5.0.0", "nodejs", "20.20.2", "18.20.8"},
		{"6.7.6.0", "redis", "8.2", ""},
		{"6.7.5.0", "redis", "8.2", "7.2"},
		{"6.7.6.0", "valkey", "9.0.0", ""},
		{"6.7.5.0", "valkey", "9.0.0", "8.1.3"},
	}
	for _, tt := range tests {
		got := Outside(map[string]string{
			"platform": "shopware", tt.key + "/enabled": "true", tt.key + "/version": tt.version,
		}, tt.shopware)
		if tt.line == "" {
			if len(got) != 0 {
				t.Errorf("shopware %s on %s %s: %q", tt.shopware, tt.key, tt.version, got)
			}
			continue
		}
		if len(got) != 1 || !strings.Contains(got[0], "supports ("+tt.line+" by the matrix)") {
			t.Errorf("shopware %s on %s %s: %q, want a warning naming %s", tt.shopware, tt.key, tt.version, got, tt.line)
		}
	}
}

// A patch above the matrix's line is on that line: OpenSearch 2.12.1 for
// Adobe's 2.12.0. A disabled service is not checked at all — redis 9.9 above.
func TestOnlyTheLineCountsAndOnlyWhatRuns(t *testing.T) {
	if got := Outside(magento247(nil), "2.4.7"); len(got) != 0 {
		t.Fatalf("got %q", got)
	}
	got := Outside(magento247(map[string]string{"redis/enabled": "true"}), "2.4.7")
	if len(got) != 1 || !strings.HasPrefix(got[0], "redis/version 9.9") {
		t.Errorf("an enabled redis past the line: %q", got)
	}
}

// The matrix's db line is for its own engine: MySQL 8.4 is not read against
// MariaDB 10.6.
func TestTheDatabaseIsComparedOnlyWithItsOwnEngine(t *testing.T) {
	mysql := magento247(map[string]string{"db/repository": "mysql", "db/version": "99.0"})
	if got := Outside(mysql, "2.4.7"); len(got) != 0 {
		t.Errorf("a MySQL version was held against the MariaDB line: %q", got)
	}
	if got := Outside(magento247(map[string]string{"db/version": "11.4"}), "2.4.7"); len(got) != 1 {
		t.Errorf("MariaDB 11.4 on 2.4.7: %q", got)
	}
}

// OpenSearch on a Magento older than 2.4.3-p2 is NotCompatible in the matrix.
func TestATooolTheMatrixCallsNotCompatibleIsNamed(t *testing.T) {
	got := Outside(magento247(nil), "2.4.2")
	found := false
	for _, line := range got {
		if strings.Contains(line, "opensearch does not run with magento2 2.4.2") {
			found = true
		}
	}
	if !found {
		t.Errorf("got %q", got)
	}
}

// Medusa's matrix answers db with an image, "postgres:17". That is no version,
// and read as one it sorts below everything, so any configured db would be
// "newer".
func TestAnAnswerThatIsNoVersionIsNotCompared(t *testing.T) {
	conf := map[string]string{
		"platform": "medusa", "language": "nodejs",
		"db/enabled": "true", "db/type": "postgresql", "db/version": "17",
	}
	if got := Outside(conf, "2"); len(got) != 0 {
		t.Errorf("got %q", got)
	}
}

func TestAPlatformWithoutAMatrixSaysNothing(t *testing.T) {
	if got := Outside(map[string]string{"platform": "no-such", "php/version": "99"}, "1.0"); got != nil {
		t.Errorf("got %q", got)
	}
}
