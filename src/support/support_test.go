package support

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// TestCollectRemoveCreateSymlinks verifies the pre/post-vite symlink dance:
// symlinks are collected and stripped from static (so vite can't dereference
// them), then recreated verbatim in the build output.
func TestCollectRemoveCreateSymlinks(t *testing.T) {
	root := t.TempDir()
	cwd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)

	target := filepath.Join(root, "uploads_target")
	if err := os.MkdirAll(target, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "big.bin"), []byte("payload"), 0666); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll("static/nested", 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("static/sprites.svg", []byte("<svg/>"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "static", "uploads")); err != nil {
		t.Skipf("symlinks not permitted on this host: %v", err)
	}
	//a nested symlink to prove relative paths are preserved
	if err := os.Symlink(target, filepath.Join(root, "static", "nested", "link")); err != nil {
		t.Fatal(err)
	}

	//collect + remove: static loses its symlinks, keeps real files
	links := CollectSymlinks("static")
	if len(links) != 2 {
		t.Fatalf("expected 2 symlinks, got %d: %+v", len(links), links)
	}
	RemoveSymlinks("static", links)
	if _, err := os.Lstat("static/uploads"); !os.IsNotExist(err) {
		t.Fatalf("static/uploads should be stripped, err=%v", err)
	}
	if _, err := os.Lstat("static/nested/link"); !os.IsNotExist(err) {
		t.Fatalf("static/nested/link should be stripped, err=%v", err)
	}
	if b, err := os.ReadFile("static/sprites.svg"); err != nil || string(b) != "<svg/>" {
		t.Fatalf("real file must survive stripping: b=%q err=%v", b, err)
	}

	//recreate in a fresh build output; a stale real dir must be replaced by a link
	if err := os.MkdirAll("dist/uploads", 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("dist/uploads/stale.txt", []byte("stale"), 0666); err != nil {
		t.Fatal(err)
	}
	CreateSymlinks("dist", links)

	for _, rel := range []string{"uploads", "nested/link"} {
		info, err := os.Lstat(filepath.Join("dist", rel))
		if err != nil {
			t.Fatalf("dist/%s missing: %v", rel, err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("dist/%s is not a symlink (mode %v)", rel, info.Mode())
		}
		if got, _ := os.Readlink(filepath.Join("dist", rel)); got != target {
			t.Fatalf("dist/%s points at %q, want %q", rel, got, target)
		}
	}

	//the stale real dir/file must be gone, real target reachable through the link
	if _, err := os.Stat("dist/uploads/stale.txt"); !os.IsNotExist(err) {
		t.Fatalf("stale file still present: err=%v", err)
	}
	if b, err := os.ReadFile("dist/uploads/big.bin"); err != nil || string(b) != "payload" {
		t.Fatalf("target not reachable through recreated link: b=%q err=%v", b, err)
	}
}

// TestCollectRemoveCreateJunctions covers windows junctions (mklink /J): Go
// reports them as ModeIrregular, not ModeSymlink, so they need their own
// detection, and must come back as junctions (os.Symlink needs privilege).
func TestCollectRemoveCreateJunctions(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions are windows-only")
	}

	root := t.TempDir()
	cwd, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)

	target := filepath.Join(root, "uploads_target")
	if err := os.MkdirAll(target, 0777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "big.bin"), []byte("payload"), 0666); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("public", 0777); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("cmd", "/C", "mklink", "/J", filepath.Join(root, "public", "uploads"), target).Run(); err != nil {
		t.Fatalf("mklink /J failed: %v", err)
	}

	links := CollectSymlinks("public")
	if len(links) != 1 || !links[0].Junction {
		t.Fatalf("expected 1 junction, got %+v", links)
	}

	RemoveSymlinks("public", links)
	if _, err := os.Lstat("public/uploads"); !os.IsNotExist(err) {
		t.Fatalf("public/uploads should be stripped, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "big.bin")); err != nil {
		t.Fatalf("junction target must survive stripping: %v", err)
	}

	CreateSymlinks("public", links)
	if got, err := os.Readlink("public/uploads"); err != nil || got != target {
		t.Fatalf("public/uploads not restored as junction: got=%q err=%v", got, err)
	}
	if b, err := os.ReadFile("public/uploads/big.bin"); err != nil || string(b) != "payload" {
		t.Fatalf("target not reachable through restored junction: b=%q err=%v", b, err)
	}
}
