package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndOpen(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	name, n, err := store.Save("notes.txt", bytes.NewBufferString("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if name != "notes.txt" || n != 5 {
		t.Fatalf("Save returned %q, %d", name, n)
	}

	f, err := store.Open("notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	body, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "hello" {
		t.Fatalf("body = %q", body)
	}
	if filepath.Dir(f.Name()) != store.Root() {
		t.Fatalf("file stored outside root: %s", f.Name())
	}
}

func TestRejectsPathEscape(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"", ".", "..", "../secret", `a/b.txt`, `a\b.txt`, ".incoming"} {
		if _, _, err := store.Save(name, bytes.NewBufferString("x")); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("Save(%q) err = %v, want ErrInvalidName", name, err)
		}
		if _, err := store.Open(name); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("Open(%q) err = %v, want ErrInvalidName", name, err)
		}
	}

	outside := filepath.Join(filepath.Dir(dir), "secret")
	if _, err := os.Stat(outside); err == nil {
		t.Fatalf("escape wrote %s", outside)
	}
}
