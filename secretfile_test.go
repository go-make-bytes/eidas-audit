package eidasaudit

import (
	"path/filepath"
	"strings"
	"testing"
)

// A secret file that is named but missing must stop the start. Left alone, the
// empty address would silently select the in-memory store in production.
func TestAMissingDatabaseAddressFileStopsTheStart(t *testing.T) {
	t.Setenv("EIDAS_AUDIT_STORE_DSN_FILE", filepath.Join(t.TempDir(), "absent"))
	// The file is missing on purpose: the start does not wait for it.
	t.Setenv("SECRET_FILE_WAIT", "0")

	err := boundForFileSecrets(t).Validate(nil)
	if err == nil || !strings.Contains(err.Error(), "EIDAS_AUDIT_STORE_DSN_FILE") {
		t.Fatalf("Validate = %v, want an error naming EIDAS_AUDIT_STORE_DSN_FILE", err)
	}
}
