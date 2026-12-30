package cli

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// readSettings reads the nearest dogtag.toml, from the current folder up to the root. It gives the way to it from here, and the way back from its folder.
// Without one it gives no text.
func (p place) readSettings() (text []byte, file, back string, err error) {
	for folder := p.here; ; folder = filepath.Dir(folder) {
		if back, err = filepath.Rel(folder, p.here); err != nil {
			return nil, settingsFile, "", err
		}
		if file, err = filepath.Rel(p.here, filepath.Join(folder, settingsFile)); err != nil {
			return nil, settingsFile, "", err
		}
		text, err = os.ReadFile(file)
		if err != nil && errors.Is(err, fs.ErrNotExist) && folder != p.root {
			continue
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil, settingsFile, "", nil
		}
		return text, filepath.ToSlash(file), filepath.ToSlash(back), err
	}
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// place is where dogtag runs: where the current folder really is, the project's root, and the way from the root to the folder, empty at the root.
type place struct{ here, root, below string }

// whereabouts finds the root of the repository around the current folder. Outside a repository the current folder is the root.
// It looks for .git where the folder really is, as Git does, since asking Git would start it once more in every run.
func whereabouts() (place, error) {
	here, err := os.Getwd()
	if err != nil {
		return place{}, err
	}
	here, err = filepath.EvalSymlinks(here)
	if err != nil {
		return place{}, err
	}
	root, err := rootAbove(here)
	if err != nil {
		return place{}, err
	}
	below := strings.TrimPrefix(here[len(root):], string(filepath.Separator))
	return place{here, root, filepath.ToSlash(below)}, nil
}

func rootAbove(here string) (string, error) {
	for root := here; ; root = filepath.Dir(root) {
		git := filepath.Join(root, ".git")
		info, err := os.Stat(git)
		// Git passes over a folder of that name that holds no repository. In a worktree or submodule it is a file.
		if err == nil && info.IsDir() {
			_, err = os.Lstat(filepath.Join(git, "HEAD"))
		}
		if err == nil {
			return root, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if root == filepath.Dir(root) {
			return here, nil
		}
	}
}

// fromHere gives a whole path in the project as Git does, from the current folder on, and any other as it is.
// From the top down, the first folder that really lies in the project is where the path enters it. What comes after is read as it is written, links and all, as in a short path, so a whole path has one answer wherever it is asked from.
func (p place) fromHere(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return path, nil
	}
	path = filepath.Clean(path)
	top := len(filepath.VolumeName(path)) + 1
	for at := range path {
		if !os.IsPathSeparator(path[at]) {
			continue
		}
		at = min(max(at, top), len(path)) // a Windows share may be all there is
		real, err := filepath.EvalSymlinks(path[:at])
		if errors.Is(err, fs.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
		if inside, err := filepath.Rel(p.root, real); err == nil && filepath.IsLocal(inside) {
			return filepath.Rel(p.here, filepath.Join(real, path[at:]))
		}
	}
	return path, nil
}

var errNoGit = exec.ErrNotFound

func tracked(failed *error) iter.Seq[string] { return git(failed, "ls-files", "-z") }

func staged(failed *error) iter.Seq[string] {
	return git(failed, "diff", "--cached", "--name-only", "--diff-filter=ACR", "--relative", "-z")
}

// git starts a Git command and gives the paths it prints, each ended by a zero byte, as they come: a large project's list never stands in memory whole.
// What went wrong is in failed once the paths have been read.
func git(failed *error, args ...string) iter.Seq[string] {
	command := exec.Command("git", args...)
	var said strings.Builder
	command.Stderr = &said
	out, err := command.StdoutPipe()
	if err == nil {
		err = command.Start()
	}
	return func(yield func(string) bool) {
		if *failed = err; err != nil {
			return
		}
		paths := bufio.NewReader(out)
		for {
			path, err := paths.ReadString(0)
			if err != nil || !yield(path[:len(path)-1]) {
				break
			}
		}
		if err := command.Wait(); err != nil {
			reason, _, _ := strings.Cut(strings.TrimSpace(said.String()), "\n")
			*failed = fmt.Errorf("git: %s", cmp.Or(reason, err.Error()))
		}
	}
}
