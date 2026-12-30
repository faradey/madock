package export

import (
	"compress/gzip"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/cli/shell"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/dbtarget"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/sqldump"
)

type DbExportOutput struct {
	File string `json:"file"`
}

// dumpPrefix names the source in the file name. A dump taken from a shared
// database sits in this project's backup directory but holds another project's
// schema — and everything every other consumer of that schema keeps in it.
// Calling that file "local_" is how it ends up restored, or uploaded, as if it
// were this project's own data.
func dumpPrefix(target dbtarget.Target) string {
	if target.Shared {
		return "shared-" + target.Project + "_"
	}
	return "local_"
}

func init() {
	command.Register(&command.Definition{
		Aliases:    []string{"db:export"},
		JSONOutput: true,
		Handler:    Export,
		Help:       "Export database. Supports --json (-j) output",
		Category:   "database",
		ArgsType:   new(arg_struct.ControllerGeneralDbExport),
	})
}

func Export() {
	projectConf := configs.GetCurrentProjectConfig()
	args := attr.Parse(new(arg_struct.ControllerGeneralDbExport)).(*arg_struct.ControllerGeneralDbExport)

	name := strings.TrimSpace(args.Name)
	if len(name) > 0 {
		name += "_"
	}

	service := "db"
	if args.DBServiceName != "" {
		service = args.DBServiceName
	}

	projectName := configs.GetProjectName()
	target := dbtarget.MustResolve(projectConf, projectName, service)
	// The dump belongs to the project that asked for it, even when the data
	// lives on another project's server.
	dbsPath := paths.MakePrivateDir(paths.GetExecDirPath() + "/projects/" + projectName + "/backup/db/")

	var filePath string
	switch target.Type {
	case "postgresql":
		filePath = exportPostgresql(target, args, name, dbsPath)
	case "mongodb":
		filePath = exportMongodb(target, args, name, dbsPath)
	default:
		filePath = exportMysql(target, args, name, dbsPath)
	}

	if args.Json {
		if err := output.PrintJSON(DbExportOutput{File: filePath}); err != nil {
			logger.Fatal(err)
		}
		return
	}

	fmt.Println("Database export completed successfully")
	if target.Shared {
		fmt.Println("Source: " + target.Origin())
		if target.Type != "postgresql" && target.Type != "mongodb" {
			fmt.Println("Stored procedures, functions and events are not in the dump: the shared database's account may not read them")
		}
	}
	fmt.Println(filePath)
}

func exportMysql(target dbtarget.Target, args *arg_struct.ControllerGeneralDbExport, name, dbsPath string) string {
	ignoreTablesStr := ""
	ignoreTables := args.IgnoreTable
	if len(ignoreTables) > 0 {
		ignoreTablesStr = " --ignore-table=" + target.Database + "." + strings.Join(ignoreTables, " --ignore-table="+target.Database+".")
	}

	user := "mysql"
	if args.User != "" {
		user = args.User
	}

	filePath := dbsPath + dumpPrefix(target) + name + time.Now().Format("2006-01-02_15-04-05") + ".sql.gz"
	selectedFile, err := paths.CreatePrivate(filePath)
	if err != nil {
		logger.Fatal(err)
	}
	writer := gzip.NewWriter(selectedFile)

	// set -o pipefail so a mysqldump/mariadb-dump failure (e.g. unknown database,
	// auth error) propagates instead of being masked by the trailing `| sed`,
	// which would otherwise report success while writing an empty dump.
	login, loginPassword := target.Login()

	// A consumer of a shared database is granted SELECT, INSERT, UPDATE and
	// DELETE — not LOCK TABLES, which mysqldump takes by default. Dumping in a
	// single transaction needs no locks at all and is the better choice on
	// InnoDB anyway: it reads a consistent snapshot without stopping anyone
	// else's writes, which matters more when the server is shared.
	//
	// --skip-lock-tables is the other half, and without it the first was not
	// enough: mysqldump still issues a `FLUSH TABLES`, which needs RELOAD or
	// FLUSH_TABLES, and the consumer's account has neither. **Measured on a live
	// cluster on 2026-08-18**: `db:export` failed with error 1227 for every
	// consumer of the shared database — ShipLab, Pricesmith and the console — so
	// none of them could take a dump of their own data with the command that
	// exists for it, and the workaround was to dump from the provider, as root,
	// which reaches every other project's tables too.
	consistency := ""
	// Routines and events go into the dump of a database the project owns; a
	// shared database's account cannot read them (see RoutineAndEventFlags).
	objects := sqldump.RoutineAndEventFlags
	if target.Shared {
		consistency = " --single-transaction --skip-lock-tables"
		objects = ""
	}

	cmd, prepErr := docker.PrepareContainerExec(target.Container, user, false, "bash", "-c", "set -o pipefail; "+target.MySQLDump()+" -u "+login+" -p"+loginPassword+consistency+objects+" -v -h "+target.Host+ignoreTablesStr+" "+target.Database+" | "+sqldump.DefinerFilter)
	if prepErr != nil {
		_ = sqldump.Finish(filePath, selectedFile, writer, prepErr)
		logger.Fatal(prepErr)
	}
	cmd.Stdout = writer
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	docker.NotifyExecDone(target.Container, []string{"bash", "-c", "mysqldump..."}, err)
	if err = sqldump.Finish(filePath, selectedFile, writer, err); err != nil {
		logger.Fatal(err)
	}

	return filePath
}

