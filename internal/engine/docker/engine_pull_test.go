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

package docker

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/engine/enginetests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pullTestVersion = "4.9.1"

func TestEngine_PullPolicyOnStart(t *testing.T) {
	workingDir, err := os.Getwd()
	require.NoError(t, err)
	testConfigPath := filepath.Join(workingDir, "../enginetests/testdata")

	tests := []struct {
		name       string
		pullPolicy engine.PullPolicy
		wantPull   bool
	}{
		{name: "--pull re-pulls an already cached image", pullPolicy: engine.PullAlways, wantPull: true},
		{name: "default policy reuses an already cached image", pullPolicy: engine.PullIfNotPresent, wantPull: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skipIfDockerDaemonUnavailable(t)
			// make sure the image is already cached locally
			require.NoError(t, getProvider(engine.EngineTypeDockerCore, pullTestVersion).Provide(engine.PullIfNotPresent))
			if tt.pullPolicy == engine.PullAlways {
				skipIfRegistryUnavailable(t)
			}

			mockEngine := engine.BuildEngine(engine.EngineTypeDockerCore, testConfigPath, engine.StartOptions{
				Port:       enginetests.GetFreePort(),
				Version:    pullTestVersion,
				PullPolicy: tt.pullPolicy,
				LogLevel:   "DEBUG",
			})

			wg := &sync.WaitGroup{}
			startedAt := time.Now()
			require.True(t, mockEngine.Start(wg), "engine should start")
			// the daemon may emit more than one pull event for a single
			// pull, so assert a pull happened rather than an exact count
			pulls := countImagePulls(t, startedAt)
			if tt.wantPull {
				assert.Greater(t, pulls, 0, "expected the engine image to be pulled on start")
			} else {
				assert.Equal(t, 0, pulls, "unexpected image pulls on start")
			}

			// a restart on config change must never pull again
			restartedAt := time.Now()
			mockEngine.Restart(wg)
			assert.Equal(t, 0, countImagePulls(t, restartedAt), "restart should not pull the image")

			mockEngine.Stop(wg)
			wg.Wait()
		})
	}
}

// skipIfDockerDaemonUnavailable skips the test when no Docker daemon is
// reachable, as the engine and the event counting both need one.
func skipIfDockerDaemonUnavailable(t *testing.T) {
	ctx, cli, err := buildCliClient()
	require.NoError(t, err)
	if _, err := cli.Ping(ctx); err != nil {
		t.Skipf("docker daemon unavailable: %v", err)
	}
}

// skipIfRegistryUnavailable skips the test if the image cannot be pulled
// from the registry (for example, when it is unreachable or rate limiting),
// as the engine treats a failed pull on start as fatal.
func skipIfRegistryUnavailable(t *testing.T) {
	if err := getProvider(engine.EngineTypeDockerCore, pullTestVersion).Provide(engine.PullAlways); err != nil {
		t.Skipf("cannot pull engine image from registry: %v", err)
	}
}

// countImagePulls returns the number of image pull events for the engine
// image recorded by the Docker daemon since the given time.
func countImagePulls(t *testing.T, since time.Time) int {
	ctx, cli, err := buildCliClient()
	require.NoError(t, err)

	messages, errs := cli.Events(ctx, events.ListOptions{
		Since: formatEventTime(since),
		Until: formatEventTime(time.Now()),
		Filters: filters.NewArgs(
			filters.Arg("type", string(events.ImageEventType)),
			filters.Arg("event", string(events.ActionPull)),
		),
	})
	imageAndTag := getImageRepo(engine.EngineTypeDockerCore) + ":" + pullTestVersion
	pulls := 0
	for {
		select {
		case message := <-messages:
			if message.Actor.ID == imageAndTag {
				pulls++
			}
		case err := <-errs:
			// the stream ends with EOF once the 'until' time is reached
			if !errors.Is(err, io.EOF) {
				require.NoError(t, err)
			}
			return pulls
		}
	}
}

func formatEventTime(t time.Time) string {
	return fmt.Sprintf("%d.%09d", t.Unix(), t.Nanosecond())
}
