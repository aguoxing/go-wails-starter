// Package updater provides auto-update support: checking a third-party API for
// new releases, downloading update packages, and coordinating with the external
// updater.exe binary to perform the actual file replacement.
package updater

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// UpdateInfo describes a release returned by the update API.
type UpdateInfo struct {
	HasUpdate    bool   `json:"has_update"`
	VersionCode  int    `json:"version_code"`
	Version      string `json:"version"`
	URL          string `json:"url"`          // download URL for the update .zip
	Checksum     string `json:"checksum"`     // "sha256:hex-encoded-hash"
	ReleaseNotes string `json:"release_notes"`
	Size         int64  `json:"size"`
	Force        bool   `json:"force"`
}

// Check queries the third-party update API for a newer version.
// apiURL is the endpoint (e.g. "https://api.example.com/update").
// currentVersionCode is the integer version code of the running build.
func Check(apiURL string, currentVersionCode int) (*UpdateInfo, error) {
	if apiURL == "" {
		return nil, fmt.Errorf("update API URL not configured")
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	q := req.URL.Query()
	q.Set("version_code", fmt.Sprintf("%d", currentVersionCode))
	req.URL.RawQuery = q.Encode()

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}

	var info UpdateInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &info, nil
}

// Apply downloads the update package, verifies its checksum, extracts it to a
// temporary directory, then launches updater.exe and exits the current process.
//
// On success this function never returns — it calls os.Exit(0).
// On error it returns the error and the app continues running.
func Apply(info *UpdateInfo) error {
	if !info.HasUpdate {
		return fmt.Errorf("no update available")
	}

	// 1. Create a working directory under the system temp directory.
	workDir, err := os.MkdirTemp("", "gows-update-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(workDir)

	// 2. Download the update zip.
	zipPath := filepath.Join(workDir, "update.zip")
	if err := downloadFile(info.URL, zipPath, info.Size); err != nil {
		return fmt.Errorf("download: %w", err)
	}

	// 3. Verify checksum if provided.
	if info.Checksum != "" {
		if err := verifyChecksum(zipPath, info.Checksum); err != nil {
			return fmt.Errorf("checksum: %w", err)
		}
	}

	// 4. Extract zip.
	extractDir := filepath.Join(workDir, "extracted")
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return fmt.Errorf("create extract dir: %w", err)
	}
	if err := unzip(zipPath, extractDir); err != nil {
		return fmt.Errorf("extract: %w", err)
	}

	// 5. Determine the source directory for updater.exe.
	//    If the zip wraps everything in a single top-level directory, unwrap it.
	sourceDir := extractDir
	entries, _ := os.ReadDir(extractDir)
	if len(entries) == 1 && entries[0].IsDir() {
		sourceDir = filepath.Join(extractDir, entries[0].Name())
	}

	// 6. Locate updater.exe next to the current executable.
	updaterPath := filepath.Join(exeDirectory(), "updater.exe")
	if _, err := os.Stat(updaterPath); os.IsNotExist(err) {
		return fmt.Errorf("updater.exe not found at %s", updaterPath)
	}

	// 7. Launch updater.exe and exit.
	cmd := exec.Command(updaterPath,
		"--source", sourceDir,
		"--target", exeDirectory(),
		"--exe", filepath.Base(os.Args[0]),
		"--pid", fmt.Sprintf("%d", os.Getpid()),
	)
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start updater: %w", err)
	}

	// 8. Give a moment for the updater to start, then exit.
	time.Sleep(500 * time.Millisecond)
	os.Exit(0)
	return nil // unreachable
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// downloadFile downloads url to destPath with a 5-minute timeout.
// If expectedSize > 0 it is used for a quick content-length sanity check.
func downloadFile(url, destPath string, expectedSize int64) error {
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	if expectedSize > 0 && written != expectedSize {
		return fmt.Errorf("size mismatch: expected %d, got %d", expectedSize, written)
	}
	return nil
}

// verifyChecksum checks that the file at path matches the expected checksum.
// The checksum format is "sha256:<hex-encoded-hash>".
func verifyChecksum(path, checksum string) error {
	const prefix = "sha256:"
	if !strings.HasPrefix(checksum, prefix) {
		return fmt.Errorf("unsupported checksum format (expected sha256:...)")
	}
	expected := checksum[len(prefix):]

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))

	if !strings.EqualFold(got, expected) {
		return fmt.Errorf("checksum mismatch: got %s, expected %s", got, expected)
	}
	return nil
}

// unzip extracts the zip archive at src to dest.
func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(dest, f.Name)

		// Zip slip protection.
		if !strings.HasPrefix(filepath.Clean(fpath), filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("invalid zip entry: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, f.Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0o755); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		out, err := os.OpenFile(fpath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}

		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// exeDirectory returns the directory containing the current executable.
func exeDirectory() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
