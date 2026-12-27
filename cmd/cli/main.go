// Command SMBLens-cli is the headless companion of SMBLens:
// list open SMB files, close them by filter, export the operation journal.
// Designed for scripts (nightly backups, automation): stable output and exit codes.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"smblens/internal/journal"
	"smblens/internal/netapi"
	"smblens/internal/smb"
	"smblens/internal/store"
	"smblens/internal/version"
)

const usageText = `SMBLens-cli - headless companion for SMBLens (SMB open files management).

Usage:
  SMBLens-cli.exe list    -server NAME [filters] [output]
  SMBLens-cli.exe close   -server NAME -yes [filters] [-reason TEXT] [-json]
  SMBLens-cli.exe journal export -format csv|json [-server NAME] [-out FILE]
  SMBLens-cli.exe version

Filters:
  -user SUBSTR    case-insensitive substring match on user name
  -path SUBSTR    case-insensitive substring match on file path (close only)
  -locked         only files with locks > 0
  -lang ru|en     message language (default ru)

Output:
  (default)       human-readable table / per-file lines
  -json           JSON (list, close report)
  -csv            CSV with UTF-8 BOM (list)
  -out FILE       write output to file instead of stdout

Exit codes:
  0  success (close: all attempted closes succeeded)
  1  usage or runtime error
  2  close: one or more close attempts failed
  3  close: files were processed but the journal record could not be written

Notes:
  - close writes the same audit journal as the GUI (next to the exe);
    keep SMBLens-cli.exe next to SMBLens.exe to share one journal.
`

func main() { os.Exit(run(os.Args[1:])) }

func msg(lang, ru, en string) string {
	if lang == "en" {
		return en
	}
	return ru
}

func run(args []string) int {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		return cmdList(args[1:])
	case "close":
		return cmdClose(args[1:])
	case "journal":
		if len(args) > 1 && args[1] == "export" {
			return cmdJournalExport(args[2:])
		}
		fmt.Fprintln(os.Stderr, "usage: SMBLens-cli.exe journal export -format csv|json [-server NAME] [-out FILE]")
		return 1
	case "version":
		fmt.Println(version.Version)
		return 0
	case "help", "-h", "--help":
		fmt.Print(usageText)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", args[0], usageText)
		return 1
	}
}

// fileRow is the machine-readable representation of an open file.
type fileRow struct {
	ID     uint32 `json:"id"`
	Path   string `json:"path"`
	User   string `json:"user"`
	Client string `json:"client"`
	Mode   string `json:"mode"`
	Locks  uint32 `json:"locks"`
}

func enumRows(server, lang string) ([]fileRow, error) {
	files, err := netapi.EnumOpenFiles(server)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return []fileRow{}, nil
	}
	clients, sessErr := netapi.ClientsByUser(server)
	if sessErr != nil {
		fmt.Fprintln(os.Stderr, "warning: sessions unavailable:", netapi.LocalizeMessage(sessErr.Error(), lang))
	}
	rows := make([]fileRow, 0, len(files))
	for _, f := range files {
		mode := "Read"
		if f.Permissions&netapi.PermWrite != 0 {
			mode = "Write+Read"
		}
		rows = append(rows, fileRow{
			ID: f.ID, Path: f.Path, User: f.User,
			Client: clients[strings.ToLower(f.User)],
			Mode:   mode, Locks: f.Locks,
		})
	}
	return rows, nil
}

func matchRow(r fileRow, userSub, pathSub string, locked bool) bool {
	if locked && r.Locks == 0 {
		return false
	}
	if userSub != "" && !strings.Contains(strings.ToLower(r.User), strings.ToLower(userSub)) {
		return false
	}
	if pathSub != "" && !strings.Contains(strings.ToLower(r.Path), strings.ToLower(pathSub)) {
		return false
	}
	return true
}

func writeOut(data []byte, out string) error {
	if out == "" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(out, data, 0644)
}

