package _import

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/shell"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/dbtarget"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/sqldump"
)

type progressReader struct {
	reader      io.Reader
	bytesRead   atomic.Int64
	totalBytes  int64
	lastPercent int
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	if n > 0 {
		pr.bytesRead.Add(int64(n))
	}
	return n, err
}

func (pr *progressReader) printProgress(done chan struct{}) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			fmt.Print("\r\033[K")
			return
		case <-ticker.C:
			read := pr.bytesRead.Load()
			percent := 0
			if pr.totalBytes > 0 {
				percent = int(float64(read) / float64(pr.totalBytes) * 100)
			}
			if percent > 100 {
				percent = 100
			}
			fmt.Printf("\rRestoring database... %d%% (%s / %s)", percent, formatBytes(read), formatBytes(pr.totalBytes))
		}
	}
}

func formatBytes(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1fGB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1fMB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1fKB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"db:import"},
		Handler:  Import,
		Help:     "Import database",
		Category: "database",
		ArgsType: new(arg_struct.ControllerGeneralDbImport),
	})
}

func Import() {
	projectConf := configs.GetCurrentProjectConfig()
	args := attr.Parse(new(arg_struct.ControllerGeneralDbImport)).(*arg_struct.ControllerGeneralDbImport)

	service := "db"
	if args.DBServiceName != "" {
		service = args.DBServiceName
	}

	projectName := configs.GetProjectName()
	target := dbtarget.MustResolve(projectConf, projectName, service)
	if target.Shared {
		// The rows being replaced belong to a server other projects also read.
		fmtc.WarningLn("Importing into the " + target.Origin() + ", schema \"" + target.Database + "\".")
		fmtc.WarningLn("Every project connected to that server sees the result.")
	}

	filePath := resolveImportFilePath(args, projectName)
	ext := strings.ToLower(filepath.Ext(filePath))

	selectedFile, err := os.Open(filePath)
	if err != nil {
		logger.Fatal(err)
	}
	defer selectedFile.Close()

	fileInfo, err := selectedFile.Stat()
	if err != nil {
		logger.Fatal(err)
	}
	totalSize := fileInfo.Size()

	switch target.Type {
	case "postgresql":
		skipped, err := importPostgresql(target, args, selectedFile, ext, totalSize)
		if err != nil {
			logger.Fatal(err)
		}
		if skipped > 0 {
			fmtc.WarningLn(fmt.Sprintf("The import went on past %d error(s), as --force asks: what failed is not in the database.", skipped))
			return
		}
	case "mongodb":
		importMongodb(target, args, selectedFile, totalSize)
	default:
		importMysql(target, args, selectedFile, ext, totalSize)
	}

	fmt.Println("Database import completed successfully")
	if target.Shared {
		fmt.Println("Target: " + target.Origin())
	}
}

func resolveImportFilePath(args *arg_struct.ControllerGeneralDbImport, projectName string) string {
	if args.File != "" {
		var filePath string
		if !filepath.IsAbs(args.File) {
			filePath = filepath.Join(paths.GetRunDirPath(), args.File)
		} else {
			filePath = args.File
		}
		if !paths.IsFileExist(filePath) {
			logger.Fatal("File not found: " + filePath)
		}
		return filePath
	}

	// Interactive file selection
	dbsPath := paths.GetExecDirPath() + "/projects/" + projectName + "/backup/db"
	var dbNames []string
	var displayNames []string

	if paths.IsFileExist(dbsPath) {
		backupFiles := paths.GetDBFiles(dbsPath)
		if len(backupFiles) > 0 {
			for _, dbName := range backupFiles {
				dbNames = append(dbNames, dbName)
				displayNames = append(displayNames, filepath.Base(dbName)+" (backup)")
			}
		}
	}

	dbsPath = paths.GetRunDirPath()
	projectFiles := paths.GetDBFiles(dbsPath)
	if len(projectFiles) > 0 {
		for _, dbName := range projectFiles {
			dbNames = append(dbNames, dbName)
			displayNames = append(displayNames, filepath.Base(dbName)+" (project)")
		}
	}

	if len(dbNames) == 0 {
		logger.Fatal("No database files found for import")
	}

	if !isTerminal() {
		logger.Fatal("No terminal to choose a database file on. Name the file: madock db:import <file>")
	}

	fmt.Println("")
	fmtc.TitleLn("Select database file to import:")
	selector := fmtc.NewInteractiveSelector("Database File", displayNames, 0)
	selectedIdx, _ := selector.Run()

	return dbNames[selectedIdx]
}

