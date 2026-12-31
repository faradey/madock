package project

import (
	"os"
	"path/filepath"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/toolports"
)

// moveToolPorts gives the services of an isolated project their published ports
// back through a container of its own, and writes that container's
// configuration, or removes it when there is nothing to forward. See
// src/helper/toolports.
//
// Both files, because a service the project adds is in the override. The image
// is the shared proxy's: a machine that serves a site has it.
func moveToolPorts(projectName string, rendered map[string]string) {
	const compose, override = "docker-compose.yml", "docker-compose.override.yml"
	projectConf := configs.GetProjectConfig(projectName)
	conf := ""
	if projectConf["isolation/enabled"] == "true" {
		rendered[compose], rendered[override], conf = toolports.Inject(rendered[compose], rendered[override],
			projectConf["proxy/nginx/repository"]+":"+projectConf["proxy/nginx/version"])
	}

	file := filepath.Join(paths.MakeDirsByPath(paths.NewProjectPaths(projectName).CtxDir()), toolports.CtxFile)
	if conf == "" {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			logger.Fatalln("removing " + file + ": " + err.Error())
		}
		return
	}
	write(file, conf)
}
