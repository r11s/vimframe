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

	if err := f.NewFolder("", "  src  "); err != nil {
		t.Fatalf("plain name: %v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "src")); err != nil || !info.IsDir() {
		t.Fatalf("folder src not created (spaces around the name are cut): %v", err)
	}
	if err := f.NewFolder("", "Ünï cöde"); err != nil {
		t.Errorf("name with spaces and umlauts: %v", err)
	}
	if err := f.NewFolder("", ".config"); err != nil {
		t.Errorf("name with a leading dot: %v", err)
	}

	// An existing folder or file is not touched.
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o666); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"src", "a.txt"} {
		if err := f.NewFolder("", name); err == nil {
			t.Errorf("%q exists, want an error", name)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(root, "a.txt")); string(data) != "x" {
		t.Error("existing file was changed")
	}

	for _, name := range []string{"", "   ", ".", "..", "a/b", `a\b`, "../x", "/abs", "dot.", "tab\tname", "new\nline"} {
		if err := f.NewFolder("", name); err == nil {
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
	if err := (&FileService{}).NewFolder("", "x"); err == nil {
		t.Error("no folder open, want an error")
	}
}

// TestNewInFolder: new entries go into the folder that was clicked, never out
// of the opened folder.
func TestNewInFolder(t *testing.T) {
	root := t.TempDir()
	f := &FileService{root: root, term: &TerminalService{}}
	if err := os.MkdirAll(filepath.Join(root, "a", "b"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := f.NewFolder("a/b", "c"); err != nil {
		t.Fatalf("folder in a subfolder: %v", err)
	}
	if info, err := os.Stat(filepath.Join(root, "a", "b", "c")); err != nil || !info.IsDir() {
		t.Fatalf("a/b/c not created: %v", err)
	}
	for _, dir := range []string{"..", "../x", "a/../..", "/abs"} {
		if err := f.NewFolder(dir, "z"); err == nil {
			t.Errorf("dir %q: want an error", dir)
		}
		if err := f.NewFile(dir, "z.txt"); err == nil {
			t.Errorf("dir %q: want an error for a file", dir)
		}
	}
	if err := f.NewFolder("missing", "z"); err == nil {
		t.Error("a folder that does not exist, want an error")
	}
}

// TestNewFile: the file is created empty and never overwrites. Without Vim the
// opening fails, but the file stays.
func TestNewFile(t *testing.T) {
	root := t.TempDir()
	f := &FileService{root: root, term: &TerminalService{}}
	if err := f.NewFile("", "new.txt"); err == nil {
		t.Error("no Vim here, want the error of the opening")
	}
	if info, err := os.Stat(filepath.Join(root, "new.txt")); err != nil || info.Size() != 0 {
		t.Fatalf("new.txt not created empty: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "old.txt"), []byte("keep"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := f.NewFile("", "old.txt"); err == nil {
		t.Error("existing file, want an error")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "old.txt")); string(data) != "keep" {
		t.Error("existing file was changed")
	}
	for _, name := range []string{"", "a/b", "..", "dot."} {
		if err := f.NewFile("", name); err == nil {
			t.Errorf("%q: want an error", name)
		}
	}
}

// TestFullPath: the full path of an entry, nothing outside the folder.
func TestFullPath(t *testing.T) {
	root := t.TempDir()
	f := &FileService{root: root}
	got, err := f.FullPath("a/b.txt")
	if want := filepath.Join(root, "a", "b.txt"); err != nil || got != want {
		t.Errorf("FullPath = %q, %v; want %q", got, err, want)
	}
	if got, err := f.FullPath(""); err != nil || got != root {
		t.Errorf("FullPath of the folder = %q, %v; want %q", got, err, root)
	}
	if _, err := f.FullPath("../x"); err == nil {
		t.Error("outside the folder, want an error")
	}
}
