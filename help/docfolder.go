// docfolder.go: asks Vim where its help is.

package help

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// docFolder starts Vim briefly without any settings and lets it name
// $VIMRUNTIME. Vim writes the answer into a temporary file. The result is the
// folder "doc" in it.
func docFolder(program string) (string, error) {
	answer, err := os.CreateTemp("", "vimframe-help-*")
	if err != nil {
		return "", err
	}
	answer.Close()
	defer os.Remove(answer.Name())

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	quoted := strings.ReplaceAll(answer.Name(), "'", "''")
	cmd := exec.CommandContext(ctx, program, "-N", "-u", "NONE", "-i", "NONE", "-n", "-es",
		"--cmd", "set encoding=utf-8",
		"-c", "call writefile([$VIMRUNTIME], '"+quoted+"')",
		"-c", "qa!")
	hideWindow(cmd)
	// In Ex mode Vim does not always exit with 0, even on success; the answer
	// counts.
	runErr := cmd.Run()

	data, err := os.ReadFile(answer.Name())
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(data))
	if root == "" {
		return "", fmt.Errorf("%s did not answer: %v", program, runErr)
	}
	dir := filepath.Join(root, "doc")
	if _, err := os.Stat(filepath.Join(dir, "tags")); err != nil {
		return "", fmt.Errorf("%s: no help in %s", program, dir)
	}
	return dir, nil
}
