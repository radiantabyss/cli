// Package support mirrors src/helpers.php — cwd-relative filesystem helpers,
// string helpers and shell execution.
package support

import (
	"crypto/rand"
	"encoding/json"
	"io/fs"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

// Cwd returns the current working directory (like getcwd()).
func Cwd() string {
	cwd, _ := os.Getwd()
	return cwd
}

// resolve mirrors the getcwd() prefixing the PHP helpers do: relative paths
// are resolved against the current working directory, absolute paths are kept.
func resolve(path string) string {
	if path == "" {
		return Cwd()
	}

	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(Cwd(), path)
}

// FileGetContents mirrors abs_file_get_contents(); returns "" when unreadable.
func FileGetContents(file string) string {
	b, err := os.ReadFile(resolve(file))
	if err != nil {
		return ""
	}

	return string(b)
}

// FilePutContents mirrors abs_file_put_contents().
func FilePutContents(file, contents string) error {
	return os.WriteFile(resolve(file), []byte(contents), 0666)
}

// FileExists mirrors abs_file_exists().
func FileExists(file string) bool {
	_, err := os.Lstat(resolve(file))
	return err == nil
}

// Rename mirrors abs_rename().
func Rename(source, destination string) error {
	return os.Rename(resolve(source), resolve(destination))
}

// EnsureDir mirrors ensure_dir() — single-level mkdir, errors suppressed.
func EnsureDir(dir string) {
	_ = os.Mkdir(resolve(dir), 0777)
}

// Unlink mirrors abs_unlink() — errors suppressed.
func Unlink(file string) {
	_ = os.Remove(resolve(file))
}

// DeleteRecursive mirrors delete_recursive(). Like the PHP version it only
// acts on directories — calling it on a plain file is a no-op.
func DeleteRecursive(directory string) {
	path := resolve(directory)

	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return
	}

	_ = os.RemoveAll(path)
}

// EmptyDirRecursive mirrors empty_dir_recursive() — deletes a directory's
// contents but keeps the top-level directory itself.
func EmptyDirRecursive(directory string) {
	path := resolve(directory)

	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}

	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(path, entry.Name()))
	}
}

// CopyRecursive mirrors copy_recursive() — copies files, directories and
// symlinks. An empty dest copies into the current working directory.
func CopyRecursive(source, dest string) error {
	return copyRecursive(resolve(source), resolve(dest), false)
}

// CopyRecursiveSkipSymlinks copies like CopyRecursive but leaves symlinks out
// entirely. Used to stage static/ into public/ before `vite build`, so vite
// never dereferences a symlinked asset dir (e.g. uploads) into a real folder.
// The symlinks are recreated straight into dist/ afterwards by CopyRecursive.
func CopyRecursiveSkipSymlinks(source, dest string) error {
	return copyRecursive(resolve(source), resolve(dest), true)
}

func copyRecursive(source, dest string, skipSymlinks bool) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}

	//check for symlinks
	if info.Mode()&os.ModeSymlink != 0 {
		if skipSymlinks {
			return nil
		}

		target, err := os.Readlink(source)
		if err != nil {
			return err
		}

		if destTarget, err := os.Readlink(dest); err == nil && destTarget == target {
			return nil
		}

		//RemoveAll (not Remove) so a symlink can replace an existing real
		//directory at dest — e.g. one that `vite build` created by
		//dereferencing this symlink when it copied public/ into dist/.
		//RemoveAll on a symlink removes only the link, never the target.
		_ = os.RemoveAll(dest)
		return os.Symlink(target, dest)
	}

	//simple copy for a file
	if !info.IsDir() {
		b, err := os.ReadFile(source)
		if err != nil {
			return err
		}

		return os.WriteFile(dest, b, 0666)
	}

	//make destination directory
	if _, err := os.Stat(dest); err != nil {
		if err := os.MkdirAll(dest, 0777); err != nil {
			return err
		}
	}

	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if err := copyRecursive(filepath.Join(source, entry.Name()), filepath.Join(dest, entry.Name()), skipSymlinks); err != nil {
			return err
		}
	}

	return nil
}

// GetFilesRecursive mirrors get_files_recursive() — returns absolute paths of
// all files below a directory, walked in name order.
func GetFilesRecursive(directory string) []string {
	root := resolve(directory)
	var files []string

	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if !d.IsDir() {
			files = append(files, path)
		}

		return nil
	})

	return files
}

// SnakeCase mirrors snake_case().
func SnakeCase(str string) string {
	runes := []rune(str)
	if len(runes) > 0 {
		runes[0] = unicode.ToLower(runes[0])
	}

	var b strings.Builder
	for i, c := range runes {
		if unicode.IsUpper(c) {
			prevBoundary := i > 0 && !unicode.IsUpper(runes[i-1])
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])

			if i > 0 && (prevBoundary || nextLower) {
				b.WriteByte('_')
			}

			b.WriteRune(unicode.ToLower(c))
		} else {
			b.WriteRune(c)
		}
	}

	return b.String()
}

// PascalCase mirrors pascal_case().
func PascalCase(str string) string {
	str = strings.NewReplacer("-", " ", "_", " ", ":", " ").Replace(str)

	parts := strings.Split(str, " ")
	for i, part := range parts {
		if part == "" {
			continue
		}

		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}

	return strings.Join(parts, "")
}

// Plural mirrors plural().
func Plural(str string) string {
	if strings.HasSuffix(str, "y") {
		return strings.TrimSuffix(str, "y") + "ies"
	}

	if strings.HasSuffix(str, "s") {
		return str + "es"
	}

	return str + "s"
}

// RandomString mirrors random_string().
func RandomString(length int) string {
	characters := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	var b strings.Builder
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(characters))))
		b.WriteByte(characters[n.Int64()])
	}

	return b.String()
}

// ShellExec mirrors shell_exec() — runs a command through the shell and
// returns its stdout. Stderr passes through to the terminal.
func ShellExec(command string) string {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	out, _ := cmd.Output()
	return string(out)
}

// DecodeJSON mirrors decode_json() for JSON objects; returns nil on failure.
func DecodeJSON(str string) map[string]any {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(str), &decoded); err != nil {
		return nil
	}

	return decoded
}
