package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	wailsupdater "github.com/wailsapp/wails/v3/pkg/updater"
)

// CustomProvider implements wailsupdater.Provider for a third-party HTTP API.
// The API endpoint receives ?version={current} and returns a Release JSON.
type CustomProvider struct {
	APIURL  string
	client  *http.Client
}

func NewCustomProvider(apiURL string) *CustomProvider {
	return &CustomProvider{
		APIURL: apiURL,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (p *CustomProvider) Name() string { return "custom" }

func (p *CustomProvider) Check(ctx context.Context, req wailsupdater.CheckRequest) (*wailsupdater.Release, error) {
	u := fmt.Sprintf("%s?version=%s&platform=%s&arch=%s", p.APIURL, req.CurrentVersion, req.Platform, req.Arch)

	r, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified || resp.StatusCode == http.StatusNoContent {
		return nil, nil // up to date
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}

	var rel wailsupdater.Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if rel.Version == "" {
		return nil, nil
	}
	return &rel, nil
}

func (p *CustomProvider) Download(ctx context.Context, r *wailsupdater.Release, dst io.Writer, onProgress func(written, total int64)) error {
	dlURL := r.Artifact.Filename
	if dlURL == "" {
		return fmt.Errorf("artifact url is empty")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", dlURL, nil)
	if err != nil {
		return err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}

	var written int64
	total := resp.ContentLength
	buf := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			written += int64(n)
			onProgress(written, total)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	return nil
}
