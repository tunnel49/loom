package prepare

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// packages hands on the packages that d asks for: the Rust packages of the Cargo.lock in commit's root, or, when it asks
// for none, the Go modules of the go.mod files it opens.
func packages(commit string, d definition.Definition, proxy string) error {
	if d.Packages == definition.Cargo {
		return cargoPackages(commit)
	}
	return modules(commit, d, proxy)
}

// crates is how Cargo writes the source of a package from crates.io in a Cargo.lock.
const crates = "registry+https://github.com/rust-lang/crates.io-index"

// The kinds of lines that Cargo itself writes in a Cargo.lock. A line of another kind isn't let through, since TOML has
// other ways to write the same source.
var (
	lockLine = regexp.MustCompile(`^(` +
		`|#.*` + // an empty line, or a comment
		`|version = [0-9]+` +
		`|\[\[package\]\]|\[\[patch\.unused\]\]` +
		`|name = "[A-Za-z0-9_.-]+"` +
		`|version = "[0-9A-Za-z.+-]+"` +
		`|checksum = "[0-9a-f]{64}"` +
		`|dependencies = \[|\]` +
		`)$`)
	lockSource = regexp.MustCompile(`^source = "([^"\\]*)"$`)
	// lockDependency is a package that another one needs, by name, or with its version and, where two have the same, its source.
	lockDependency = regexp.MustCompile(`^ "[A-Za-z0-9_.-]+( [0-9A-Za-z.+-]+( \(([^")\\]*)\))?)?",$`)
)

// checkLock reads a Cargo.lock and fails at the first line that isn't of a kind Cargo writes, or that names a source other
// than crates.io, naming the line and its number.
func checkLock(lock []byte) error {
	for i, line := range strings.Split(string(lock), "\n") {
		n := i + 1
		if m := lockSource.FindStringSubmatch(line); m != nil {
			if m[1] != crates {
				return fmt.Errorf("line %d of Cargo.lock: the package comes from %s, and only crates.io is allowed: %s", n, m[1], line)
			}
			continue
		}
		if m := lockDependency.FindStringSubmatch(line); m != nil {
			if m[3] != "" && m[3] != crates {
				return fmt.Errorf("line %d of Cargo.lock: the package comes from %s, and only crates.io is allowed: %s", n, m[3], line)
			}
			continue
		}
		if !lockLine.MatchString(line) {
			return fmt.Errorf("line %d of Cargo.lock isn't written as Cargo writes it, and isn't let through: %s", n, line)
		}
	}
	return nil
}

// cargoPackages puts the packages of crates.io that the Cargo.lock in commit's root names in the folder vendor there, in the
// place of what the commit has at vendor. Cargo checks each against its hash in Cargo.lock. Cargo starts in an empty folder
// outside commit, with the toolchain of the runner named, so that the commit's .cargo/config.toml and rust-toolchain.toml
// decide neither where the packages come from nor what runs.
func cargoPackages(commit string) error {
	if abs, err := filepath.Abs(commit); err == nil {
		commit = abs
	}
	vendor := filepath.Join(commit, "vendor")
	// Only ordinary files are read or handed to Cargo: a link could lead to a file of the runner, and an error would print it.
	if info, err := os.Lstat(filepath.Join(commit, "Cargo.lock")); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("prepare: getting the commit's Rust packages: Cargo.lock isn't a regular file")
	}
	lock, err := os.ReadFile(filepath.Join(commit, "Cargo.lock"))
	if err != nil {
		return fmt.Errorf("prepare: getting the commit's Rust packages: %w", err)
	}
	if err := checkLock(lock); err != nil {
		return fmt.Errorf("prepare: getting the commit's Rust packages: %w", err)
	}
	var linked []string
	_ = filepath.WalkDir(commit, func(p string, e fs.DirEntry, err error) error {
		if err == nil && e.IsDir() && p == vendor {
			return fs.SkipDir // it is replaced
		}
		// What can't be read, Cargo meets too, and says so.
		if err == nil && e.Name() == "Cargo.toml" && !e.Type().IsRegular() {
			linked = append(linked, strings.TrimPrefix(filepath.ToSlash(p), filepath.ToSlash(commit)+"/"))
		}
		return nil
	})
	if len(linked) > 0 {
		return fmt.Errorf("prepare: getting the commit's Rust packages: %s isn't a regular file", strings.Join(linked, ", "))
	}
	empty, err := os.MkdirTemp("", "cargo-")
	defer os.RemoveAll(empty)
	// RemoveAll removes a link and not what it points to; cargo vendor would follow the link and empty its target.
	if err := errors.Join(err, os.RemoveAll(vendor)); err != nil {
		return fmt.Errorf("prepare: getting the commit's Rust packages: %w", err)
	}
	cmd := exec.Command("cargo", "vendor", "--locked", "--manifest-path", filepath.Join(commit, "Cargo.toml"), vendor)
	cmd.Dir = empty
	cmd.Env = append(os.Environ(), "RUSTUP_TOOLCHAIN=stable")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if _, err := cmd.Output(); err != nil {
		return fmt.Errorf("prepare: getting the commit's Rust packages: cargo vendor: %w\n%s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	// The workspace never holds a file like this, so a package that has one would fail in the agent's hands without a reason.
	// A repository with no package has no vendor, and Cargo has read what it has.
	var secret string
	_ = filepath.WalkDir(vendor, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && secret == "" && workspace.Secret(e.Name()) {
			secret = strings.TrimPrefix(filepath.ToSlash(p), filepath.ToSlash(commit)+"/")
		}
		return nil
	})
	if secret != "" {
		return fmt.Errorf("prepare: getting the commit's Rust packages: the package file %s is named like a secret, which the workspace never holds", secret)
	}
	return nil
}
