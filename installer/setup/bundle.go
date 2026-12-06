package setup

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// copyBundle puts an app bundle (macOS) at target. "ditto" is part of macOS and
// copies a bundle as it is, with the links and the permissions in it.
func copyBundle(source, target string) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if out, err := exec.Command("ditto", source, target).CombinedOutput(); err != nil {
		return fmt.Errorf("ditto: %v: %s", err, strings.TrimSpace(string(out)))
	}
	// A program that was downloaded has a mark that makes the system ask; one
	// that was built here has none, so this is only a precaution.
	_ = exec.Command("xattr", "-dr", "com.apple.quarantine", target).Run()
	return nil
}
