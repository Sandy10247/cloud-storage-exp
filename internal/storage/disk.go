// Package storage saves and opens files on the local disk.
package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

var (
	// ErrInvalidName means the caller supplied a file name that cannot be stored safely.
	ErrInvalidName = errors.New("invalid file name")
	// ErrNotFound means the named file is not in the store.
	ErrNotFound = errors.New("file not found")
)

// Disk is a flat object store rooted at a single directory.
type Disk struct {
	root string
}

// New creates root if needed and returns a store that keeps every object inside it.
func New(dir string) (*Disk, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &Disk{root: abs}, nil
}

// Root is the absolute directory that holds stored files.
func (d *Disk) Root() string {
	return d.root
}

// Save writes r under name, replacing any existing object with that name.
// The returned name is the stored base name.
func (d *Disk) Save(name string, r io.Reader) (string, int64, error) {
	stored, path, err := d.resolve(name)
	if err != nil {
		return "", 0, err
	}
	incoming := filepath.Join(d.root, ".incoming")
	if err := os.MkdirAll(incoming, 0o755); err != nil {
		return "", 0, err
	}

	tmp, err := os.CreateTemp(incoming, "part-*")
	if err != nil {
		return "", 0, err
	}
	tmpName := tmp.Name()

	n, copyErr := io.Copy(tmp, r)
	closeErr := tmp.Close()
	if copyErr != nil {
		_ = os.Remove(tmpName)
		return "", 0, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpName)
		return "", 0, closeErr
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return "", 0, err
	}
	return stored, n, nil
}

// Open returns the file stored as name.
func (d *Disk) Open(name string) (*os.File, error) {
	_, path, err := d.resolve(name)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (d *Disk) resolve(name string) (string, string, error) {
	stored, err := cleanName(name)
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(d.root, stored)
	rel, err := filepath.Rel(d.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", ErrInvalidName
	}
	return stored, path, nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 255 {
		return "", ErrInvalidName
	}
	if name == "." || name == ".." || strings.Contains(name, "..") {
		return "", ErrInvalidName
	}
	if strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return "", ErrInvalidName
	}
	base := filepath.Base(name)
	if base != name {
		return "", ErrInvalidName
	}
	for _, r := range name {
		if r == '"' || r == unicode.ReplacementChar || !unicode.IsPrint(r) {
			return "", ErrInvalidName
		}
	}
	return name, nil
}
