package nodecraft

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// LoadRuntime locates a release-bundled program or a verified cache. Source
// installs fetch the pinned public program on the first explicit creation only;
// existing project rendering never calls this function.
func LoadRuntime(ctx context.Context) ([]byte, error) {
	if path := os.Getenv("ISOTOPO_NODE_RUNTIME"); path != "" {
		return readRuntime(path)
	}
	if executable, err := os.Executable(); err == nil {
		for _, path := range []string{filepath.Join(filepath.Dir(executable), "node-craft", RuntimeFilename), filepath.Join(filepath.Dir(executable), RuntimeFilename)} {
			if _, err := os.Stat(path); err == nil {
				return readRuntime(path)
			}
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("node appearance cache is unavailable: %w", err)
	}
	path := filepath.Join(cache, "iso-topology", "node-craft", RuntimeSHA256, RuntimeFilename)
	if data, err := readRuntime(path); err == nil {
		return data, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := downloadRuntime(ctx, &http.Client{Timeout: 25 * time.Second}, RuntimeURL)
	if err != nil {
		return nil, fmt.Errorf("node appearance runtime could not be prepared: %w", err)
	}
	// Cache failure does not invalidate a verified program; the current request
	// can still build a model. Atomic rename never exposes a partial download.
	if os.MkdirAll(filepath.Dir(path), 0700) == nil {
		if file, e := os.CreateTemp(filepath.Dir(path), "runtime-*"); e == nil {
			name := file.Name()
			_, writeErr := file.Write(data)
			closeErr := file.Close()
			if writeErr == nil && closeErr == nil {
				_ = os.Rename(name, path)
			}
			_ = os.Remove(name)
		}
	}
	return data, nil
}

func readRuntime(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxRuntimeBytes+1))
	if err != nil {
		return nil, err
	}
	if err = VerifyRuntime(data); err != nil {
		return nil, err
	}
	return data, nil
}
func downloadRuntime(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("runtime download returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxRuntimeBytes+1))
	if err != nil {
		return nil, err
	}
	if err = VerifyRuntime(data); err != nil {
		return nil, err
	}
	return data, nil
}
