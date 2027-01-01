//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package web_test

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// The page's loader gives Go's os the origin private file system
// (nsgo-fs.js), and the app's directories in it.
func TestOSKeepsFiles(t *testing.T) {
	dirs := core.AppDirs("dev.test")
	if dirs.Data != "/data" || dirs.Cache != "/cache" || dirs.Logs != "/data/logs" {
		t.Fatalf("AppDirs = %+v, want the directories of nsgo-fs.js", dirs)
	}
	dir := filepath.Join(dirs.Data, "fs", "a", "b")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll of a directory that is there: %v", err)
	}
	name := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(name, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(", world")); err != nil {
		t.Fatal(err)
	}
	// A second file of the same path sees the first's writes.
	r, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 5)
	if _, err := r.ReadAt(buf, 7); err != nil || string(buf) != "world" {
		t.Fatalf("ReadAt = %q, %v", buf, err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	all, err := io.ReadAll(r)
	if err != nil || string(all) != "hello, world" {
		t.Fatalf("ReadAll = %q, %v", all, err)
	}
	r.Close()
	if st, err := os.Stat(name); err != nil || st.Size() != 12 || st.IsDir() {
		t.Fatalf("Stat = %v, %v", st, err)
	}
	if err := os.Truncate(name, 5); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name); err != nil || string(got) != "hello" {
		t.Fatalf("after Truncate: %q, %v", got, err)
	}
	if _, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("O_EXCL of a file that is there: %v", err)
	}
	if _, err := os.Open(filepath.Join(dir, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Open of a missing file: %v", err)
	}
	// Rename replaces a file that is there, as a write by a temporary file does.
	tmp := filepath.Join(dir, "f.tmp")
	if err := os.WriteFile(tmp, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, name); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, []byte("new")) {
		t.Fatalf("after Rename: %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "g.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"f.txt", "g.txt"}) {
		t.Fatalf("ReadDir = %q", names)
	}
	if err := os.Remove(filepath.Join(dirs.Data, "fs", "a")); err == nil {
		t.Fatal("removed a directory with files in it")
	}
	if err := os.Rename(filepath.Join(dirs.Data, "fs", "a"), filepath.Join(dirs.Data, "fs", "moved")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dirs.Data, "fs", "moved", "b", "f.txt")); err != nil || string(got) != "new" {
		t.Fatalf("a file of a moved directory: %q, %v", got, err)
	}
	if err := os.RemoveAll(filepath.Join(dirs.Data, "fs")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dirs.Data, "fs")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Stat after RemoveAll: %v", err)
	}
}
