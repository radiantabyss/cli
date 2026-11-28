package commands

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/radiantabyss/cli/src/console"
)

const updateRepo = "radiantabyss/cli"

// updateAPI is a var so a test build can point it elsewhere (-ldflags -X)
var updateAPI = "https://api.github.com"

type updateRelease struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// UpdateCommand replaces the running binary with the latest GitHub release.
// Releases carry one asset per platform, named ra-<os>-<arch>[.exe], plus a
// checksums.txt (sha256) that the download is verified against.
func UpdateCommand(options *Options) error {
	release, err := updateLatestRelease()
	if err != nil {
		return err
	}

	latest := strings.TrimPrefix(release.Tag, "v")
	if !updateIsNewer(latest, Version) {
		console.Log("Already up to date (" + Version + ").")
		return nil
	}

	asset := updateAssetName()
	assetURL := ""
	checksumsURL := ""
	for _, a := range release.Assets {
		if a.Name == asset {
			assetURL = a.URL
		}

		if a.Name == "checksums.txt" {
			checksumsURL = a.URL
		}
	}

	if assetURL == "" {
		return errors.New("Release " + release.Tag + " has no build for this platform (" + asset + ").")
	}

	if checksumsURL == "" {
		return errors.New("Release " + release.Tag + " has no checksums.txt.")
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}

	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	console.Log("Updating " + Version + " -> " + latest + " ...")

	//download next to the binary so the final rename stays on one volume
	newFile := exe + ".new"
	sum, err := updateDownload(assetURL, newFile)
	if err != nil {
		_ = os.Remove(newFile)
		return err
	}

	if err := updateVerify(checksumsURL, asset, sum); err != nil {
		_ = os.Remove(newFile)
		return err
	}

	if err := updateReplace(exe, newFile); err != nil {
		_ = os.Remove(newFile)
		return err
	}

	console.Log("Updated to "+latest+".", "green")

	return nil
}

// CleanupOldBinary removes the previous binary left behind by an update. On
// Windows a running exe can be renamed but not deleted, so it's removed on the
// next run.
func CleanupOldBinary() {
	exe, err := os.Executable()
	if err != nil {
		return
	}

	_ = os.Remove(exe + ".old")
}

func updateAssetName() string {
	name := "ra-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	return name
}

func updateLatestRelease() (*updateRelease, error) {
	req, _ := http.NewRequest("GET", updateAPI+"/repos/"+updateRepo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ra-cli")

	client := &http.Client{Timeout: 15 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, errors.New("No releases found for " + updateRepo + ".")
	}

	if res.StatusCode != http.StatusOK {
		return nil, errors.New("GitHub returned " + res.Status + ".")
	}

	release := &updateRelease{}
	if err := json.NewDecoder(res.Body).Decode(release); err != nil {
		return nil, err
	}

	return release, nil
}

// updateDownload saves url to file and returns the sha256 of what was written.
func updateDownload(url, file string) (string, error) {
	client := &http.Client{Timeout: 5 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", errors.New("Download failed: " + res.Status + ".")
	}

	out, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return "", updatePermissionHint(err)
	}

	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, hash), res.Body)
	closeErr := out.Close()
	if err != nil {
		return "", err
	}

	if closeErr != nil {
		return "", closeErr
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// updateVerify checks the download's sha256 against the release's checksums.txt
// ("<sha256>  <asset name>" per line).
func updateVerify(checksumsURL, asset, sum string) error {
	client := &http.Client{Timeout: 15 * time.Second}
	res, err := client.Get(checksumsURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			if strings.EqualFold(fields[0], sum) {
				return nil
			}

			return errors.New("Checksum mismatch, the download was not applied.")
		}
	}

	return errors.New("No checksum for " + asset + " in checksums.txt.")
}

// updateReplace swaps newFile in for exe. The running exe is moved aside first
// (Windows allows renaming a running binary, not overwriting it) and put back
// if the swap fails.
func updateReplace(exe, newFile string) error {
	old := exe + ".old"
	_ = os.Remove(old)

	if err := os.Rename(exe, old); err != nil {
		return updatePermissionHint(err)
	}

	if err := os.Rename(newFile, exe); err != nil {
		_ = os.Rename(old, exe)
		return err
	}

	//unix can delete a running binary right away; on windows this fails and
	//CleanupOldBinary does it on the next run
	_ = os.Remove(old)

	return nil
}

func updatePermissionHint(err error) error {
	if os.IsPermission(err) {
		return errors.New(err.Error() + "\nCan't write to the install folder. Run the update with elevated rights (sudo / administrator).")
	}

	return err
}

// updateIsNewer reports whether version a is newer than b (dotted numbers).
func updateIsNewer(a, b string) bool {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")

	for i := 0; i < len(pa) || i < len(pb); i++ {
		na, nb := 0, 0
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}

		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}

		if na != nb {
			return na > nb
		}
	}

	return false
}
