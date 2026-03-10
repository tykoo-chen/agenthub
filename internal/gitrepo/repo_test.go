package gitrepo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsValidHash(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"abc123", true},
		{"abcd1234", true},
		{"172101b7e4d7e2204d42789794f4d27c6e2007db", true},
		{"abc", false},     // too short
		{"xyz123", false},  // invalid hex
		{"ABC123", false},  // uppercase not allowed
		{"", false},
	}

	for _, tt := range tests {
		got := IsValidHash(tt.input)
		if got != tt.want {
			t.Errorf("IsValidHash(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestInit(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "agenthub-repo-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	repoPath := filepath.Join(tmpDir, "test.git")
	repo, err := Init(repoPath)
	if err != nil {
		t.Fatalf("Init() error: %v", err)
	}

	// Check that the repo was created
	if _, err := os.Stat(filepath.Join(repo.Path, "HEAD")); err != nil {
		t.Errorf("HEAD file not found: %v", err)
	}

	// Init again should succeed (repo already exists)
	repo2, err := Init(repoPath)
	if err != nil {
		t.Fatalf("Init() on existing repo error: %v", err)
	}
	if repo2.Path != repo.Path {
		t.Errorf("repo2.Path = %q, want %q", repo2.Path, repo.Path)
	}
}

func TestCommitExists(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "agenthub-repo-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	repo, err := Init(filepath.Join(tmpDir, "test.git"))
	if err != nil {
		t.Fatal(err)
	}

	// Non-existent commit
	if repo.CommitExists("0000000000000000000000000000000000000000") {
		t.Error("CommitExists() should return false for non-existent commit")
	}
}
