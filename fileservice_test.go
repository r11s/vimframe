package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNewFolder checks the names NewFolder accepts and refuses.
func TestNewFolder(t *testing.T) {
	root := t.TempDir()
	f := &FileService{root: root}

	if err := f.NewFolder("  src  "); err != nil {
		t.Fatalf("plain name: %v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "src")); err != nil || !info.IsDir() {
		t.Fatalf("folder src not created (spaces around the name are cut): %v", err)
	}
	if err := f.NewFolder("Ünï cöde"); err != nil {
		t.Errorf("name with spaces and umlauts: %v", err)
	}
	if err := f.NewFolder(".config"); err != nil {
		t.Errorf("name with a leading dot: %v", err)
	}

	// An existing folder or file is not touched.
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o666); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"src", "a.txt"} {
		if err := f.NewFolder(name); err == nil {
			t.Errorf("%q exists, want an error", name)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.txt")); string(data) != "x" {
		t.Error("existing file was changed")
	}

	for _, name := range []string{"", "   ", ".", "..", "a/b", `a\b`, "../x", "/abs", "dot.", "tab\tname", "new\nline"} {
		if err := f.NewFolder(name); err == nil {
			t.Errorf("%q: want an error", name)
		}
	}
	// Nothing outside the folder, nothing extra inside.
	entries, _ := os.ReadDir(root)
	if len(entries) != 4 {
		t.Errorf("folder has %d entries, want 4 (src, Ünï cöde, .config, a.txt)", len(entries))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "x")); err == nil {
		t.Error("a folder was created outside the opened folder")
	}
}

// TestNewFolderNoFolder: without an opened folder nothing is created.
func TestNewFolderNoFolder(t *testing.T) {
	if err := (&FileService{}).NewFolder("x"); err == nil {
		t.Error("no folder open, want an error")
	}
}
