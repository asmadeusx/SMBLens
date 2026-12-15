// Command probe is a DEV-ONLY harness to compare NetAPI output with mmc.
package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"smblens/internal/netapi"
)

func main() {
	server := flag.String("server", "", "target server (empty = local)")
	flag.Parse()

	start := time.Now()
	files, err := netapi.EnumOpenFiles(*server)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPATH\tUSER\tLOCKS\tMODE")
	for _, f := range files {
		mode := "Read"
		if f.Permissions&netapi.PermWrite != 0 {
			mode = "Write+Read"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\n", f.ID, f.Path, f.User, f.Locks, mode)
	}
	w.Flush()
	fmt.Printf("\n%d open files in %s\n", len(files), time.Since(start).Round(time.Millisecond))
}
