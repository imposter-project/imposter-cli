/*
Copyright © 2021 Pete Cornish <outofcoffee@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package native

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/library"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// placeholder engine binaries; both stay running so the engine can be
// started detached, then stopped.
const staleBinary = "#!/bin/sh\n# stale\nexec sleep 30\n"
const freshBinary = "#!/bin/sh\n# fresh\nexec sleep 30\n"

// serveFreshBinary serves a tar.gz release archive containing freshBinary
// and points the native engine's downloads at it. It returns a counter of
// archive downloads.
func serveFreshBinary(t *testing.T) *atomic.Int32 {
	archive := buildReleaseArchive(t, freshBinary)
	downloads := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".tar.gz") {
			http.NotFound(w, r)
			return
		}
		downloads.Add(1)
		_, _ = w.Write(archive)
	}))
	t.Cleanup(server.Close)

	originalConfig := downloadConfig
	downloadConfig = library.NewDownloadConfig(server.URL+"/latest", server.URL+"/v%s", false)
	t.Cleanup(func() { downloadConfig = originalConfig })
	return downloads
}

func buildReleaseArchive(t *testing.T, content string) []byte {
	buf := &bytes.Buffer{}
	gz := gzip.NewWriter(buf)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{
		Name:     binaryName,
		Mode:     0755,
		Size:     int64(len(content)),
		Typeflag: tar.TypeReg,
	}))
	_, err := tw.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func TestEngine_PullPolicyOnStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("placeholder engine binary is a POSIX shell script")
	}

	tests := []struct {
		name          string
		pullPolicy    engine.PullPolicy
		wantDownloads int32
		wantBinary    string
	}{
		{
			name:          "--pull re-fetches an already cached binary",
			pullPolicy:    engine.PullAlways,
			wantDownloads: 1,
			wantBinary:    freshBinary,
		},
		{
			name:          "default policy reuses an already cached binary",
			pullPolicy:    engine.PullIfNotPresent,
			wantDownloads: 0,
			wantBinary:    staleBinary,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			downloads := serveFreshBinary(t)

			binDir := t.TempDir()
			binaryPath := filepath.Join(binDir, binaryName)
			require.NoError(t, os.WriteFile(binaryPath, []byte(staleBinary), 0755))

			provider := NewProvider("1.2.3", binDir)
			mockEngine := provider.Build(t.TempDir(), engine.StartOptions{
				Port:       8080,
				Version:    "1.2.3",
				PullPolicy: tt.pullPolicy,
				Detach:     engine.DetachNow,
				DetachLog:  filepath.Join(t.TempDir(), "mock.log"),
			})

			wg := &sync.WaitGroup{}
			assert.True(t, mockEngine.Start(wg), "engine should start")
			assert.Equal(t, tt.wantDownloads, downloads.Load(), "unexpected downloads on start")
			assertFileContent(t, binaryPath, tt.wantBinary)

			// a restart on config change must never pull again
			mockEngine.Restart(wg)
			assert.Equal(t, tt.wantDownloads, downloads.Load(), "restart should not download the binary")

			mockEngine.Stop(wg)
			wg.Wait()
		})
	}
}

// serveFailingBinary points the native engine's downloads at a server that
// always fails, so provisioning cannot fetch the engine binary. It returns a
// counter of requests received by the failing server.
func serveFailingBinary(t *testing.T) *atomic.Int32 {
	requests := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	originalConfig := downloadConfig
	downloadConfig = library.NewDownloadConfig(server.URL+"/latest", server.URL+"/v%s", false)
	t.Cleanup(func() { downloadConfig = originalConfig })
	return requests
}

type fatalExitPanic struct {
	code int
}

func (e fatalExitPanic) Error() string {
	return fmt.Sprintf("fatal exit with code %d", e.code)
}

// runWithFatalRecovery runs fn with the logger's exit function replaced by
// one that panics instead of exiting the process, restoring the original
// afterwards. It returns an error containing the panic and captured log
// output, and whether the panic was a fatal exit. Tests must assert both the
// fatal exit and the expected error, so unrelated panics cannot pass.
func runWithFatalRecovery(fn func()) (err error, fatal bool) {
	originalExitFunc := logger.ExitFunc
	originalOutput := logger.Out
	var logs bytes.Buffer
	logger.ExitFunc = func(code int) {
		panic(fatalExitPanic{code: code})
	}
	logger.SetOutput(&logs)
	defer func() {
		logger.ExitFunc = originalExitFunc
		logger.SetOutput(originalOutput)
		if r := recover(); r != nil {
			err = fmt.Errorf("%v\n%s", r, logs.String())
			_, fatal = r.(fatalExitPanic)
		}
	}()
	fn()
	return nil, false
}

func assertFatalDownload(t *testing.T, err error, fatal bool, requests *atomic.Int32) {
	t.Helper()
	require.Error(t, err, "a failed engine download should be fatal")
	assert.True(t, fatal, "expected a fatal exit, got: %v", err)
	assert.Contains(t, err.Error(), "fatal exit with code 1")
	assert.Contains(t, err.Error(), "failed to fetch binary")
	assert.Contains(t, err.Error(), "status code: 404")
	assert.Greater(t, requests.Load(), int32(0), "expected the failing download endpoint to be requested")
}

func TestEngine_PullFailureOnStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("placeholder engine binary is a POSIX shell script")
	}

	for _, tt := range []struct {
		name       string
		pullPolicy engine.PullPolicy
	}{
		{name: "default policy", pullPolicy: engine.PullIfNotPresent},
		{name: "--pull", pullPolicy: engine.PullAlways},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pullPolicy := tt.pullPolicy
			requests := serveFailingBinary(t)

			provider := NewProvider("1.2.3", t.TempDir())
			mockEngine := provider.Build(t.TempDir(), engine.StartOptions{
				Port:       8080,
				Version:    "1.2.3",
				PullPolicy: pullPolicy,
				Detach:     engine.DetachNow,
				DetachLog:  filepath.Join(t.TempDir(), "mock.log"),
			})

			originalExitFunc := logger.ExitFunc
			err, fatal := runWithFatalRecovery(func() {
				_ = mockEngine.Start(&sync.WaitGroup{})
			})
			assertFatalDownload(t, err, fatal, requests)
			assert.Equal(t, fmt.Sprintf("%p", originalExitFunc), fmt.Sprintf("%p", logger.ExitFunc),
				"ExitFunc should be restored after recovery")
		})
	}
}

func TestEngine_PullFailureOnRestart(t *testing.T) {
	requests := serveFailingBinary(t)
	provider := NewProvider("1.2.3", t.TempDir())
	// Use an engine with no running process so this test exercises only the
	// restart provisioning path and leaves no child process or wait state behind.
	mockEngine := NewNativeMockEngine(t.TempDir(), engine.StartOptions{
		Port:       8080,
		Version:    "1.2.3",
		PullPolicy: engine.PullIfNotPresent,
	}, provider)

	err, fatal := runWithFatalRecovery(func() {
		mockEngine.Restart(&sync.WaitGroup{})
	})
	assertFatalDownload(t, err, fatal, requests)
}

func assertFileContent(t *testing.T, path string, want string) {
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, want, string(content))
}
