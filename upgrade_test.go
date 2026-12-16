package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectPartialHostingRenameWithoutLeakingSettings(t *testing.T) {
	for _, name := range []string{"KINPAGE_HOSTING_TOKEN", "KINPAGE_HOSTING_STATE_FILE", "KINPIN_LEGACY_CONFIG"} {
		t.Run(name, func(t *testing.T) {
			const value = "test-value-must-not-appear"
			t.Setenv(name, value)
			t.Setenv("KINPIN_TOKEN", strings.Repeat("t", 40))
			if _, err := readConfig(); err == nil || !strings.Contains(err.Error(), "KINPAGE_HOSTING_") || strings.Contains(err.Error(), value) {
				t.Fatal("a partially migrated configuration must be rejected without logging values")
			}
		})
	}
}

func TestUpgradePreservesStateAndDoesNotCreateMissingDB(t *testing.T) {
	dir := t.TempDir()
	dbFile, jsonFile := filepath.Join(dir, "sites.sqlite"), filepath.Join(dir, "sites.json")
	t.Setenv("KINPIN_REQUIRE_EXISTING", "sqlite")
	t.Setenv("KINPIN_STATE_FILE", jsonFile)
	t.Setenv("KINPIN_SQLITE_FILE", dbFile)
	t.Setenv("KINPIN_TOKEN", strings.Repeat("a", 48))
	if err := os.WriteFile(jsonFile, []byte(`{"example":{"slug":"example","source":"example.eth"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readConfig(); err == nil || !strings.Contains(err.Error(), "existing KinPin SQLite") {
		t.Fatal("missing database must not trigger implicit import of an old JSON file")
	}
	if _, err := os.Stat(dbFile); !os.IsNotExist(err) {
		t.Fatal("preflight created the database")
	}
	if err := checkExistingState("json", dbFile, jsonFile); err != nil {
		t.Fatal(err)
	}
	store, err := openStore(dbFile, jsonFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkExistingState("sqlite", dbFile, jsonFile); err != nil {
		t.Fatal(err)
	}
	if err := checkExistingState("json", dbFile, jsonFile); err == nil {
		t.Fatal("must not import stale JSON over SQLite")
	}
	if after, err := os.ReadFile(dbFile); err != nil || !bytes.Equal(before, after) {
		t.Fatal("preflight changed existing state")
	}
}

func TestUpgradeRejectsIncorrectState(t *testing.T) {
	for _, mode := range []string{"json", "sqlite", "typo"} {
		for _, data := range []string{"", "not a database", "null"} {
			dir := t.TempDir()
			dbFile, jsonFile := filepath.Join(dir, "sites.sqlite"), filepath.Join(dir, "sites.json")
			path := dbFile
			if mode == "json" {
				path = jsonFile
			}
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if err := checkExistingState(mode, dbFile, jsonFile); err == nil {
				t.Fatalf("accepted invalid %s state", mode)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != data {
				t.Fatal("preflight modified invalid state")
			}
		}
	}
}
