package sqldump

// DefinerFilter is the pipeline stage that takes DEFINER clauses out of a
// mysqldump or mariadb-dump stream, so the dump restores on a server that has
// no such account. Every dump madock writes passes through it: db:export, the
// remote db pull and Pro's backups. It runs where the dump is taken, in the
// database container or on the remote host, so it is sed and not Go.
//
// The clause is removed only where a dump tool puts it: at the start of a line,
// in one of the forms below, and only the `user`@`host` part.
//
//	CREATE DEFINER=`u`@`h` PROCEDURE …                     routines
//	/*!50003 CREATE*/ /*!50017 DEFINER=`u`@`h`*/ …        triggers
//	/*!50003 CREATE*/ /*!50020 DEFINER=`u`@`h`*/ …        routines, old mysqldump
//	/*!50106 CREATE*/ /*!50117 DEFINER=`u`@`h`*/ …        events
//	/*!50013 DEFINER=`u`@`h` SQL SECURITY INVOKER */      views
//
// Until 4.8.5 the filter was `s/DEFINER[ ]*=[ ]*[^*]*\*/\*/`, on every line.
// mysqldump writes all the rows of one INSERT on a single line, so a value
// holding "DEFINER =" and a later value holding "*" made it delete everything
// between them — whole rows, with exit status 0 and no message. mariadb-dump
// writes a row per line, and there it cut a value in half. It also ate
// "SQL SECURITY INVOKER" out of view headers, so an INVOKER view came back as a
// DEFINER one. Measured on MySQL 8.4 and MariaDB 11.4 on 2026-12-30; both dumps
// are in testdata.
//
// A data value cannot start a line: a dump writes the newlines inside values as
// \n. A routine body can, being written as it was typed; a line in it that
// starts with a dump header and a definer loses the definer, which is what a
// restore on another server needs anyway.
//
// The account name may be a MariaDB role, which has no @host, and may contain a
// backtick, which the dump doubles.
const DefinerFilter = "sed -E '" + definerProgram + "'"

const (
	quoted         = "`(``|[^`])*`"
	definerProgram = "s#^(CREATE|" +
		`/\*!50003 CREATE\*/ /\*!50017|` +
		`/\*!50003 CREATE\*/ /\*!50020|` +
		`/\*!50106 CREATE\*/ /\*!50117|` +
		`/\*!50013` +
		") DEFINER=" + quoted + "(@" + quoted + ")?#\\1#"
)

// RoutineAndEventFlags makes mysqldump and mariadb-dump include stored
// procedures, functions and events; triggers are in by default, the other three
// are not. Until 4.8.5 no dump madock took had them, and a database restored
// from one lost them without a word.
//
// Not for a consumer of a shared database: its account has SELECT, INSERT,
// UPDATE and DELETE, and --events then ends the dump with "Access denied … to
// database" (1044). --routines ends 0 there but dumps nothing it could not
// already see. A caller that leaves them out says so in its output.
const RoutineAndEventFlags = " --routines --events"
