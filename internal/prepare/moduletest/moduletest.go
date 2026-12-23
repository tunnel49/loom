// Package moduletest stands in for Go's module proxy, for tests of a commit that needs another module.
package moduletest

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// The files of a small Go module that needs example.com/thread, the only module Proxy has.
const (
	GoMod = "module example.com/loomed\n\ngo 1.27\n\nrequire example.com/thread v1.0.0\n"
	GoSum = "example.com/thread v1.0.0 h1:MAAjGfmRet82zUH8KkWGyeoSInNbcKuXUoPGuZBYwnc=\nexample.com/thread v1.0.0/go.mod h1:EQIaZB5KWpny2oxtxSoWOieLIWlCktPgqIJriZ+0GfY=\n"
	Test  = `package loomed

import (
	"testing"

	"example.com/thread"
)

func TestThread(t *testing.T) {
	if thread.Colour != "red" {
		t.Error(thread.Colour)
	}
}
`
)

// Proxy gives the GOPROXY of a module proxy, and has Go keep what it downloads in a folder of the test's own.
func Proxy(t *testing.T) string {
	t.Helper()
	const goMod = "module example.com/thread\n\ngo 1.27\n"
	proxy := t.TempDir()
	versions := filepath.Join(proxy, "example.com", "thread", "@v")
	if err := os.MkdirAll(versions, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"list": "v1.0.0\n", "v1.0.0.info": `{"Version":"v1.0.0"}`, "v1.0.0.mod": goMod,
	} {
		if err := os.WriteFile(filepath.Join(versions, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Create(filepath.Join(versions, "v1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for name, content := range map[string]string{"go.mod": goMod, "thread.go": "package thread\n\nconst Colour = \"red\"\n"} {
		w, err := z.Create("example.com/thread@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	// Writable, so that the test's folders can be removed.
	t.Setenv("GOFLAGS", "-modcacherw")
	t.Setenv("GOMODCACHE", t.TempDir())
	return "file://" + filepath.ToSlash(proxy)
}
