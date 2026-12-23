package project

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/testenv"
)

// platformsWithManticore is every platform that ships a search engine at all.
// The snippet is one file, but each platform includes it by a line of its own.
var platformsWithManticore = []string{
	"custom",
	"magento2",
	"prestashop",
	"shopware",
	"sylius",
	"woocommerce",
}

func TestManticoreIsOffByDefault(t *testing.T) {
	for _, platform := range platformsWithManticore {
		t.Run(platform, func(t *testing.T) {
			env := testenv.SetupWith(t, "searchoff", "searchoff.test", map[string]string{"platform": platform})
			MakeConf(env.ProjectName)

			if compose := readCompose(t, env); strings.Contains(compose, "manticore") {
				t.Error("docker-compose.yml mentions manticore although nobody asked for it")
			}
		})
	}
}

// TestManticoreRendersOnEveryPlatform switches the service on the way
// service:enable does, by the one key, so the image and its version have to
// come from the embedded defaults.
//
// The address in front of both ports is the point: Manticore asks for no
// password, and a port on every interface of a machine with a public address
// hands the index to whoever finds it.
func TestManticoreRendersOnEveryPlatform(t *testing.T) {
	image := regexp.MustCompile(`\n    image: manticoresearch/manticore:(\d+\.\d+\.\d+)\n`)

	for _, platform := range platformsWithManticore {
		t.Run(platform, func(t *testing.T) {
			env := testenv.SetupWith(t, "searchon", "searchon.test", map[string]string{"platform": platform})
			projectConfigPath := filepath.Join(env.ExecDir, "projects", env.ProjectName, "config.xml")
			configs.SaveInFile(projectConfigPath, map[string]string{"search/manticore/enabled": "true"}, "default")
			configs.CleanCache()

			MakeConf(env.ProjectName)
			compose := testenv.Normalise(readCompose(t, env), env)

			if !strings.Contains(compose, "\n  manticore:\n") {
				t.Fatal("no manticore service in docker-compose.yml")
			}
			found := image.FindStringSubmatch(compose)
			if found == nil {
				t.Fatal("the image was not resolved from the embedded defaults")
			}
			for _, port := range []string{"9308", "9306"} {
				if !strings.Contains(compose, `- "127.0.0.1:<PORT>:`+port+`"`) {
					t.Errorf("port %s is not published on the loopback address", port)
				}
			}
			volume := "manticore_vlm_" + found[1]
			if !strings.Contains(compose, "- "+volume+":/var/lib/manticore\n") {
				t.Errorf("the data directory is not on the volume %s", volume)
			}
			if !strings.Contains(compose, "\n  "+volume+":") {
				t.Errorf("the volume %s is mounted and never declared, so compose refuses the file", volume)
			}
		})
	}
}
