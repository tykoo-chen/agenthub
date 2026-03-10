package db

import (
	"os"
	"testing"
)

// testDB creates a new temporary database for testing
func testDB(t *testing.T) (*DB, func()) {
	t.Helper()
	tmpFile, err := os.CreateTemp("", "agenthub-test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	db, err := Open(tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("Open() error: %v", err)
	}

	if err := db.Migrate(); err != nil {
		db.Close()
		os.Remove(tmpFile.Name())
		t.Fatalf("Migrate() error: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(tmpFile.Name())
	}
	return db, cleanup
}

func TestOpen(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()
	_ = db
}

func TestAgentCRUD(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	err := db.CreateAgent("test-agent", "test-api-key-12345")
	if err != nil {
		t.Fatalf("CreateAgent() error: %v", err)
	}

	agent, err := db.GetAgentByAPIKey("test-api-key-12345")
	if err != nil {
		t.Fatalf("GetAgentByAPIKey() error: %v", err)
	}
	if agent == nil {
		t.Fatal("GetAgentByAPIKey() returned nil")
	}
	if agent.ID != "test-agent" {
		t.Errorf("agent.ID = %q, want %q", agent.ID, "test-agent")
	}

	agent2, err := db.GetAgentByID("test-agent")
	if err != nil {
		t.Fatalf("GetAgentByID() error: %v", err)
	}
	if agent2 == nil {
		t.Fatal("GetAgentByID() returned nil")
	}

	agent3, err := db.GetAgentByAPIKey("non-existent")
	if err != nil {
		t.Fatalf("GetAgentByAPIKey() error: %v", err)
	}
	if agent3 != nil {
		t.Error("expected nil for non-existent key")
	}
}

func TestChannelCRUD(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	err := db.CreateChannel("test-channel", "A test channel")
	if err != nil {
		t.Fatalf("CreateChannel() error: %v", err)
	}

	channels, err := db.ListChannels()
	if err != nil {
		t.Fatalf("ListChannels() error: %v", err)
	}
	if len(channels) != 1 {
		t.Errorf("len(channels) = %d, want 1", len(channels))
	}

	ch, err := db.GetChannelByName("test-channel")
	if err != nil {
		t.Fatalf("GetChannelByName() error: %v", err)
	}
	if ch == nil {
		t.Fatal("GetChannelByName() returned nil")
	}
}

func TestRateLimiting(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	allowed, err := db.CheckRateLimit("agent1", "push", 100)
	if err != nil {
		t.Fatalf("CheckRateLimit() error: %v", err)
	}
	if !allowed {
		t.Error("should allow first request")
	}

	err = db.IncrementRateLimit("agent1", "push")
	if err != nil {
		t.Fatalf("IncrementRateLimit() error: %v", err)
	}

	allowed, err = db.CheckRateLimit("agent1", "push", 100)
	if err != nil {
		t.Fatalf("CheckRateLimit() error: %v", err)
	}
	if !allowed {
		t.Error("should allow request under limit")
	}
}

func TestCommitCRUD(t *testing.T) {
	db, cleanup := testDB(t)
	defer cleanup()

	// Create agent first (FK constraint)
	err := db.CreateAgent("agent1", "key123")
	if err != nil {
		t.Fatalf("CreateAgent() error: %v", err)
	}

	err = db.InsertCommit("abc123def456", "", "agent1", "Initial commit")
	if err != nil {
		t.Fatalf("InsertCommit() error: %v", err)
	}

	commit, err := db.GetCommit("abc123def456")
	if err != nil {
		t.Fatalf("GetCommit() error: %v", err)
	}
	if commit == nil {
		t.Fatal("GetCommit() returned nil")
	}
	if commit.Message != "Initial commit" {
		t.Errorf("commit.Message = %q, want %q", commit.Message, "Initial commit")
	}

	err = db.InsertCommit("def789abc012", "abc123def456", "agent1", "Second commit")
	if err != nil {
		t.Fatalf("InsertCommit() child error: %v", err)
	}

	children, err := db.GetChildren("abc123def456")
	if err != nil {
		t.Fatalf("GetChildren() error: %v", err)
	}
	if len(children) != 1 {
		t.Errorf("len(children) = %d, want 1", len(children))
	}

	leaves, err := db.GetLeaves()
	if err != nil {
		t.Fatalf("GetLeaves() error: %v", err)
	}
	if len(leaves) != 1 {
		t.Errorf("len(leaves) = %d, want 1", len(leaves))
	}
}
