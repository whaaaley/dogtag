package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// readSettings gives nil when there is no such file.
func readSettings(path string) ([]byte, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return text, err
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// fromHere gives a whole path below the current folder as Git does, from that folder on, and any other as it is.
func fromHere(path string) string {
	if !filepath.IsAbs(path) {
		return path
	}
	here, err := os.Getwd()
	if err != nil {
		return path
	}
	short, err := filepath.Rel(here, path)
	if err != nil || !filepath.IsLocal(short) {
		return path
	}
	return short
}

var errNoGit = exec.ErrNotFound

func tracked() ([]string, error) { return git("ls-files", "-z") }

func staged() ([]string, error) {
	return git("diff", "--cached", "--name-only", "--diff-filter=ACR", "--relative", "-z")
}

// git gives the paths a git command prints, each ended by a zero byte.
func git(args ...string) ([]string, error) {
	said, err := exec.Command("git", args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		reason, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n")
		return nil, fmt.Errorf("git: %s", reason)
	}
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(string(said), func(r rune) bool { return r == 0 }), nil
}
