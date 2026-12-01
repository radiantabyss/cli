// Package bundle holds what the tauri and desktop releasers share: the updater
// signatures, Windows code signing, zips, and the release/ folder they fill.
package bundle

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/scrypt"
	"golang.org/x/term"

	"github.com/radiantabyss/cli/src/support"
)

// UpdaterKey is an opened updater key: what `tauri signer generate` makes, a
// minisign secret key. Tauri's updater and the RA desktop apps' check the .sig
// files it signs against the matching public key.
type UpdaterKey struct {
	keynum []byte
	key    ed25519.PrivateKey
}

// OpenUpdaterKey opens TAURI_SIGNING_PRIVATE_KEY (the key file's path, ~ allowed,
// or its contents) with TAURI_SIGNING_PRIVATE_KEY_PASSWORD, empty when the key
// has none. nil when no key is set.
func OpenUpdaterKey() (*UpdaterKey, error) {
	source := strings.TrimSpace(os.Getenv("TAURI_SIGNING_PRIVATE_KEY"))
	if source == "" {
		return nil, nil
	}

	encoded := source
	if path := support.ExpandHome(source); support.FileExists(path) {
		encoded = strings.TrimSpace(support.FileGetContents(path))
	}

	//the key file is base64 of minisign's two lines: a comment and the base64 key
	text, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !bytes.HasPrefix(text, []byte("untrusted comment:")) {
		return nil, errors.New("TAURI_SIGNING_PRIVATE_KEY isn't a key `tauri signer generate` made, or the file isn't there.")
	}

	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	if len(lines) < 2 {
		return nil, errors.New("TAURI_SIGNING_PRIVATE_KEY is missing its key line.")
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil || len(raw) != 158 {
		return nil, errors.New("TAURI_SIGNING_PRIVATE_KEY's key line can't be read.")
	}

	//minisign leaves a key made without a password as it is, but older versions (the
	//Tauri CLI's) encrypt it with the empty password
	password := os.Getenv("TAURI_SIGNING_PRIVATE_KEY_PASSWORD")
	if password == "" {
		if key := openUpdaterKey(raw, "", false); key != nil {
			return key, nil
		}
	}

	if key := openUpdaterKey(raw, password, true); key != nil {
		return key, nil
	}

	//as `cargo xtask` did: asked for, hidden, and kept only while ra runs (tauri build
	//reads it from there)
	if password != "" || !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, errors.New("The updater key's password is wrong, or missing: set TAURI_SIGNING_PRIVATE_KEY_PASSWORD.")
	}

	fmt.Print("Updater key password: ")
	typed, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return nil, err
	}

	key := openUpdaterKey(raw, string(typed), true)
	if key == nil {
		return nil, errors.New("That's not the updater key's password.")
	}

	_ = os.Setenv("TAURI_SIGNING_PRIVATE_KEY_PASSWORD", string(typed))
	return key, nil
}

// openUpdaterKey decrypts minisign's secret key with the password (when it's
// encrypted), nil when the checksum shows it's the wrong one. The key: sig_alg(2) kdf_alg(2) chk_alg(2)
// salt(32) opslimit(8) memlimit(8), then encrypted: keynum(8) key(64) checksum(32).
func openUpdaterKey(raw []byte, password string, encrypted bool) *UpdaterKey {
	sigAlg, salt := raw[0:2], raw[6:38]
	opslimit := binary.LittleEndian.Uint64(raw[38:46])
	memlimit := binary.LittleEndian.Uint64(raw[46:54])
	secret := append([]byte{}, raw[54:]...)

	if encrypted {
		n, r, p := minisignScryptParams(opslimit, memlimit)

		stream, err := scrypt.Key([]byte(password), salt, n, r, p, len(secret))
		if err != nil {
			return nil
		}

		for i := range secret {
			secret[i] ^= stream[i]
		}
	}

	keynum, key, checksum := secret[0:8], secret[8:72], secret[72:104]

	hash, _ := blake2b.New(32, nil)
	hash.Write(sigAlg)
	hash.Write(keynum)
	hash.Write(key)
	if !bytes.Equal(hash.Sum(nil), checksum) {
		return nil
	}

	return &UpdaterKey{keynum: keynum, key: ed25519.PrivateKey(key)}
}

// minisignScryptParams turns minisign's opslimit and memlimit into scrypt's N, r
// and p, as libsodium (and the minisign crate) pick them.
func minisignScryptParams(opslimit, memlimit uint64) (int, int, int) {
	if opslimit < 32768 {
		opslimit = 32768
	}

	r := uint64(8)
	maxn := memlimit / (r * 128)
	if opslimit < memlimit/32 {
		maxn = opslimit / (r * 4)
	}

	nLog2 := uint(1)
	for nLog2 < 63 && uint64(1)<<nLog2 <= maxn/2 {
		nLog2++
	}

	p := uint64(1)
	if opslimit >= memlimit/32 {
		maxrp := (opslimit / 4) / (uint64(1) << nLog2)
		if maxrp > 0x3fffffff {
			maxrp = 0x3fffffff
		}
		p = maxrp / r
	}

	return 1 << nLog2, int(r), int(p)
}

// Sign writes {file}.sig as `tauri signer sign` does: a prehashed minisign
// signature, its text base64 encoded.
func (k *UpdaterKey) Sign(file string) (string, error) {
	in, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer in.Close()

	hash, _ := blake2b.New512(nil)
	if _, err := io.Copy(hash, in); err != nil {
		return "", err
	}

	signature := ed25519.Sign(k.key, hash.Sum(nil))
	trusted := fmt.Sprintf("timestamp:%d\tfile:%s", time.Now().Unix(), filepath.Base(file))
	global := ed25519.Sign(k.key, append(append([]byte{}, signature...), trusted...))

	line := append(append([]byte("ED"), k.keynum...), signature...)
	text := "untrusted comment: signature from tauri secret key\n" +
		base64.StdEncoding.EncodeToString(line) + "\n" +
		"trusted comment: " + trusted + "\n" +
		base64.StdEncoding.EncodeToString(global) + "\n"

	sig := file + ".sig"
	if err := os.WriteFile(sig, []byte(base64.StdEncoding.EncodeToString([]byte(text))), 0644); err != nil {
		return "", err
	}

	return sig, nil
}
