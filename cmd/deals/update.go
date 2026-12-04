package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Where releases (and install.sh) live.
const repo = "maksymiliankarol/deals-cli"

func runUpdate(args []string) error {
	if len(args) > 0 {
		return errors.New("usage: deals update")
	}

	current, ok := parseVersion(currentVersion())
	if !ok {
		return errors.New("this is a development build; only released versions can update")
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	if filepath.Base(exe) != "deals" {
		return fmt.Errorf("can only update a binary named deals, not %s", filepath.Base(exe))
	}

	latest, err := latestVersion()
	if err != nil {
		return err
	}
	if slices.Compare(latest, current) <= 0 {
		fmt.Printf("deals %s is already up to date.\n", currentVersion())
		return nil
	}
	tag := fmt.Sprintf("v%d.%d.%d", latest[0], latest[1], latest[2])
	fmt.Printf("Updating deals %s to %s...\n", currentVersion(), tag)

	script, err := downloadInstaller(tag)
	if err != nil {
		return err
	}
	defer os.Remove(script)

	cmd := exec.Command("sh", script)
	cmd.Env = append(os.Environ(), "DEALS_VERSION="+tag, "DEALS_INSTALL_DIR="+filepath.Dir(exe))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("update failed: %w", err)
	}
	return nil
}

// latestVersion asks GitHub where /releases/latest points. We read the
// redirect instead of following it: .../releases/tag/v0.2.0
func latestVersion() ([]int, error) {
	client := &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get("https://github.com/" + repo + "/releases/latest")
	if err != nil {
		return nil, fmt.Errorf("could not check for updates: %w", err)
	}
	resp.Body.Close()

	tag := path.Base(resp.Header.Get("Location"))
	v, ok := parseVersion(strings.TrimPrefix(tag, "v"))
	if !ok {
		return nil, errors.New("could not determine the latest version")
	}
	return v, nil
}

// downloadInstaller saves the release's install.sh to a temp file.
func downloadInstaller(tag string) (string, error) {
	resp, err := httpClient.Get("https://github.com/" + repo + "/releases/download/" + tag + "/install.sh")
	if err != nil {
		return "", fmt.Errorf("could not download the installer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not download the installer (HTTP %d)", resp.StatusCode)
	}

	f, err := os.CreateTemp("", "deals-install-*.sh")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 1<<20)); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// parseVersion turns "1.2.3" into [1 2 3]. Anything else is rejected:
// dev builds, pre-releases, and junk.
func parseVersion(s string) ([]int, bool) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil, false
	}
	v := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		v[i] = n
	}
	return v, true
}
