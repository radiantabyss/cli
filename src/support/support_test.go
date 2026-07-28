package support

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCopyRecursiveSymlinkReplacesDir reproduces the build bug: a symlink in
// the source must overwrite a pre-existing real directory at the destination
// (e.g. one vite created by dereferencing the symlink), ending up as a symlink.
func TestCopyRecursiveSymlinkReplacesDir(t *testing.T) {
	root := t.TempDir()

	//real target the symlink points at
	target := filepath.Join(root, "uploads_target")
	if err := os.MkdirAll(target, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "file.txt"), []byte("real"), 0666); err != nil {
		t.Fatal(err)
	}

	//source dir containing a symlink -> target
	src := filepath.Join(root, "static")
	if err := os.MkdirAll(src, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(src, "uploads")); err != nil {
		t.Skipf("symlinks not permitted on this host: %v", err)
	}

	//dest dir where "uploads" already exists as a REAL directory (vite's copy)
	dest := filepath.Join(root, "dist")
	if err := os.MkdirAll(filepath.Join(dest, "uploads"), 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "uploads", "stale.txt"), []byte("stale"), 0666); err != nil {
		t.Fatal(err)
	}

	if err := CopyRecursive(src, dest); err != nil {
		t.Fatalf("CopyRecursive: %v", err)
	}

	//dest/uploads must now be a symlink pointing at target
	info, err := os.Lstat(filepath.Join(dest, "uploads"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("dest/uploads is not a symlink (mode %v) — real dir was not replaced", info.Mode())
	}

	got, err := os.Readlink(filepath.Join(dest, "uploads"))
	if err != nil {
		t.Fatal(err)
	}
	if got != target {
		t.Fatalf("symlink points at %q, want %q", got, target)
	}

	//the stale vite file must be gone, the real target file reachable through the link
	if _, err := os.Stat(filepath.Join(dest, "uploads", "stale.txt")); !os.IsNotExist(err) {
		t.Fatalf("stale vite file still present: err=%v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dest, "uploads", "file.txt")); err != nil || string(b) != "real" {
		t.Fatalf("target file not reachable through symlink: b=%q err=%v", b, err)
	}
}

// TestCopyRecursiveSkipSymlinks verifies the pre-vite staging copy: real files
// are copied, symlinks are omitted entirely (so vite can't dereference them).
func TestCopyRecursiveSkipSymlinks(t *testing.T) {
	root := t.TempDir()

	target := filepath.Join(root, "uploads_target")
	if err := os.MkdirAll(target, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "big.bin"), []byte("payload"), 0666); err != nil {
		t.Fatal(err)
	}

	src := filepath.Join(root, "static")
	if err := os.MkdirAll(src, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sprites.svg"), []byte("<svg/>"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(src, "uploads")); err != nil {
		t.Skipf("symlinks not permitted on this host: %v", err)
	}

	dest := filepath.Join(root, "public")
	if err := CopyRecursiveSkipSymlinks(src, dest); err != nil {
		t.Fatalf("CopyRecursiveSkipSymlinks: %v", err)
	}

	//real file copied
	if b, err := os.ReadFile(filepath.Join(dest, "sprites.svg")); err != nil || string(b) != "<svg/>" {
		t.Fatalf("real file not copied: b=%q err=%v", b, err)
	}

	//symlink must NOT exist at all (neither as link nor as dereferenced dir)
	if _, err := os.Lstat(filepath.Join(dest, "uploads")); !os.IsNotExist(err) {
		t.Fatalf("uploads should have been skipped entirely, got err=%v", err)
	}
}
