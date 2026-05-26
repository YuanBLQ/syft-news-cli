package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	PackageName             = "@orionarm/syft-cli"
	defaultLatestVersionURL = "https://registry.npmjs.org/@orionarm%2Fsyft-cli/latest"
)

type latestResponse struct {
	Version string `json:"version"`
}

type Checker struct {
	LatestVersionURL string
	HTTPClient       *http.Client
}

func NewChecker() *Checker {
	latestURL := strings.TrimSpace(os.Getenv("SYFT_UPDATE_LATEST_URL"))
	if latestURL == "" {
		latestURL = defaultLatestVersionURL
	}
	return &Checker{
		LatestVersionURL: latestURL,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Checker) LatestVersion(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.LatestVersionURL, nil)
	if err != nil {
		return "", fmt.Errorf("build latest version request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request latest version: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("request latest version: http %d", resp.StatusCode)
	}

	var payload latestResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode latest version response: %w", err)
	}
	version := strings.TrimSpace(payload.Version)
	if version == "" {
		return "", fmt.Errorf("empty latest version")
	}
	return version, nil
}

func IsNewerVersion(latest, current string) bool {
	return compareVersion(latest, current) > 0
}

func compareVersion(a, b string) int {
	aParts := versionParts(a)
	bParts := versionParts(b)
	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}
	for i := 0; i < maxLen; i++ {
		aPart := 0
		bPart := 0
		if i < len(aParts) {
			aPart = aParts[i]
		}
		if i < len(bParts) {
			bPart = bParts[i]
		}
		if aPart > bPart {
			return 1
		}
		if aPart < bPart {
			return -1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		v = v[:idx]
	}
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	if v == "" {
		return []int{0}
	}
	parts := strings.Split(v, ".")
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			result = append(result, 0)
			continue
		}
		result = append(result, n)
	}
	return result
}
