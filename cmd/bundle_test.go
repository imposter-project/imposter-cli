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

package cmd

import (
	"bytes"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/engine/awslambda"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func Test_bundlePlugins(t *testing.T) {
	version := "4.9.1"

	baseDir := t.TempDir()
	viper.Set("plugin.baseDir", baseDir)

	pluginDir := filepath.Join(baseDir, version)
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// pre-install the plugin file, so that no download is attempted
	pluginFile := filepath.Join(pluginDir, "imposter-plugin-store-redis.jar")
	require.NoError(t, os.WriteFile(pluginFile, []byte("fake jar"), 0644))

	viper.Set("plugins", []string{"store-redis"})
	t.Cleanup(func() {
		viper.Set("plugin.baseDir", nil)
		viper.Set("plugins", nil)
	})

	pluginFiles, err := bundlePlugins(engine.EngineTypeDockerCore, version)
	require.NoError(t, err)
	require.Equal(t, []string{pluginFile}, pluginFiles)
}

func Test_bundlePlugins_NoPluginsConfigured(t *testing.T) {
	baseDir := t.TempDir()
	viper.Set("plugin.baseDir", baseDir)
	viper.Set("plugins", nil)
	t.Cleanup(func() {
		viper.Set("plugin.baseDir", nil)
		viper.Set("plugins", nil)
	})

	pluginFiles, err := bundlePlugins(engine.EngineTypeDockerCore, "4.9.1")
	require.NoError(t, err)
	require.Empty(t, pluginFiles)
}

func Test_bundle_withPlugins_rejectsNonDockerEngine(t *testing.T) {
	awslambda.EnableEngine()

	configDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "pet-config.yaml"), []byte("plugin: rest\n"), 0644))

	// capture log output, so the fatal message can be asserted
	logOutput := new(bytes.Buffer)
	logger.SetOutput(logOutput)
	t.Cleanup(func() {
		logger.SetOutput(os.Stderr)
	})

	bundleFlags.engineType = "awslambda"
	bundleFlags.withPlugins = true
	t.Cleanup(func() {
		bundleFlags.engineType = ""
		bundleFlags.withPlugins = false
	})

	err := runWithRecovery(func() {
		bundleCmd.Run(bundleCmd, []string{configDir})
	})
	require.Error(t, err)
	require.Contains(t, logOutput.String(), "only supported for the docker engine type")
}
