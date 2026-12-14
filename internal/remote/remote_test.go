package remote

import (
	"testing"

	"github.com/imposter-project/imposter-cli/internal/workspace"
)

const testRemoteType = "test-remote"

func init() {
	Register(testRemoteType, func(dir string, w *workspace.Workspace) (Remote, error) {
		return nil, nil
	})
}

func TestSaveActiveRemoteType_NoActiveWorkspace(t *testing.T) {
	dir := t.TempDir()

	active, err := SaveActiveRemoteType(dir, testRemoteType)
	if err == nil {
		t.Fatalf("expected an error when there is no active workspace")
	}
	if err.Error() != "no active workspace" {
		t.Errorf("unexpected error message: %s", err)
	}
	if active != nil {
		t.Errorf("expected no workspace to be returned, got: %+v", active)
	}
}

func TestSaveActiveRemoteType_ActiveWorkspace(t *testing.T) {
	dir := t.TempDir()
	if _, err := workspace.New(dir, "example"); err != nil {
		t.Fatalf("failed to create workspace: %s", err)
	}

	active, err := SaveActiveRemoteType(dir, testRemoteType)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if active.Name != "example" {
		t.Errorf("expected active workspace 'example', got: %s", active.Name)
	}

	reloaded, err := workspace.GetActive(dir)
	if err != nil {
		t.Fatalf("failed to reload active workspace: %s", err)
	}
	if reloaded.RemoteType != testRemoteType {
		t.Errorf("expected persisted remote type %s, got: %s", testRemoteType, reloaded.RemoteType)
	}
}

func TestSaveActiveRemoteType_UnsupportedType(t *testing.T) {
	dir := t.TempDir()

	if _, err := SaveActiveRemoteType(dir, "no-such-type"); err == nil {
		t.Fatalf("expected an error for an unsupported remote type")
	}
}
