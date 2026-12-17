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
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"

	"github.com/imposter-project/imposter-cli/internal/config"
)

// resetLogLevelState restores the log level flag, logger and CLI config after
// a test, as they are package-level state shared between tests.
func resetLogLevelState(t *testing.T) {
	t.Helper()
	originalLevel := logger.GetLevel()
	originalConfig := config.Config

	clearLogLevelFlag()
	t.Cleanup(func() {
		clearLogLevelFlag()
		logger.SetLevel(originalLevel)
		config.Config = originalConfig
	})
}

// clearLogLevelFlag restores the log level flag to its declared default, as
// if it had not been passed.
func clearLogLevelFlag() {
	flag := rootCmd.PersistentFlags().Lookup("log-level")
	_ = flag.Value.Set(flag.DefValue)
	flag.Changed = false
}

func Test_initLogging(t *testing.T) {
	tests := []struct {
		name        string
		flagValue   string
		logLevelEnv string
		wantLevel   logrus.Level
		wantConfig  string
	}{
		{
			name:       "defaults to debug",
			wantLevel:  logrus.DebugLevel,
			wantConfig: "DEBUG",
		},
		{
			name:        "environment variable applies when flag not passed",
			logLevelEnv: "trace",
			wantLevel:   logrus.TraceLevel,
			wantConfig:  "TRACE",
		},
		{
			name:        "explicitly passed flag overrides environment variable",
			flagValue:   "warn",
			logLevelEnv: "trace",
			wantLevel:   logrus.WarnLevel,
			wantConfig:  "WARN",
		},
		{
			name:        "environment variable is normalised",
			logLevelEnv: "warning",
			wantLevel:   logrus.WarnLevel,
			wantConfig:  "WARN",
		},
		{
			name:        "unrecognised environment variable falls back to debug",
			logLevelEnv: "verbose",
			wantLevel:   logrus.DebugLevel,
			wantConfig:  "DEBUG",
		},
		{
			name:        "explicitly passed default value overrides environment variable",
			flagValue:   "debug",
			logLevelEnv: "trace",
			wantLevel:   logrus.DebugLevel,
			wantConfig:  "DEBUG",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetLogLevelState(t)
			t.Setenv("LOG_LEVEL", tt.logLevelEnv)
			t.Setenv("IMPOSTER_CLI_LOG_LEVEL", "")

			if tt.flagValue != "" {
				require.NoError(t, rootCmd.PersistentFlags().Set("log-level", tt.flagValue))
			}
			initLogging()

			require.Equal(t, tt.wantLevel, logger.GetLevel())
			require.Equal(t, tt.wantConfig, config.Config.LogLevel)
		})
	}
}

func Test_rootCmd_logLevelFromEnvironment(t *testing.T) {
	resetLogLevelState(t)
	t.Setenv("LOG_LEVEL", "trace")
	t.Setenv("IMPOSTER_CLI_LOG_LEVEL", "")

	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})

	rootCmd.SetArgs([]string{"help"})
	require.NoError(t, rootCmd.Execute())

	require.Equal(t, logrus.TraceLevel, logger.GetLevel(), "LOG_LEVEL should not be overridden by the flag default")
	require.Equal(t, "TRACE", config.Config.LogLevel)
}

func Test_rootCmd_logLevelFlagOverridesEnvironment(t *testing.T) {
	resetLogLevelState(t)
	t.Setenv("LOG_LEVEL", "trace")
	t.Setenv("IMPOSTER_CLI_LOG_LEVEL", "")

	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})

	rootCmd.SetArgs([]string{"help", "--log-level", "info"})
	require.NoError(t, rootCmd.Execute())

	require.Equal(t, logrus.InfoLevel, logger.GetLevel())
	require.Equal(t, "INFO", config.Config.LogLevel)
}

func Test_rootCmd_logLevelFlagAppliesWhilstReadingConfig(t *testing.T) {
	resetLogLevelState(t)
	t.Setenv("LOG_LEVEL", "trace")
	t.Setenv("IMPOSTER_CLI_LOG_LEVEL", "")

	configFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(configFile, []byte("engine: docker\n"), 0644))

	// start at the level main() would have set from LOG_LEVEL
	logger.SetLevel(logrus.TraceLevel)
	var logOutput bytes.Buffer
	originalOutput := logger.Out
	logger.SetOutput(&logOutput)

	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	t.Cleanup(func() {
		logger.SetOutput(originalOutput)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
		configFlag := rootCmd.PersistentFlags().Lookup("config")
		_ = configFlag.Value.Set(configFlag.DefValue)
		configFlag.Changed = false
		viper.Reset()
	})

	rootCmd.SetArgs([]string{"help", "--config", configFile, "--log-level", "info"})
	require.NoError(t, rootCmd.Execute())

	require.Equal(t, configFile, viper.ConfigFileUsed(), "config file should have been read")
	require.NotContains(t, logOutput.String(), "level=trace", "no trace messages should be logged when --log-level info is passed")
}
