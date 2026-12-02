package restore

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/controller/general/rebuild"
	"github.com/faradey/madock/v4/src/controller/general/snapshot/create"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/credentials"
	"github.com/faradey/madock/v4/src/helper/docker"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/helper/snapshotengine"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ArgsStruct mirrors project:remove, which is the other command here that
// destroys something and therefore has to be usable both ways.
type ArgsStruct struct {
	attr.Arguments
	attr.Output
	Name string `arg:"-n,--name" help:"Snapshot name to restore. Without it, choose from a list"`
}

func init() {
	command.Register(&command.Definition{
		Aliases:    []string{"snapshot:restore"},
		Handler:    Execute,
		Help:       "Restore snapshot. Supports --json (-j), which requires --name",
		Category:   "snapshot",
		ArgsType:   new(ArgsStruct),
		JSONOutput: true,
	})
}

// RestoredJSON is the --json answer of snapshot:restore.
type RestoredJSON struct {
	Name string `json:"name"`
}

// errDeployManaged is RestoreSnapshot refusing a project deployer owns.
var errDeployManaged = errors.New("snapshot:restore is refused on a project managed by deployer")

func Execute() {
	args := attr.Parse(new(ArgsStruct)).(*ArgsStruct)
	var w *output.Writer
	if args.Json {
		w = output.Begin()
		// A JSON caller is a program; the list below ends in a prompt it
		// cannot answer.
		if args.Name == "" {
			w.Fail("--json needs --name: without it the snapshot is chosen at a prompt")
		}
	}

	projectName := configs.GetProjectName()
	projectConf := configs.GetCurrentProjectConfig()

	dbsPath := paths.GetExecDirPath() + "/projects/" + projectName + "/backup/snapshot"
	var snapshotNames []string
	if paths.IsFileExist(dbsPath) {
		snapshotNames = paths.GetDirs(dbsPath)
	}

	if len(snapshotNames) == 0 {
		if w != nil {
			w.Fail("No snapshots found for restore")
		}
		logger.Fatal("No snapshots found for restore")
	}

	selectedInt := 0

	// A named snapshot skips the list entirely. Restoring is exactly the sort of
	// thing that ends up in a script — a nightly reset of a demo, a step in a
	// runbook — and until this existed the only way in was to type a number at a
	// prompt, which no script can do.
	if args.Name != "" {
		// Two things can be meant by a name, because `snapshot:create -n backup`
		// stores it as `snapshot-backup-2026-08-08-00-58-12`. An exact directory
		// name is unambiguous and wins. Otherwise the name is read as the one
		// given at creation, and the newest snapshot carrying it is restored —
		// the timestamp suffix sorts chronologically, so "newest" is the last.
		matched := MatchName(snapshotNames, args.Name)

		for index, snapshotName := range snapshotNames {
			if filepath.Base(snapshotName) == matched {
				selectedInt = index + 1
				break
			}
		}

		// Said out loud when the name was a prefix: the user asked for "backup"
		// and something dated is about to replace their database.
		if selectedInt > 0 && matched != args.Name {
			fmt.Println("Restoring \"" + matched + "\"")
		}

		if selectedInt == 0 {
			fmt.Println("Snapshots that do exist:")
			for _, snapshotName := range snapshotNames {
				fmt.Println("  " + filepath.Base(snapshotName))
			}
			// Named and not found is a mistake worth stopping on. Falling back
			// to the prompt would hang a script; picking a different snapshot
			// would restore the wrong data.
			if w != nil {
				w.Fail("No snapshot named %q", args.Name)
			}
			logger.Fatal("No snapshot named \"" + args.Name + "\"")
		}
	} else {
		for index, snapshotName := range snapshotNames {
			fmt.Println(strconv.Itoa(index+1) + ") " + filepath.Base(snapshotName))
		}

		fmt.Println("Choose one of the offered variants")
		buf := bufio.NewReader(os.Stdin)
		sentence, err := buf.ReadBytes('\n')
		selected := strings.TrimSpace(string(sentence))
		if err != nil {
			logger.Fatalln(err)
		}
		selectedInt, err = strconv.Atoi(selected)
		if err != nil || selectedInt < 1 || selectedInt > len(snapshotNames) {
			logger.Fatal("The item you selected was not found")
		}
	}

	// The refusal used to return nothing, so a restore refused on a deployer
	// project went on to rebuild the project and print "Snapshot restored
	// successfully" with exit status 0 — the one sentence that must not follow
	// a restore that did not happen.
	if err := RestoreSnapshot(projectName, projectConf, selectedInt, snapshotNames, dbsPath); err != nil {
		if w != nil {
			w.Fail("%v", err)
		}
		// The deployer refusal has already said why, at length.
		if !errors.Is(err, errDeployManaged) {
			fmtc.ErrorLn(err.Error())
		}
		os.Exit(1)
	}
	os.Args = append(os.Args, "-c")
	rebuild.Execute()

	if w != nil {
		w.Print(RestoredJSON{Name: filepath.Base(snapshotNames[selectedInt-1])})
		return
	}
	fmt.Println("Snapshot restored successfully")
}

