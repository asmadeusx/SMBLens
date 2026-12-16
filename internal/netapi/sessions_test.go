//go:build windows

package netapi

import "testing"

func TestJoinClients(t *testing.T) {
	sessions := []Session{
		{Client: "10.0.0.5", User: "Alice"},
		{Client: "10.0.0.5", User: "alice"}, // same client, case-duplicate user
		{Client: "10.0.0.9", User: "alice"},
		{Client: "", User: "bob"}, // empty client skipped
		{Client: "10.0.0.7", User: "bob"},
	}
	got := joinClients(sessions)
	if got["alice"] != "10.0.0.5, 10.0.0.9" {
		t.Fatalf("alice = %q", got["alice"])
	}
	if got["bob"] != "10.0.0.7" {
		t.Fatalf("bob = %q", got["bob"])
	}
}