func importMysql(target dbtarget.Target, args *arg_struct.ControllerGeneralDbImport, selectedFile *os.File, ext string, totalSize int64) {
	user := "mysql"
	if args.User != "" {
		user = args.User
	}

	mysqlCommandName := target.MySQLClient()

	// runQuery keeps the server's own message. Without it every failure here
	// arrives as "exit status 1", which says that something went wrong and
	// nothing about what — and the two failures this function can hit need
	// telling apart.
	runQuery := func(query string) (string, error) {
		login, loginPassword := target.Login()
		c, e := docker.PrepareContainerExec(target.Container, user, false, mysqlCommandName, "-u", login, "-p"+loginPassword, "-h", target.Host, "-f", "--execute", query, target.Database)
		if e != nil {
			return "", e
		}
		var stderrBuf bytes.Buffer
		c.Stdout = os.Stdout
		c.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
		// Run first, read after: in a single return statement the buffer would
		// be read before the command that fills it has run.
		runErr := c.Run()
		return stderrBuf.String(), runErr
	}

	if args.ResetGtid {
		if stderr, err := runQuery(gtidResetStatement(target) + ";"); err != nil {
			// madock's own database images run with binary logging off, so
			// RESET MASTER cannot execute there — the server answers "Binlog
			// closed". That is not a reason to abandon the import: with no
			// binlog there is no GTID state, which is the condition the flag
			// was asking for in the first place.
			if isBinlogClosedError(stderr) {
				fmtc.WarningLn("Binary logging is off on this server, so there is no GTID state to reset.")
				fmt.Println("Continuing with the import.")
			} else {
				logger.Fatalln("Failed to reset GTID state:", strings.TrimSpace(stderr), err)
			}
		}
	}

	runImport := func(filterGtid, forceOverride bool) (string, error) {
		if _, seekErr := selectedFile.Seek(0, io.SeekStart); seekErr != nil {
			return "", seekErr
		}

		baseArgs := []string{mysqlCommandName}
		if args.Force || forceOverride {
			baseArgs = append(baseArgs, "-f")
		}
		importLogin, importPassword := target.Login()
		baseArgs = append(baseArgs, "-u", importLogin, "-p"+importPassword, "-h", target.Host, "--max-allowed-packet", "256M", "--init-command", "SET FOREIGN_KEY_CHECKS=0", target.Database)
		var cmd *exec.Cmd
		cmd, _ = docker.PrepareContainerExec(target.Container, user, false, baseArgs...)

		progress := &progressReader{totalBytes: totalSize}

		var src io.Reader = selectedFile
		if ext == ".gz" {
			gz, gerr := gzip.NewReader(selectedFile)
			if gerr != nil {
				return "", gerr
			}
			defer gz.Close()
			src = gz
		}
		progress.reader = src

		var stdin io.Reader = progress
		if filterGtid || args.StripGtid {
			stdin = sqldump.StripGtidPurged(progress)
		}

		cmd.Stdin = stdin
		cmd.Stdout = os.Stdout
		var stderrBuf bytes.Buffer
		cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

		done := make(chan struct{})
		go progress.printProgress(done)

		runErr := cmd.Run()
		close(done)
		return stderrBuf.String(), runErr
	}

	stderr, err := runImport(false, false)
	if err != nil && isGtidPurgedError(stderr) {
		err = handleGtidConflict(target, runQuery, runImport)
		stderr = ""
	}
	if err != nil && isDuplicateEntryError(stderr) {
		err = handleDuplicateEntry(runImport)
	}

	if err != nil {
		logger.Fatal(err)
	}
}