// createdStamp is the suffix snapshot:create appends: 2006-01-02-15-04-05.
var createdStamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d{2}-\d{2}-\d{2}$`)

// MatchName picks the snapshot a name means. An exact directory name wins.
// Otherwise the name is the one given at creation, and the newest snapshot
// made with exactly that name is chosen.
//
// "Exactly" is the fix. The prefix used to be enough, and the newest was the
// last by whole name, so `--name backup` also matched `snapshot-backup-old-…`
// and preferred it over every `snapshot-backup-2026-…` because 'o' sorts after
// '2' — restoring January's data and reporting success.
func MatchName(snapshotNames []string, name string) string {
	wanted := "snapshot-" + name + "-"
	matched, newest := "", ""
	for _, snapshotName := range snapshotNames {
		base := filepath.Base(snapshotName)
		if base == name {
			return base
		}
		if !strings.HasPrefix(base, wanted) {
			continue
		}
		stamp := strings.TrimPrefix(base, wanted)
		if !createdStamp.MatchString(stamp) {
			continue
		}
		if stamp > newest {
			matched, newest = base, stamp
		}
	}
	return matched
}

func RestoreSnapshot(projectName string, projectConf map[string]string, selectedInt int, snapshotNames []string, dbsPath string) error {
	// Refused where deployer owns the source tree, because the file half of a
	// restore is `rm -rf /var/www/html/*` followed by an untar.
	//
	// On an ordinary project that path is the application and the mount at the
	// same time, which is why the literal was never wrong. Under deployer the
	// mount holds `releases/`, `shared/`, `current` and deployer's bookkeeping —
	// so the same line deletes every release **and `shared/`**, which is where
	// the environment file and, on some projects, the madock config live. None
	// of that is in the snapshot: it was taken from a tree of a different shape.
	//
	// The database half would be fine. The file half is unrecoverable, so the
	// command stops rather than doing the safe part and then the ruinous one.
	if configs.IsDeployManaged(projectConf) {
		fmtc.WarningLn("snapshot:restore is refused on a project managed by deployer.")
		fmt.Println("  Restoring files here would run `rm -rf` over the deploy root — releases, shared/")
		fmt.Println("  and the deploy state — and untar a tree of a different shape in their place.")
		fmt.Println("  shared/ holds the environment file, and the snapshot does not contain it.")
		fmt.Println("")
		fmt.Println("  Put the application back with a deploy instead: `madock deploy <stage>`, or")
		fmt.Println("  `madock deploy:rollback <stage>` for the release that was serving before.")
		fmt.Println("  For the database alone, `madock db:import` takes the dump from the snapshot.")
		return errDeployManaged
	}

	// A snapshot whose databases an engine took is restored by that engine —
	// the one its marker names, which need not be what the project is set to
	// now. Both are checked before anything is taken down: a restore that
	// cannot finish must not start.
	snapshotDir := dbsPath + "/" + snapshotNames[selectedInt-1]
	marker, byEngine, err := snapshotengine.ReadMarker(snapshotDir)
	if err != nil {
		return err
	}
	var engine snapshotengine.Engine
	if byEngine {
		var ok bool
		engine, ok = snapshotengine.ByName(marker.Engine)
		if !ok {
			return fmt.Errorf("%w: this snapshot's databases are held by %q", snapshotengine.ErrUnknown, marker.Engine)
		}
	}

	containerName := docker.GetContainerName(projectConf, projectName, "snapshot")
	docker.Down(projectName, false)
	if byEngine {
		if err := engine.Restore(snapshotengine.Project{Name: projectName, Conf: projectConf}, marker.Ref); err != nil {
			return fmt.Errorf("%s restore of the databases: %w", marker.Engine, err)
		}
	}
	docker.UpSnapshot(projectName)
	if paths.IsFileExist(dbsPath + "/" + snapshotNames[selectedInt-1] + "/db.tar.gz") {
		selectedFile, err := os.Open(dbsPath + "/" + snapshotNames[selectedInt-1] + "/db.tar.gz")
		if err != nil {
			logger.Fatal(err)
		}
		defer selectedFile.Close()
		cmd, prepErr := docker.PrepareContainerExec(containerName, "root", false, "bash", "-c", "rm -rf /var/www/mysql/* && cd /var/www/mysql && tar -zxf -")
		if prepErr != nil {
			logger.Fatal(prepErr)
		}
		out, err := gzip.NewReader(selectedFile)
		if err != nil {
			logger.Fatal(err)
		}
		defer out.Close()
		cmd.Stdin = out
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if err != nil {
			logger.Fatal(err, containerName)
		}
	}

	if projectConf["db2/enabled"] == "true" && paths.IsFileExist(dbsPath+"/"+snapshotNames[selectedInt-1]+"/db2.tar.gz") {
		selectedFileDb2, err := os.Open(dbsPath + "/" + snapshotNames[selectedInt-1] + "/db2.tar.gz")
		if err != nil {
			logger.Fatal(err)
		}
		defer selectedFileDb2.Close()
		cmd, prepErr := docker.PrepareContainerExec(containerName, "root", false, "bash", "-c", "rm -rf /var/www/mysql2/mysql/* && cd /var/www/mysql2/mysql && tar -zxf -")
		if prepErr != nil {
			logger.Fatal(prepErr)
		}
		outDb2, err := gzip.NewReader(selectedFileDb2)
		if err != nil {
			logger.Fatal(err)
		}
		defer outDb2.Close()
		cmd.Stdin = outDb2
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if err != nil {
			logger.Fatal(err, containerName)
		}
	}

	if !byEngine || !snapshotengine.TakesAll(engine) {
		if err := create.RestoreVolumes(containerName, snapshotengine.Others(projectConf), snapshotDir); err != nil {
			logger.Fatal(err)
		}
	}

	if paths.IsFileExist(dbsPath + "/" + snapshotNames[selectedInt-1] + "/files.tar.gz") {
		selectedFileFiles, err := os.Open(dbsPath + "/" + snapshotNames[selectedInt-1] + "/files.tar.gz")
		if err != nil {
			logger.Fatal(err)
		}
		defer selectedFileFiles.Close()
		cmd, prepErr := docker.PrepareContainerExec(containerName, "root", false, "bash", "-c", "rm -rf /var/www/html/* && cd /var/www/html && tar -zxf -")
		if prepErr != nil {
			logger.Fatal(prepErr)
		}
		outFiles, err := gzip.NewReader(selectedFileFiles)
		if err != nil {
			logger.Fatal(err)
		}
		defer outFiles.Close()
		cmd.Stdin = outFiles
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if err != nil {
			logger.Fatal(err, containerName)
		}
	}

	docker.StopSnapshot(projectName)

	// The volumes now hold the passwords the snapshot was taken with; the
	// rebuild that follows hands out the configuration's.
	for _, key := range credentials.Apply(projectName, projectConf["activeScope"], snapshotDir, projectConf) {
		fmt.Println("  " + key + ": back to the value this snapshot was taken with")
	}
	return nil
}
