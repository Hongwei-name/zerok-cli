package updater

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNeedsUpdate(t *testing.T) {
	testCases := []struct {
		label           string
		currentVersion  string
		latestVersion   string
		expectedUpdated bool
	}{
		{label: "development build", currentVersion: "dev", latestVersion: "v0.1.0", expectedUpdated: true},
		{label: "same release", currentVersion: "v0.1.0", latestVersion: "v0.1.0", expectedUpdated: false},
		{label: "release without prefix", currentVersion: "0.1.0", latestVersion: "v0.1.0", expectedUpdated: false},
		{label: "newer patch", currentVersion: "v0.1.0", latestVersion: "v0.1.1", expectedUpdated: true},
		{label: "newer minor", currentVersion: "v0.1.9", latestVersion: "v0.2.0", expectedUpdated: true},
		{label: "current is newer", currentVersion: "v0.2.0", latestVersion: "v0.1.9", expectedUpdated: false},
		{
			label:           "current prerelease is newer",
			currentVersion:  "v0.2.0-beta.1",
			latestVersion:   "v0.1.9",
			expectedUpdated: false,
		},
		{
			label:           "newer prerelease",
			currentVersion:  "v0.2.0-beta.1",
			latestVersion:   "v0.2.0-beta.2",
			expectedUpdated: true,
		},
		{label: "invalid latest", currentVersion: "v0.1.0", latestVersion: "latest", expectedUpdated: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.label, func(t *testing.T) {
			actual := needsUpdate(testCase.currentVersion, testCase.latestVersion)
			if actual != testCase.expectedUpdated {
				t.Errorf("needsUpdate(%q, %q) = %t, want %t",
					testCase.currentVersion,
					testCase.latestVersion,
					actual,
					testCase.expectedUpdated,
				)
			}
		})
	}
}

func TestBinaryAssetName(t *testing.T) {
	testCases := []struct {
		goos      string
		goarch    string
		expected  string
		expectErr bool
	}{
		{goos: "windows", goarch: "amd64", expected: "zerok_windows_amd64.exe"},
		{goos: "windows", goarch: "386", expected: "zerok_windows_386.exe"},
		{goos: "linux", goarch: "arm64", expected: "zerok_linux_arm64"},
		{goos: "darwin", goarch: "arm64", expected: "zerok_darwin_arm64"},
		{goos: "../windows", goarch: "amd64", expectErr: true},
		{goos: "linux", goarch: "AMD64", expectErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.goos+"_"+testCase.goarch, func(t *testing.T) {
			actual, err := binaryAssetName(testCase.goos, testCase.goarch)
			if testCase.expectErr {
				if err == nil {
					t.Fatalf("binaryAssetName(%q, %q) accepted invalid platform", testCase.goos, testCase.goarch)
				}
				return
			}
			if err != nil {
				t.Fatalf("binaryAssetName(%q, %q) error = %v", testCase.goos, testCase.goarch, err)
			}
			if actual != testCase.expected {
				t.Errorf("binaryAssetName(%q, %q) = %q, want %q",
					testCase.goos,
					testCase.goarch,
					actual,
					testCase.expected,
				)
			}
		})
	}
}

func TestChecksumFor(t *testing.T) {
	assetName := "zerok_windows_amd64.exe"
	payload := []byte("checksum input for the target release asset")
	digest := sha256.Sum256(payload)
	checksumContent := fmt.Sprintf("%x  %s\n%s  checksums.txt\n", digest, assetName, strings.Repeat("a", 64))
	actual, err := checksumFor([]byte(checksumContent), assetName)
	if err != nil {
		t.Fatalf("checksumFor() error = %v", err)
	}
	expected := fmt.Sprintf("%x", digest)
	if actual != expected {
		t.Errorf("checksumFor() = %q, want %q", actual, expected)
	}
	if _, err := checksumFor([]byte("not-a-checksum\n"), assetName); err == nil {
		t.Error("checksumFor() accepted a malformed checksum line")
	}
	if _, err := checksumFor([]byte(checksumContent), "missing-asset"); err == nil {
		t.Error("checksumFor() accepted content without the requested asset")
	}
}

func TestNormalizeAPIBaseURL(t *testing.T) {
	validCases := []struct {
		input    string
		expected string
	}{
		{input: "", expected: defaultAPIBaseURL},
		{input: "https://api.github.com/", expected: "https://api.github.com"},
		{input: "https://github.enterprise.example/api/v3/", expected: "https://github.enterprise.example/api/v3"},
	}
	for _, testCase := range validCases {
		actual, err := normalizeAPIBaseURL(testCase.input)
		if err != nil {
			t.Fatalf("normalizeAPIBaseURL(%q) error = %v", testCase.input, err)
		}
		if actual != testCase.expected {
			t.Errorf("normalizeAPIBaseURL(%q) = %q, want %q", testCase.input, actual, testCase.expected)
		}
	}
	invalidValues := []string{
		"http://api.github.com",
		"https://user@api.github.com",
		"https://api.github.com?query=value",
		"https://api.github.com/#fragment",
	}
	for _, invalidValue := range invalidValues {
		if _, err := normalizeAPIBaseURL(invalidValue); err == nil {
			t.Errorf("normalizeAPIBaseURL(%q) accepted an unsafe API base URL", invalidValue)
		}
	}
}

func TestReplaceExecutable(t *testing.T) {
	directory := t.TempDir()
	targetPath := filepath.Join(directory, "zerok-test.exe")
	candidatePath := filepath.Join(directory, "candidate.exe")
	if err := os.WriteFile(targetPath, []byte("old executable"), 0o755); err != nil {
		t.Fatalf("write target executable: %v", err)
	}
	if err := os.WriteFile(candidatePath, []byte("new executable"), 0o755); err != nil {
		t.Fatalf("write candidate executable: %v", err)
	}
	backupPath, err := replaceExecutable(targetPath, candidatePath)
	if err != nil {
		t.Fatalf("replaceExecutable() error = %v", err)
	}
	if backupPath != "" {
		t.Errorf("replaceExecutable() left backup %q for a non-running target", backupPath)
	}
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read replaced executable: %v", err)
	}
	if string(content) != "new executable" {
		t.Errorf("replaced content = %q, want %q", content, "new executable")
	}
	if _, err := os.Stat(candidatePath); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("candidate path still exists or returned unexpected error: %v", err)
	}
}
