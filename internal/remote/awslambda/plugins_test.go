package awslambda

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	remote2 "github.com/imposter-project/imposter-cli/internal/remote"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

// linuxArchOtherThanHost returns a Linux CPU architecture that never
// matches the machine running the tests, so platform-scoped assertions
// hold on any host.
func linuxArchOtherThanHost() string {
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
		return "amd64"
	}
	return "arm64"
}

func Test_withBundledPlugins_native(t *testing.T) {
	withPlugins := nativeLambdaFlavour.withBundledPlugins(true)
	require.Equal(t, "true", withPlugins.envVars[EnvExternalPlugins])
	require.Equal(t, "/var/task/config", withPlugins.envVars["IMPOSTER_CONFIG_DIR"], "existing env vars must be preserved")

	withoutPlugins := nativeLambdaFlavour.withBundledPlugins(false)
	require.Equal(t, "false", withoutPlugins.envVars[EnvExternalPlugins])

	// the shared package-level flavour must not be mutated by the copy
	_, exists := nativeLambdaFlavour.envVars[EnvExternalPlugins]
	require.False(t, exists, "original flavour must be unchanged")

	env := withPlugins.buildEnv()
	require.NotNil(t, env)
	require.Equal(t, "true", env.Variables[EnvExternalPlugins])
}

func Test_withBundledPlugins_jvmIsUnmanaged(t *testing.T) {
	jvm := jvmLambdaFlavour.withBundledPlugins(true)
	_, exists := jvm.envVars[EnvExternalPlugins]
	require.False(t, exists, "jvm flavour must not receive the external plugins toggle")
}

func Test_resolvePlugins_noneConfigured(t *testing.T) {
	viper.Set("plugins", nil)
	viper.Set("plugin.baseDir", nil)
	t.Cleanup(func() {
		viper.Set("plugins", nil)
		viper.Set("plugin.baseDir", nil)
	})

	files, err := resolvePlugins(nativeLambdaFlavour, "5.21.3", linuxArchOtherThanHost())
	require.NoError(t, err)
	require.Empty(t, files)
}

func Test_resolvePlugins_nativeBundlesFromPlatformCache(t *testing.T) {
	baseDir := t.TempDir()
	arch := linuxArchOtherThanHost()
	version := "5.21.3"

	viper.Set("plugins", []string{"swaggerui"})
	viper.Set("plugin.baseDir", baseDir)
	t.Cleanup(func() {
		viper.Set("plugins", nil)
		viper.Set("plugin.baseDir", nil)
	})

	// pre-install the plugin in the platform-specific cache, so no download is attempted
	platformDir := filepath.Join(baseDir, version, fmt.Sprintf("linux_%s", arch))
	require.NoError(t, os.MkdirAll(platformDir, 0755))
	pluginFile := filepath.Join(platformDir, "plugin-swaggerui")
	require.NoError(t, os.WriteFile(pluginFile, []byte("#!/bin/sh\n"), 0755))

	files, err := resolvePlugins(nativeLambdaFlavour, version, arch)
	require.NoError(t, err)
	require.Equal(t, []string{pluginFile}, files)
}

func Test_resolvePlugins_jvmIgnoresConfigured(t *testing.T) {
	baseDir := t.TempDir()
	viper.Set("plugins", []string{"store-redis"})
	viper.Set("plugin.baseDir", baseDir)
	t.Cleanup(func() {
		viper.Set("plugins", nil)
		viper.Set("plugin.baseDir", nil)
	})

	files, err := resolvePlugins(jvmLambdaFlavour, "4.9.1", linuxArchOtherThanHost())
	require.NoError(t, err)
	require.Empty(t, files, "jvm flavour must not bundle plugins")
}

func Test_externalPluginsUnmanaged(t *testing.T) {
	tests := []struct {
		name      string
		config    map[string]string
		unmanaged bool
	}{
		{name: "absent defaults to managed", config: map[string]string{}, unmanaged: false},
		{name: "auto is managed", config: map[string]string{configKeyExternalPlugins: "auto"}, unmanaged: false},
		{name: "unknown value falls back to managed", config: map[string]string{configKeyExternalPlugins: "sometimes"}, unmanaged: false},
		{name: "unmanaged opts out", config: map[string]string{configKeyExternalPlugins: "unmanaged"}, unmanaged: true},
		{name: "case insensitive", config: map[string]string{configKeyExternalPlugins: " Unmanaged "}, unmanaged: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := LambdaRemote{RemoteMetadata: remote2.RemoteMetadata{Config: tt.config}}
			require.Equal(t, tt.unmanaged, m.externalPluginsUnmanaged())
		})
	}
}

func Test_ensureExternalPluginsEnv_unmanagedIsSkipped(t *testing.T) {
	// a nil client would panic if the unmanaged flavour was not skipped up front
	flavour := nativeLambdaFlavour
	flavour.managesExternalPluginsEnv = false
	require.NoError(t, ensureExternalPluginsEnv(nil, "arn:aws:lambda:eu-west-1:123456789012:function:test", flavour))

	require.NoError(t, ensureExternalPluginsEnv(nil, "arn:aws:lambda:eu-west-1:123456789012:function:test", jvmLambdaFlavour))
}
