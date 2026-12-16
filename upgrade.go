package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// A partially renamed deployment can otherwise fall back to a new state path,
// a different gateway or a local-only origin. Never include values in errors.
func checkHostingEnvironment() error {
	if strings.TrimSpace(os.Getenv("KINPIN_LEGACY_CONFIG")) != "" {
		return errors.New("rename remaining KINPAGE_HOSTING_* settings to KINPIN_* before starting")
	}
	for _, suffix := range []string{
		"TOKEN", "LISTEN", "STATE_FILE", "BASE_URL", "PUBLIC_HOST_SUFFIX", "ENS_GATEWAY_DOMAIN",
		"KUBO_GATEWAY_HOST", "KUBO_RPC", "KUBO_GATEWAY", "CHECK_INTERVAL", "SYNC_TIMEOUT", "PORT", "ENS_DOH",
	} {
		if os.Getenv("KINPAGE_HOSTING_"+suffix) != "" {
			return fmt.Errorf("rename KINPAGE_HOSTING_%s to KINPIN_%s before starting", suffix, suffix)
		}
	}
	return nil
}

// Check the selected source before openStore can create files or migrate data.
// Never substitute a stale JSON backup for a missing SQLite database.
func checkExistingState(mode, dbFile, legacyFile string) error {
	switch mode {
	case "":
		return nil // fresh installation
	case "sqlite":
		info, err := os.Lstat(dbFile)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("upgrade requires an existing KinPin SQLite database; check the hosting-state volume")
		}
		db, err := openSiteDB(dbFile, true)
		if err != nil {
			return err
		}
		defer db.Close()
		id, version, err := readSiteDBVersion(db.QueryRow)
		if err != nil {
			return err
		}
		if id != siteDBApplicationID || (version != siteDBVersion && version != legacySiteDBVersion) {
			return unsupportedSiteDB(id, version)
		}
		_, err = db.Exec("SELECT slug, payload FROM sites LIMIT 0")
		return err
	case "json":
		if _, err := os.Lstat(dbFile); !errors.Is(err, os.ErrNotExist) {
			return errors.New("JSON import requires an absent SQLite database")
		}
		info, err := os.Lstat(legacyFile)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("upgrade requires existing JSON site state")
		}
		sites, err := readLegacySites(legacyFile)
		if err != nil {
			return err
		}
		if sites == nil {
			return errors.New("missing JSON site state")
		}
		return nil
	default:
		return errors.New("KINPIN_REQUIRE_EXISTING must be sqlite or json when set")
	}
}