func cmdList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	server := fs.String("server", "", "target server DNS/IP (empty = local)")
	userSub := fs.String("user", "", "filter by user substring (case-insensitive)")
	locked := fs.Bool("locked", false, "only files with locks > 0")
	asJSON := fs.Bool("json", false, "JSON output")
	asCSV := fs.Bool("csv", false, "CSV output (UTF-8 BOM)")
	out := fs.String("out", "", "write output to file instead of stdout")
	lang := fs.String("lang", "ru", "message language: ru|en")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *lang != "ru" && *lang != "en" {
		fmt.Fprintln(os.Stderr, "error: -lang must be ru or en")
		return 1
	}
	if *asJSON && *asCSV {
		fmt.Fprintln(os.Stderr, "error: -json and -csv are mutually exclusive")
		return 1
	}

	rows, err := enumRows(*server, *lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", netapi.LocalizeMessage(err.Error(), *lang))
		return 1
	}
	filtered := make([]fileRow, 0, len(rows))
	for _, r := range rows {
		if matchRow(r, *userSub, "", *locked) {
			filtered = append(filtered, r)
		}
	}

	switch {
	case *asJSON:
		data, err := json.MarshalIndent(filtered, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		if err := writeOut(append(data, '\n'), *out); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	case *asCSV:
		var b strings.Builder
		b.WriteString("\xEF\xBB\xBF")
		b.WriteString(journal.CSVLine([]string{"ID", "Path", "User", "Client", "Mode", "Locks"}))
		for _, r := range filtered {
			b.WriteString(journal.CSVLine([]string{
				strconv.FormatUint(uint64(r.ID), 10), r.Path, r.User, r.Client, r.Mode,
				strconv.FormatUint(uint64(r.Locks), 10),
			}))
		}
		if err := writeOut([]byte(b.String()), *out); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	default:
		var b strings.Builder
		w := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tPATH\tUSER\tCLIENT\tLOCKS\tMODE")
		for _, r := range filtered {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%d\t%s\n", r.ID, r.Path, r.User, r.Client, r.Locks, r.Mode)
		}
		w.Flush()
		fmt.Fprintf(&b, "\n%d %s\n", len(filtered), msg(*lang, "открытых файлов", "open files"))
		if err := writeOut([]byte(b.String()), *out); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	}
	return 0
}

