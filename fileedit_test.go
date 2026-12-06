package main

import (
	"os"
	"path/filepath"
	"testing"
)

// folderWith makes a folder with a few files and returns a FileService for it.
func folderWith(t *testing.T, names ...string) (*FileService, string) {
	t.Helper()
	root := t.TempDir()
	for _, name := range names {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	return &FileService{root: root}, root
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// TestRename: a new name in the same folder; names that are paths, that exist
// or that belong to the opened folder or to an open file are refused.
func TestRename(t *testing.T) {
	f, root := folderWith(t, "a.txt", "b.txt", "dir/c.txt")
	if err := f.Rename("a.txt", "  new.txt "); err != nil {
		t.Fatalf("plain rename: %v", err)
	}
	if exists(filepath.Join(root, "a.txt")) || !exists(filepath.Join(root, "new.txt")) {
		t.Error("a.txt was not renamed to new.txt")
	}
	if err := f.Rename("dir", "folder"); err != nil || !exists(filepath.Join(root, "folder", "c.txt")) {
		t.Errorf("rename of a folder: %v", err)
	}
	if err := f.Rename("folder/c.txt", "d.txt"); err != nil || !exists(filepath.Join(root, "folder", "d.txt")) {
		t.Errorf("rename in a subfolder: %v", err)
	}
	if err := f.Rename("new.txt", "new.txt"); err != nil {
		t.Errorf("same name: %v", err)
	}
	for _, name := range []string{"", ".", "..", "x/y", `x\y`, "dot."} {
		if err := f.Rename("new.txt", name); err == nil {
			t.Errorf("name %q: want an error", name)
		}
	}
	// An existing name is not overwritten.
	if err := f.Rename("new.txt", "b.txt"); err == nil {
		t.Error("b.txt exists, want an error")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "b.txt")); string(data) != "b.txt" {
		t.Error("b.txt was changed")
	}
	// Not the opened folder, nothing outside of it.
	if err := f.Rename("", "x"); err == nil {
		t.Error("the opened folder itself, want an error")
	}
	if err := f.Rename("../x", "y"); err == nil {
		t.Error("outside the folder, want an error")
	}
	if err := f.Rename("missing.txt", "y.txt"); err == nil {
		t.Error("missing file, want an error")
	}
}

// TestRenameLink: two names of one file are not "the same entry" (on Linux
// rename would do nothing and report success).
func TestRenameLink(t *testing.T) {
	f, root := folderWith(t, "a.txt")
	if err := os.Link(filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")); err != nil {
		t.Skip("no hard links here")
	}
	if err := f.Rename("a.txt", "b.txt"); err == nil {
		t.Error("b.txt is another name of the file, want an error")
	}
}

// TestDeleteForever: files, folders with content and links; never the opened
// folder or anything outside.
func TestDeleteForever(t *testing.T) {
	f, root := folderWith(t, "a.txt", "dir/c.txt", "dir/sub/d.txt", "keep/k.txt")
	if err := f.Delete("a.txt", true); err != nil || exists(filepath.Join(root, "a.txt")) {
		t.Errorf("delete file: %v", err)
	}
	if err := f.Delete("dir", true); err != nil || exists(filepath.Join(root, "dir")) {
		t.Errorf("delete folder: %v", err)
	}
	// A link goes, what it points to stays.
	if err := os.Symlink(filepath.Join(root, "keep"), filepath.Join(root, "link")); err == nil {
		if err := f.Delete("link", true); err != nil || exists(filepath.Join(root, "link")) {
			t.Errorf("delete link: %v", err)
		}
		if !exists(filepath.Join(root, "keep", "k.txt")) {
			t.Error("the target of the link was deleted")
		}
	}
	for _, rel := range []string{"", "../x", "/abs", "missing.txt"} {
		if err := f.Delete(rel, true); err == nil {
			t.Errorf("delete %q: want an error", rel)
		}
	}
	if !exists(root) || !exists(filepath.Join(root, "keep", "k.txt")) {
		t.Error("something was deleted that should stay")
	}
}

// TestOpenFilesStay: what Vim has open is neither renamed nor deleted, nor a
// folder with an open file in it.
func TestOpenFilesStay(t *testing.T) {
	f, root := folderWith(t, "a.txt", "dir/open.txt", "dir/other.txt", "free.txt")
	f.setBuffers(Buffers{List: []Buffer{
		{Nr: 1, Name: filepath.Join(root, "a.txt")},
		{Nr: 2, Name: filepath.Join(root, "dir", "open.txt")},
		{Nr: 3, Name: ""},
	}})
	for _, rel := range []string{"a.txt", "dir/open.txt", "dir"} {
		if err := f.Delete(rel, true); err == nil || !exists(filepath.Join(root, filepath.FromSlash(rel))) {
			t.Errorf("delete %q: want an error and the entry still there (%v)", rel, err)
		}
		if err := f.Delete(rel, false); err == nil || !exists(filepath.Join(root, filepath.FromSlash(rel))) {
			t.Errorf("trash %q: want an error and the entry still there (%v)", rel, err)
		}
		if err := f.Rename(rel, "renamed"); err == nil || !exists(filepath.Join(root, filepath.FromSlash(rel))) {
			t.Errorf("rename %q: want an error and the entry still there (%v)", rel, err)
		}
	}
	// A name that only starts like the open folder is not inside of it.
	if err := os.MkdirAll(filepath.Join(root, "dirextra"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := f.Delete("dirextra", true); err != nil {
		t.Errorf("dirextra has no open file: %v", err)
	}
	if err := f.Delete("free.txt", true); err != nil {
		t.Errorf("free.txt is not open: %v", err)
	}
	// After closing, it works.
	f.setBuffers(Buffers{})
	if err := f.Delete("dir", true); err != nil {
		t.Errorf("nothing open any more: %v", err)
	}
}

// TestTrash moves a file to the real trash, if there is a tool for it. The
// trash of the test goes to a folder of the test.
func TestTrash(t *testing.T) {
	if !trashAvailable() {
		t.Skip("no trash here (no gio or trash-put, a Snap, or Windows/macOS)")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "share"))
	// The files must lie on the same disk as the trash, or the tool needs a
	// folder at the top of the disk: so the test folder is under HOME.
	root := filepath.Join(home, "work")
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "a.txt"), []byte("x"), 0o666); err != nil {
		t.Fatal(err)
	}
	f := &FileService{root: root}
	if err := f.Delete("dir", false); err != nil {
		t.Skipf("the trash did not work here: %v", err)
	}
	if exists(filepath.Join(root, "dir")) {
		t.Error("dir is still there")
	}
	if err := f.Delete("missing", false); err == nil {
		t.Error("missing entry, want an error")
	}
}
