// Package approvedchange puts the change that was approved with a Task into a checkout's specifications, with the program
// that runs `dialekt put` (spec approved-change). Loom knows nothing of the format of the change or of dialekt/.
package approvedchange

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// Folder is where dialekt keeps the specifications, at the root of a repository.
const Folder = "dialekt"

// Put runs program, which runs `dialekt put`, in dir, the root of a repository's files, with the number of the Task and the
// absolute path of the file with the approved change. When the program refuses, the error holds what it wrote to its
// standard error.
func Put(program, dir, task, changeFile string) error {
	if program == "" || !filepath.IsAbs(changeFile) {
		return fmt.Errorf("PUT_CHANGE names no program that puts the approved change in, or the change's path %q isn't absolute", changeFile)
	}
	var refusal bytes.Buffer
	cmd := exec.Command(program, task, changeFile)
	cmd.Dir = dir
	cmd.Stderr = &refusal
	err := cmd.Run()
	if err != nil {
		err = fmt.Errorf("dialekt put: %w\n%s", err, strings.TrimSpace(refusal.String()))
	}
	return err
}

// File is a file of dialekt/ as it is put.
type File struct {
	Data       []byte
	Executable bool
}

// IsREADME says whether a path in dialekt/ is one of the README.md files that nobody approves with a Task.
func IsREADME(p string) bool { return path.Base(p) == "README.md" }

// Files gives the regular files of dir's dialekt/, at their repository paths, links left out.
func Files(dir string) (map[string]File, error) {
	files := map[string]File{}
	root := filepath.Join(dir, Folder)
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			if errors.Is(err, fs.ErrNotExist) && p == root {
				err = nil
			}
			return err
		}
		info, infoErr := e.Info()
		data, readErr := os.ReadFile(p)
		rel, relErr := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = File{data, infoErr == nil && info.Mode()&0o111 != 0}
		return errors.Join(infoErr, readErr, relErr)
	})
	return files, err
}

// Same says whether the files of a and b, those that keep(path) says, are the same.
func Same(a, b map[string]File, keep func(string) bool) bool {
	for p, f := range a {
		if g, ok := b[p]; keep(p) && (!ok || !bytes.Equal(f.Data, g.Data) || f.Executable != g.Executable) {
			return false
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok && keep(p) {
			return false
		}
	}
	return true
}

// NotREADME is for Same and Replace: every file of dialekt/ but a README.md.
func NotREADME(p string) bool { return !IsREADME(p) }

// Replace makes the files of dir's dialekt/ that keep(path) says the files of want, which are those of a dialekt/ as it was put.
func Replace(dir string, want map[string]File, keep func(string) bool) error {
	have, errs := Files(dir)
	var all []error
	for p := range have {
		if keep(p) {
			all = append(all, os.Remove(filepath.Join(dir, filepath.FromSlash(p))))
		}
	}
	for p, f := range want {
		if !keep(p) {
			continue
		}
		out := filepath.Join(dir, filepath.FromSlash(p))
		mode := os.FileMode(0o644)
		if f.Executable {
			mode = 0o755
		}
		all = append(all, os.MkdirAll(filepath.Dir(out), 0o755), os.WriteFile(out, f.Data, mode))
	}
	return errors.Join(append(all, errs)...)
}

// git runs git in dir, reading no configuration but the repository's.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0")
	var refusal bytes.Buffer
	cmd.Stderr = &refusal
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w\n%s", args[0], err, bytes.TrimSpace(refusal.Bytes()))
	}
	return out, nil
}

// Fetch makes checkout hold commit, fetching it from url when it doesn't. The repositories are public: no token.
func Fetch(checkout, url, commit string) error {
	if _, err := git(checkout, "cat-file", "-e", commit+"^{commit}"); err == nil {
		return nil
	}
	_, err := git(checkout, "fetch", "--quiet", "--depth=1", url, commit)
	return err
}

// Extract writes the regular files of commit, which checkout holds, into the empty folder dir. Attributes of the commit
// don't apply: no file is left out or changed by them.
func Extract(checkout, commit, dir string) error {
	empty, emptyErr := git(checkout, "hash-object", "-t", "tree", "--stdin")
	archive, archiveErr := git(checkout, "--attr-source="+strings.TrimSpace(string(empty)), "archive", "--format=tar", commit)
	root, rootErr := os.OpenRoot(dir)
	if err := errors.Join(emptyErr, archiveErr, rootErr); err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(bytes.NewReader(archive))
	var written error // of the file before
	for {
		h, err := tr.Next()
		if err != nil || written != nil {
			if errors.Is(err, io.EOF) {
				err = nil
			}
			return errors.Join(err, written)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		mode := os.FileMode(0o644)
		if h.Mode&0o111 != 0 {
			mode = 0o755
		}
		if err := root.MkdirAll(path.Dir(h.Name), 0o755); err != nil {
			return err
		}
		f, err := root.OpenFile(h.Name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(f, tr)
		written = errors.Join(copyErr, f.Close())
	}
}

// Handed is what prepare hands on for finalize to put in again: the approved text and the commit on main that it goes into.
type Handed struct {
	Commit string `json:"commit"`
	Change string `json:"change"`
}

// Marshal gives the bytes that are handed on, and their SHA-256 in hex.
func (h Handed) Marshal() (data []byte, sum string) {
	data, _ = json.Marshal(h) // two strings always encode
	return data, Sum(data)
}

// Parse reads what Marshal gave.
func Parse(data []byte) (Handed, error) {
	var h Handed
	err := json.Unmarshal(data, &h)
	if err == nil && h.Commit == "" {
		err = errors.New("it names no commit")
	}
	if err != nil {
		err = fmt.Errorf("the approved change that was handed on: %w", err)
	}
	return h, err
}

// Sum is the SHA-256 of data, in hex.
func Sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
