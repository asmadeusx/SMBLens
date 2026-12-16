// Command probe is a DEV-ONLY harness to compare NetAPI output with mmc.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"smblens/internal/netapi"
	"smblens/internal/smb"
)

func main() {
	server := flag.String("server", "", "target server (empty = local)")
	userFilter := flag.String("user", "", "filter by username (case-insensitive substring)")
	closeID := flag.Uint("close", 0, "DEV-TEST: close file by ID (requires -path and -closeuser)")
	closePath := flag.String("path", "", "DEV-TEST: path for -close")
	closeUser := flag.String("closeuser", "", "DEV-TEST: user for -close")
	flag.Parse()

	ctx := context.Background()

	if *closeID != 0 {
		if *closePath == "" || *closeUser == "" {
			fmt.Fprintln(os.Stderr, "error: -close requires -path and -closeuser")
			os.Exit(1)
		}
		key := smb.FileKey{ID: uint32(*closeID), Path: *closePath, User: *closeUser}
		plan, err := smb.BuildPlan(ctx, *server, []smb.FileKey{key})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("Plan: ready=%d gone=%d stale=%d\n", len(plan.Ready), len(plan.Gone), len(plan.Stale))
		if len(plan.Ready) == 0 {
			fmt.Println("nothing to close")
			return
		}
		results := smb.ExecutePlan(ctx, *server, plan)
		for _, r := range results {
			if r.Err == nil {
				fmt.Printf("closed: %s\n", r.Key)
			} else {
				fmt.Printf("failed: %s → %v\n", r.Key, r.Err)
			}
		}
		return
	}

	start := time.Now()
	files, err := netapi.EnumOpenFiles(*server)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	clients, sessErr := netapi.ClientsByUser(*server)
	if sessErr != nil {
		fmt.Fprintln(os.Stderr, "sessions:", sessErr)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPATH\tUSER\tCLIENT\tLOCKS\tMODE")
	count := 0
	for _, f := range files {
		if *userFilter != "" && !strings.Contains(strings.ToLower(f.User), strings.ToLower(*userFilter)) {
			continue
		}
		mode := "Read"
		if f.Permissions&netapi.PermWrite != 0 {
			mode = "Write+Read"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%d\t%s\n", f.ID, f.Path, f.User, clients[strings.ToLower(f.User)], f.Locks, mode)
		count++
	}
	w.Flush()
	fmt.Printf("\n%d open files in %s\n", count, time.Since(start).Round(time.Millisecond))
}