func isGtidPurgedError(stderr string) bool {
	if stderr == "" {
		return false
	}
	return strings.Contains(stderr, "GTID_PURGED cannot be changed") ||
		(strings.Contains(stderr, "@@GLOBAL.GTID_PURGED") && strings.Contains(stderr, "@@GLOBAL.GTID_EXECUTED"))
}

// isBinlogClosedError reports the one refusal that means "there was nothing to
// reset": MySQL and MariaDB answer ER_FLUSH_MASTER_BINLOG_CLOSED (1186) when
// RESET MASTER is issued on a server started without binary logging.
func isBinlogClosedError(stderr string) bool {
	if stderr == "" {
		return false
	}
	return strings.Contains(stderr, "ERROR 1186") || strings.Contains(stderr, "Binlog closed")
}

func gtidResetStatement(target dbtarget.Target) string {
	if target.Repository == "mysql" && configs.CompareVersions(target.Version, "8.4") >= 0 {
		return "RESET BINARY LOGS AND GTIDS"
	}
	return "RESET MASTER"
}

func handleGtidConflict(target dbtarget.Target, runQuery func(string) (string, error), runImport func(bool, bool) (string, error)) error {
	fmt.Println()
	fmtc.WarningLn("Detected GTID_PURGED conflict during import.")
	fmt.Println("The dump contains GTID metadata that conflicts with the local server state.")
	fmt.Println("You can re-run with --reset-gtid to skip this prompt next time.")
	fmt.Println()

	resetStmt := gtidResetStatement(target)
	if !isTerminal() {
		return fmt.Errorf("the dump's GTID metadata conflicts with this server and there is no terminal to ask on: "+
			"run again with --strip-gtid to import without it, or with --reset-gtid to run %s first", resetStmt)
	}
	options := []string{
		"Run " + resetStmt + " and retry import",
		"Retry import with GTID statements stripped from the dump",
		"Cancel",
	}
	selector := fmtc.NewInteractiveSelector("Resolve GTID conflict", options, 0)
	idx, _ := selector.Run()

	switch idx {
	case 0:
		if stderr, err := runQuery(resetStmt + ";"); err != nil {
			// The option the user just picked is the one that cannot work on a
			// server with binary logging off — which is every default madock
			// database. Saying so, and naming the option that does work, is
			// the difference between a dead end and one more keystroke.
			if isBinlogClosedError(stderr) {
				return fmt.Errorf("%s is not possible here: binary logging is off on this server. "+
					"Re-run the import and choose \"Retry import with GTID statements stripped from the dump\"", resetStmt)
			}
			return fmt.Errorf("failed to execute %s: %s: %w", resetStmt, strings.TrimSpace(stderr), err)
		}
		_, err := runImport(false, false)
		return err
	case 1:
		_, err := runImport(true, false)
		return err
	default:
		return errors.New("import cancelled by user")
	}
}

func isDuplicateEntryError(stderr string) bool {
	if stderr == "" {
		return false
	}
	return strings.Contains(stderr, "ERROR 1062") || strings.Contains(stderr, "Duplicate entry")
}

// isTerminal is whether somebody can answer a prompt. Without one a selector
// answers its first option by itself, and those options retry with errors
// skipped or reset the server's binary logs: a person's choice, made for them by
// a script that then reads "completed successfully" and exit 0.
var isTerminal = fmtc.StdinIsTerminal