type closeItem struct {
	ID     uint32 `json:"id"`
	Path   string `json:"path"`
	User   string `json:"user"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Reason string `json:"reason,omitempty"`
}

type closeReport struct {
	Closed  int         `json:"closed"`
	Failed  int         `json:"failed"`
	Skipped int         `json:"skipped"`
	Items   []closeItem `json:"items"`
}

func cmdClose(args []string) int {
	fs := flag.NewFlagSet("close", flag.ContinueOnError)
	server := fs.String("server", "", "target server DNS/IP (empty = local)")
	userSub := fs.String("user", "", "filter by user substring (case-insensitive)")
	pathSub := fs.String("path", "", "filter by path substring (case-insensitive)")
	locked := fs.Bool("locked", false, "only files with locks > 0")
	yes := fs.Bool("yes", false, "REQUIRED: explicit confirmation (safety for scripts)")
	reason := fs.String("reason", "", "reason recorded in the operation journal")
	asJSON := fs.Bool("json", false, "JSON report to stdout")
	lang := fs.String("lang", "ru", "message language: ru|en")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *lang != "ru" && *lang != "en" {
		fmt.Fprintln(os.Stderr, "error: -lang must be ru or en")
		return 1
	}
	if !*yes {
		fmt.Fprintln(os.Stderr, "error: close requires -yes (explicit confirmation for scripts)")
		return 1
	}

	rows, err := enumRows(*server, *lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", netapi.LocalizeMessage(err.Error(), *lang))
		return 1
	}
	var keys []smb.FileKey
	for _, r := range rows {
		if !matchRow(r, *userSub, *pathSub, *locked) {
			continue
		}
		keys = append(keys, smb.FileKey{ID: r.ID, Path: r.Path, User: r.User})
	}

	if len(keys) == 0 {
		report := closeReport{Items: []closeItem{}}
		printCloseReport(report, *asJSON, *lang)
		if !*asJSON {
			fmt.Println(msg(*lang, "нечего закрывать", "nothing to close"))
		}
		return 0
	}

	ctx := context.Background()
	plan, err := smb.BuildPlan(ctx, *server, keys)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", netapi.LocalizeMessage(err.Error(), *lang))
		return 1
	}
	results := smb.ExecutePlan(ctx, *server, plan)
	entry := smb.BuildJournalEntry(*server, journal.CurrentOperator(), *reason, len(keys), plan, results)

	// Report and audit share the same entry shape (GUI/CLI parity).
	report := closeReport{Items: make([]closeItem, 0, len(entry.Items))}
	for _, it := range entry.Items {
		ci := closeItem{ID: it.ID, Path: it.Path, User: it.User, Status: it.Status, Error: it.Error, Reason: it.SkipReason}
		switch it.Status {
		case "closed":
			report.Closed++
		case "failed":
			report.Failed++
		case "skipped":
			report.Skipped++
		}
		report.Items = append(report.Items, ci)
	}

	journalOK := true
	if err := journal.InitDB(); err != nil {
		fmt.Fprintln(os.Stderr, "warning: journal unavailable:", err)
		journalOK = false
	} else {
		store.Init()
		if _, err := journal.Purge(store.Load().RetentionDays); err != nil {
			fmt.Fprintln(os.Stderr, "warning: journal purge failed:", err)
		}
		if err := journal.Append(entry); err != nil {
			fmt.Fprintln(os.Stderr, "warning: journal append failed:", err)
			journalOK = false
		}
		journal.Close()
	}

	printCloseReport(report, *asJSON, *lang)
	if report.Failed > 0 {
		return 2
	}
	if !journalOK {
		return 3
	}
	return 0
}

func printCloseReport(r closeReport, asJSON bool, lang string) {
	if asJSON {
		data, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(data))
		return
	}
	for _, it := range r.Items {
		var mark string
		switch it.Status {
		case "failed":
			mark = "✗"
		case "skipped":
			mark = "⊘"
		default:
			mark = "✓"
		}
		line := fmt.Sprintf("%s %s (%s)", mark, it.Path, it.User)
		if it.Reason != "" {
			line += " [" + it.Reason + "]"
		}
		if it.Error != "" {
			line += " — " + netapi.LocalizeMessage(it.Error, lang)
		}
		fmt.Println(line)
	}
	fmt.Printf("\nclosed=%d failed=%d skipped=%d\n", r.Closed, r.Failed, r.Skipped)
}

func cmdJournalExport(args []string) int {
	fs := flag.NewFlagSet("journal export", flag.ContinueOnError)
	format := fs.String("format", "csv", "output format: csv|json")
	server := fs.String("server", "", "filter by server (empty = all)")
	out := fs.String("out", "", "write output to file instead of stdout")
	lang := fs.String("lang", "ru", "message language: ru|en")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *lang != "ru" && *lang != "en" {
		fmt.Fprintln(os.Stderr, "error: -lang must be ru or en")
		return 1
	}
	if *format != "csv" && *format != "json" {
		fmt.Fprintln(os.Stderr, "error: -format must be csv or json")
		return 1
	}
	if err := journal.InitDB(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", netapi.LocalizeMessage(err.Error(), *lang))
		return 1
	}
	defer journal.Close()
	store.Init()
	if _, err := journal.Purge(store.Load().RetentionDays); err != nil {
		fmt.Fprintln(os.Stderr, "warning: journal purge failed:", err)
	}

	entries, err := journal.ReadEntriesByServer(*server, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", netapi.LocalizeMessage(err.Error(), *lang))
		return 1
	}
	if len(entries) == 0 {
		fmt.Fprintln(os.Stderr, msg(*lang, "записей в журнале нет", "no journal entries"))
		entries = []journal.Entry{}
	}

	var data []byte
	if *format == "json" {
		data, err = journal.JSONBytes(entries)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	} else {
		data = journal.CSVBytes(entries)
	}
	if err := writeOut(data, *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}
