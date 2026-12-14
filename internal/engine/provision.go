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

// Provisioner is the part of a Provider that makes an engine (image or
// binary) available locally.
type Provisioner interface {
	Satisfied() bool
	Provide(policy PullPolicy) error
}

// EnsureProvided makes the engine available according to policy before
// a mock is started:
//
//   - PullAlways re-fetches the engine, even if it is already cached or
//     the provisioner has already been satisfied.
//   - Any other policy fetches the engine only if the provisioner is not
//     yet satisfied, and then only if it is not already present locally.
//
// The fallback for PullSkip on an unsatisfied provisioner is deliberate:
// an engine cannot start without resolving its image or binary.
func EnsureProvided(provisioner Provisioner, policy PullPolicy) error {
	if policy == PullAlways {
		return provisioner.Provide(PullAlways)
	}
	if provisioner.Satisfied() {
		return nil
	}
	return provisioner.Provide(PullIfNotPresent)
}

// RestartOptions returns a copy of options suitable for restarting a mock
// after a configuration change. The engine was provisioned on the initial
// start, so it is never pulled again on restart.
func RestartOptions(options StartOptions) StartOptions {
	restartOptions := options
	restartOptions.PullPolicy = PullSkip
	return restartOptions
}
