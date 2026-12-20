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

package jvm

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/stretchr/testify/assert"
)

// recordingJvmProvider is a JvmProvider that records the pull policies it
// is asked to provide with, and starts a long-running placeholder process
// in place of the JVM.
type recordingJvmProvider struct {
	JvmProviderOptions
	satisfied bool
	provided  []engine.PullPolicy
}

func (p *recordingJvmProvider) Satisfied() bool {
	return p.satisfied
}

func (p *recordingJvmProvider) Provide(policy engine.PullPolicy) error {
	p.provided = append(p.provided, policy)
	p.satisfied = true
	return nil
}

func (p *recordingJvmProvider) Build(configDir string, startOptions engine.StartOptions) engine.MockEngine {
	var provider JvmProvider = p
	return buildEngine(configDir, &provider, startOptions)
}

func (p *recordingJvmProvider) GetStartCommand([]string, []string) *exec.Cmd {
	return exec.Command("sleep", "30")
}

func TestEngine_PullPolicyOnStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("placeholder engine process requires a POSIX 'sleep'")
	}

	tests := []struct {
		name            string
		alreadyProvided bool
		pullPolicy      engine.PullPolicy
		wantOnStart     []engine.PullPolicy
	}{
		{
			name:            "--pull re-fetches an already cached engine",
			alreadyProvided: true,
			pullPolicy:      engine.PullAlways,
			wantOnStart:     []engine.PullPolicy{engine.PullAlways},
		},
		{
			name:            "--pull fetches an engine that is not yet provided",
			alreadyProvided: false,
			pullPolicy:      engine.PullAlways,
			wantOnStart:     []engine.PullPolicy{engine.PullAlways},
		},
		{
			name:            "default policy reuses an already cached engine",
			alreadyProvided: true,
			pullPolicy:      engine.PullIfNotPresent,
			wantOnStart:     nil,
		},
		{
			name:            "default policy fetches an engine only if not present",
			alreadyProvided: false,
			pullPolicy:      engine.PullIfNotPresent,
			wantOnStart:     []engine.PullPolicy{engine.PullIfNotPresent},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &recordingJvmProvider{satisfied: tt.alreadyProvided}
			mockEngine := provider.Build(t.TempDir(), engine.StartOptions{
				Port:       8080,
				Version:    "1.2.3",
				PullPolicy: tt.pullPolicy,
				Detach:     engine.DetachNow,
				DetachLog:  filepath.Join(t.TempDir(), "mock.log"),
			})

			wg := &sync.WaitGroup{}
			assert.True(t, mockEngine.Start(wg), "engine should start")
			assert.Equal(t, tt.wantOnStart, provider.provided, "unexpected pull on start")

			// a restart on config change must never pull again
			mockEngine.Restart(wg)
			assert.Equal(t, tt.wantOnStart, provider.provided, "restart should not pull the engine")

			mockEngine.Stop(wg)
			wg.Wait()
		})
	}
}