func exportPostgresql(target dbtarget.Target, args *arg_struct.ControllerGeneralDbExport, name, dbsPath string) string {
	user := "postgres"
	if args.User != "" {
		user = args.User
	}

	filePath := dbsPath + dumpPrefix(target) + name + time.Now().Format("2006-01-02_15-04-05") + ".sql.gz"
	selectedFile, err := paths.CreatePrivate(filePath)
	if err != nil {
		logger.Fatal(err)
	}
	writer := gzip.NewWriter(selectedFile)

	ignoreTablesStr := ""
	ignoreTables := args.IgnoreTable
	if len(ignoreTables) > 0 {
		for _, t := range ignoreTables {
			ignoreTablesStr += " --exclude-table=" + t
		}
	}

	cmd, prepErr := docker.PrepareContainerExec(target.Container, user, false, "bash", "-c",
		"PGPASSWORD="+shell.Quote(target.Password)+" pg_dump -U "+shell.Quote(target.User)+" -h "+shell.Quote(target.Host)+ignoreTablesStr+" "+shell.Quote(target.Database))
	if prepErr != nil {
		_ = sqldump.Finish(filePath, selectedFile, writer, prepErr)
		logger.Fatal(prepErr)
	}
	cmd.Stdout = writer
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	docker.NotifyExecDone(target.Container, []string{"bash", "-c", "pg_dump..."}, err)
	if err = sqldump.Finish(filePath, selectedFile, writer, err); err != nil {
		logger.Fatal(err)
	}

	return filePath
}

func exportMongodb(target dbtarget.Target, args *arg_struct.ControllerGeneralDbExport, name, dbsPath string) string {
	user := "root"
	if args.User != "" {
		user = args.User
	}

	filePath := dbsPath + dumpPrefix(target) + name + time.Now().Format("2006-01-02_15-04-05") + ".archive.gz"
	selectedFile, err := paths.CreatePrivate(filePath)
	if err != nil {
		logger.Fatal(err)
	}

	cmd, prepErr := docker.PrepareContainerExec(target.Container, user, false, "bash", "-c", "mongodump --username="+target.User+" --password="+target.Password+" --authenticationDatabase=admin --db="+target.Database+" --archive --gzip")
	if prepErr != nil {
		_ = sqldump.Finish(filePath, selectedFile, nil, prepErr)
		logger.Fatal(prepErr)
	}
	cmd.Stdout = selectedFile
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	docker.NotifyExecDone(target.Container, []string{"bash", "-c", "mongodump..."}, err)
	if err = sqldump.Finish(filePath, selectedFile, nil, err); err != nil {
		logger.Fatal(err)
	}

	return filePath
}
