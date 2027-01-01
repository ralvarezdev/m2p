package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestNewRootCmdVersionJSON(t *testing.T) {
	cmd := NewRootCmd("1.2.3", "abc123", "2027-01-01")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"version", "--output", "json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}

	var info versionInfo
	if err := json.Unmarshal(out.Bytes(), &info); err != nil {
		t.Fatalf("decode version json: %v", err)
	}
	if info.Version != "1.2.3" || info.Commit != "abc123" || info.Date != "2027-01-01" {
		t.Errorf("got %+v, want version=1.2.3 commit=abc123 date=2027-01-01", info)
	}
}
