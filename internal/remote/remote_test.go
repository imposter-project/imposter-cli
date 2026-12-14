package remote

import (
	"path/filepath"
	"testing"

	"github.com/imposter-project/imposter-cli/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testRemoteType = "test-remote"

// registerTestRemote registers a stub remote type for the duration of a test.
func registerTestRemote(t *testing.T) {
	t.Helper()
	Register(testRemoteType, func(dir string, w *workspace.Workspace) (Remote, error) {
		return nil, nil
	})
	t.Cleanup(func() { delete(providers, testRemoteType) })
}

func workspaceMetadataPath(dir string) string {
	return filepath.Join(dir, ".imposter", "workspaces.json")
}

func TestSaveActiveRemoteType_NoActiveWorkspace(t *testing.T) {
	registerTestRemote(t)
	dir := t.TempDir()

	active, err := SaveActiveRemoteType(dir, testRemoteType)
	require.EqualError(t, err, "no active workspace")
	assert.Nil(t, active)
	assert.NoFileExists(t, workspaceMetadataPath(dir), "workspace metadata should not be written")
}

func TestSaveActiveRemoteType_ActiveWorkspace(t *testing.T) {
	registerTestRemote(t)
	dir := t.TempDir()
	_, err := workspace.New(dir, "example")
	require.NoError(t, err)

	active, err := SaveActiveRemoteType(dir, testRemoteType)
	require.NoError(t, err)
	assert.Equal(t, "example", active.Name)

	reloaded, err := workspace.GetActive(dir)
	require.NoError(t, err)
	assert.Equal(t, testRemoteType, reloaded.RemoteType)
}

func TestSaveActiveRemoteType_UnsupportedType(t *testing.T) {
	dir := t.TempDir()

	active, err := SaveActiveRemoteType(dir, "no-such-type")
	require.EqualError(t, err, "unsupported remote type: no-such-type")
	assert.Nil(t, active)
	assert.NoFileExists(t, workspaceMetadataPath(dir), "workspace metadata should not be written")
}