func handleDuplicateEntry(runImport func(bool, bool) (string, error)) error {
	if !isTerminal() {
		return errors.New("the dump inserts rows that already exist and there is no terminal to ask on: " +
			"the import stopped at the first of them, the statements before it are already applied, a DROP TABLE in the dump included, " +
			"and nothing was skipped; run again with --force to skip every statement that fails")
	}
	fmt.Println()
	fmtc.WarningLn("Detected duplicate entry error during import.")
	fmt.Println("The dump tries to insert rows that already exist in the target database.")
	fmt.Println("You can re-run with --force to skip this prompt next time.")
	fmt.Println()

	options := []string{
		"Retry import in force mode (skip duplicate-entry errors)",
		"Cancel",
	}
	selector := fmtc.NewInteractiveSelector("Resolve duplicate entry", options, 0)
	idx, _ := selector.Run()

	switch idx {
	case 0:
		_, err := runImport(false, true)
		return err
	default:
		return errors.New("import cancelled by user")
	}
}

// postgresImportCommand reads a dump on stdin into the database.
//
// psql, by default, prints an error, carries on with the next statement and
// exits 0. **Measured on 2026-12-29**: a dump with a statement that failed ended
// in "Database import completed successfully" over a database that held a part
// of it. ON_ERROR_STOP ends psql with a failing status at the first error, and
// --single-transaction rolls back what came before it.
//
// force is psql's own way. A dump of another server may name a role or a setting
// this one does not have, and there going on is what is wanted.
func postgresImportCommand(target dbtarget.Target, force bool) string {
	strict := " -v ON_ERROR_STOP=1 --single-transaction"
	if force {
		strict = ""
	}
	return "PGPASSWORD=" + shell.Quote(target.Password) + " psql" + strict +
		" -U " + shell.Quote(target.User) + " -h " + shell.Quote(target.Host) + " " + shell.Quote(target.Database)
}

// psqlErrorLine is an error as psql prints it, with the place in the script in
// front when it names one.
var psqlErrorLine = regexp.MustCompile(`(?m)^(psql:\S+ )?ERROR:`)

// psqlScriptError is psql's exit status for an error in the script under
// ON_ERROR_STOP. A server that did not answer is a different one.
const psqlScriptError = 3

// importPostgresql answers how many errors a forced import went past.
func importPostgresql(target dbtarget.Target, args *arg_struct.ControllerGeneralDbImport, selectedFile *os.File, ext string, totalSize int64) (int, error) {
	user := "postgres"
	if args.User != "" {
		user = args.User
	}

	cmd, prepErr := docker.PrepareContainerExec(target.Container, user, false, "bash", "-c", postgresImportCommand(target, args.Force))
	if prepErr != nil {
		return 0, prepErr
	}

	progress := &progressReader{
		totalBytes: totalSize,
	}

	if ext == ".gz" {
		out, err := gzip.NewReader(selectedFile)
		if err != nil {
			return 0, err
		}
		defer out.Close()
		progress.reader = out
	} else {
		progress.reader = selectedFile
	}

	cmd.Stdin = progress
	cmd.Stdout = os.Stdout
	var stderrBuf bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)

	done := make(chan struct{})
	go progress.printProgress(done)

	err := cmd.Run()
	close(done)

	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == psqlScriptError {
		return 0, errors.New("the import stopped at the first error, and what the dump had done before it was rolled back. " +
			"If it says that something already exists, import into an empty database. If the dump names a role or a setting this server " +
			"does not have, --force goes on past every statement that fails")
	}
	return len(psqlErrorLine.FindAllString(stderrBuf.String(), -1)), err
}

func importMongodb(target dbtarget.Target, args *arg_struct.ControllerGeneralDbImport, selectedFile *os.File, totalSize int64) {
	user := "root"
	if args.User != "" {
		user = args.User
	}

	cmd, prepErr := docker.PrepareContainerExec(target.Container, user, false, "bash", "-c", "mongorestore --username="+target.User+" --password="+target.Password+" --authenticationDatabase=admin --db="+target.Database+" --archive --gzip --drop")
	if prepErr != nil {
		logger.Fatal(prepErr)
	}

	progress := &progressReader{
		totalBytes: totalSize,
	}
	progress.reader = selectedFile

	cmd.Stdin = progress
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	done := make(chan struct{})
	go progress.printProgress(done)

	err := cmd.Run()
	close(done)
	if err != nil {
		logger.Fatal(err)
	}
}
