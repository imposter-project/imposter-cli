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
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/engine/awslambda"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"runtime"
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

func Test_bundlePlugins_awslambda_usesTargetPlatform(t *testing.T) {
	version := "5.21.3"

	baseDir := t.TempDir()
	viper.Set("plugin.baseDir", baseDir)
	viper.Set("plugins", []string{"swaggerui"})
	t.Cleanup(func() {
		viper.Set("plugin.baseDir", nil)
		viper.Set("plugins", nil)
	})

	// choose a target architecture so that linux/<arch> never equals the test host
	arch := "arm64"
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		arch = "amd64"
	}
	prevArch := bundleFlags.architecture
	bundleFlags.architecture = arch
	t.Cleanup(func() {
		bundleFlags.architecture = prevArch
	})

	// pre-install the plugin in the platform-specific cache, so no download is attempted
	platformDir := filepath.Join(baseDir, version, fmt.Sprintf("linux_%s", arch))
	require.NoError(t, os.MkdirAll(platformDir, 0755))
	pluginFile := filepath.Join(platformDir, "plugin-swaggerui")
	require.NoError(t, os.WriteFile(pluginFile, []byte("#!/bin/sh\n"), 0755))

	pluginFiles, err := bundlePlugins(engine.EngineTypeAwsLambda, version)
	require.NoError(t, err)
	require.Equal(t, []string{pluginFile}, pluginFiles)
}

func Test_bundle_includePlugins_rejectsUnsupportedEngine(t *testing.T) {
	awslambda.EnableEngine()

	configDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "pet-config.yaml"), []byte("plugin: rest\n"), 0644))

	// capture log output, so the fatal message can be asserted
	logOutput := new(bytes.Buffer)
	logger.SetOutput(logOutput)
	t.Cleanup(func() {
		logger.SetOutput(os.Stderr)
	})

	bundleFlags.engineType = "jvm"
	// setting via the flag itself marks it as explicitly changed,
	// mirroring a user passing --include-plugins on the command line
	require.NoError(t, bundleCmd.Flags().Set("include-plugins", "true"))
	t.Cleanup(func() {
		bundleFlags.engineType = ""
		// restore the default value and un-mark the flag as changed,
		// so other tests are unaffected regardless of ordering
		require.NoError(t, bundleCmd.Flags().Set("include-plugins", "true"))
		bundleCmd.Flags().Lookup("include-plugins").Changed = false
	})

	err := runWithRecovery(func() {
		bundleCmd.Run(bundleCmd, []string{configDir})
	})
	require.Error(t, err)
	require.Contains(t, logOutput.String(), "--include-plugins is not supported for the jvm engine type")
}

func Test_bundle_includePlugins_defaultsToTrue(t *testing.T) {
	flag := bundleCmd.Flags().Lookup("include-plugins")
	require.NotNil(t, flag)
	require.Equal(t, "true", flag.DefValue)

	// exercise the binding via the flag value itself, without marking
	// the flag as changed, so no global command state is disturbed
	require.NoError(t, flag.Value.Set("false"))
	require.False(t, bundleFlags.includePlugins, "flag must be bound to bundleFlags.includePlugins")
	require.NoError(t, flag.Value.Set("true"))
}

func Test_shouldBundlePlugins(t *testing.T) {
	tests := []struct {
		name         string
		engineType   engine.EngineType
		includeFlag  bool
		flagExplicit bool
		want         bool
		wantErr      bool
	}{
		{
			name:        "docker defaults to including plugins",
			engineType:  engine.EngineTypeDockerCore,
			includeFlag: true,
			want:        true,
		},
		{
			name:         "docker can exclude plugins explicitly",
			engineType:   engine.EngineTypeDockerAll,
			includeFlag:  false,
			flagExplicit: true,
			want:         false,
		},
		{
			name:        "awslambda defaults to including plugins",
			engineType:  engine.EngineTypeAwsLambda,
			includeFlag: true,
			want:        true,
		},
		{
			name:         "awslambda can exclude plugins explicitly",
			engineType:   engine.EngineTypeAwsLambda,
			includeFlag:  false,
			flagExplicit: true,
			want:         false,
		},
		{
			name:        "jvm ignores the default value",
			engineType:  engine.EngineTypeJvmSingleJar,
			includeFlag: true,
			want:        false,
		},
		{
			name:         "jvm rejects an explicit request",
			engineType:   engine.EngineTypeJvmSingleJar,
			includeFlag:  true,
			flagExplicit: true,
			want:         false,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shouldBundlePlugins(tt.engineType, tt.includeFlag, tt.flagExplicit)
			if tt.wantErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), "--include-plugins is not supported")
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_adjustLambdaPluginInclusion(t *testing.T) {
	tests := []struct {
		name           string
		engineType     engine.EngineType
		version        string
		includePlugins bool
		flagExplicit   bool
		want           bool
		wantErr        bool
	}{
		{
			name:           "native flavour keeps plugins",
			engineType:     engine.EngineTypeAwsLambda,
			version:        "5.22.0",
			includePlugins: true,
			want:           true,
		},
		{
			name:           "jvm flavour drops the default with a warning",
			engineType:     engine.EngineTypeAwsLambda,
			version:        "4.9.3",
			includePlugins: true,
			flagExplicit:   false,
			want:           false,
		},
		{
			name:           "jvm flavour rejects an explicit request",
			engineType:     engine.EngineTypeAwsLambda,
			version:        "4.9.3",
			includePlugins: true,
			flagExplicit:   true,
			want:           false,
			wantErr:        true,
		},
		{
			name:           "explicit exclusion is untouched",
			engineType:     engine.EngineTypeAwsLambda,
			version:        "4.9.3",
			includePlugins: false,
			flagExplicit:   true,
			want:           false,
		},
		{
			name:           "docker engine types are not affected",
			engineType:     engine.EngineTypeDockerCore,
			version:        "4.9.1",
			includePlugins: true,
			want:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := adjustLambdaPluginInclusion(tt.engineType, tt.version, tt.includePlugins, tt.flagExplicit)
			if tt.wantErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), "does not support external plugins")
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.want, got)
		})
	}
}
