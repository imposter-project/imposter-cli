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

package engine

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// recordingProvisioner records the policies it is asked to provide with.
type recordingProvisioner struct {
	satisfied bool
	err       error
	provided  []PullPolicy
}

func (r *recordingProvisioner) Satisfied() bool {
	return r.satisfied
}

func (r *recordingProvisioner) Provide(policy PullPolicy) error {
	r.provided = append(r.provided, policy)
	if r.err != nil {
		return r.err
	}
	r.satisfied = true
	return nil
}

func TestEnsureProvided(t *testing.T) {
	tests := []struct {
		name      string
		satisfied bool
		policy    PullPolicy
		want      []PullPolicy
	}{
		{name: "PullAlways re-fetches an unsatisfied engine", satisfied: false, policy: PullAlways, want: []PullPolicy{PullAlways}},
		{name: "PullAlways re-fetches an already satisfied engine", satisfied: true, policy: PullAlways, want: []PullPolicy{PullAlways}},
		{name: "PullIfNotPresent provides an unsatisfied engine", satisfied: false, policy: PullIfNotPresent, want: []PullPolicy{PullIfNotPresent}},
		{name: "PullIfNotPresent leaves a satisfied engine alone", satisfied: true, policy: PullIfNotPresent, want: nil},
		{name: "PullSkip leaves a satisfied engine alone", satisfied: true, policy: PullSkip, want: nil},
		{name: "PullSkip still resolves an unsatisfied engine", satisfied: false, policy: PullSkip, want: []PullPolicy{PullIfNotPresent}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provisioner := &recordingProvisioner{satisfied: tt.satisfied}
			err := EnsureProvided(provisioner, tt.policy)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, provisioner.provided)
		})
	}

	t.Run("propagates provider errors", func(t *testing.T) {
		provisioner := &recordingProvisioner{err: errors.New("pull failed")}
		err := EnsureProvided(provisioner, PullAlways)
		assert.EqualError(t, err, "pull failed")
	})

	t.Run("propagates provider errors when fetching an unsatisfied engine", func(t *testing.T) {
		provisioner := &recordingProvisioner{err: errors.New("pull failed")}
		err := EnsureProvided(provisioner, PullIfNotPresent)
		assert.EqualError(t, err, "pull failed")
		assert.Equal(t, []PullPolicy{PullIfNotPresent}, provisioner.provided)
	})
}

func TestRestartOptions(t *testing.T) {
	options := StartOptions{Port: 8080, Version: "5.0.0", PullPolicy: PullAlways}

	restartOptions := RestartOptions(options)

	assert.Equal(t, PullSkip, restartOptions.PullPolicy, "restarts must not pull the engine again")
	assert.Equal(t, PullAlways, options.PullPolicy, "original options must not be modified")
	assert.Equal(t, options.Port, restartOptions.Port)
	assert.Equal(t, options.Version, restartOptions.Version)
}
