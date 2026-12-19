package logging

import (
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestResolveLogLevel(t *testing.T) {
	tests := []struct {
		name           string
		flagValue      string
		flagChanged    bool
		logLevelEnv    string
		cliLogLevelEnv string
		want           string
	}{
		{
			name: "defaults to debug when nothing is set",
			want: "debug",
		},
		{
			name:        "uses LOG_LEVEL when flag not passed",
			logLevelEnv: "trace",
			want:        "trace",
		},
		{
			name:           "uses IMPOSTER_CLI_LOG_LEVEL when flag not passed",
			cliLogLevelEnv: "warn",
			want:           "warn",
		},
		{
			name:           "IMPOSTER_CLI_LOG_LEVEL takes precedence over LOG_LEVEL",
			logLevelEnv:    "warn",
			cliLogLevelEnv: "trace",
			want:           "trace",
		},
		{
			name:        "explicitly passed flag takes precedence over environment",
			flagValue:   "error",
			flagChanged: true,
			logLevelEnv: "trace",
			want:        "error",
		},
		{
			name:        "explicitly passed flag equal to default still wins",
			flagValue:   "debug",
			flagChanged: true,
			logLevelEnv: "trace",
			want:        "debug",
		},
		{
			name:        "flag value is ignored when not explicitly passed",
			flagValue:   "error",
			flagChanged: false,
			logLevelEnv: "trace",
			want:        "trace",
		},
		{
			name:        "flag value is normalised",
			flagValue:   " WARNING ",
			flagChanged: true,
			want:        "warn",
		},
		{
			name:        "environment value is normalised",
			logLevelEnv: " Info ",
			want:        "info",
		},
		{
			name:        "unrecognised environment value falls back to debug",
			logLevelEnv: "verbose",
			want:        "debug",
		},
		{
			name:        "unrecognised flag value falls back to debug",
			flagValue:   "verbose",
			flagChanged: true,
			logLevelEnv: "trace",
			want:        "debug",
		},
		{
			name:           "whitespace-only environment value is ignored",
			logLevelEnv:    "error",
			cliLogLevelEnv: "   ",
			want:           "error",
		},
		{
			name:        "empty flag value falls back to environment",
			flagValue:   "",
			flagChanged: true,
			logLevelEnv: "info",
			want:        "info",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", tt.logLevelEnv)
			t.Setenv("IMPOSTER_CLI_LOG_LEVEL", tt.cliLogLevelEnv)

			require.Equal(t, tt.want, ResolveLogLevel(tt.flagValue, tt.flagChanged))
		})
	}
}

func TestNormaliseLogLevel(t *testing.T) {
	tests := map[string]string{
		"trace":   "trace",
		"DEBUG":   "debug",
		" info\n": "info",
		"warn":    "warn",
		"warning": "warn",
		"Error":   "error",
		"fatal":   "debug",
		"panic":   "debug",
		"verbose": "debug",
		"":        "debug",
	}
	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			require.Equal(t, want, NormaliseLogLevel(input))
		})
	}
}

func TestSetLogLevel(t *testing.T) {
	original := logger.GetLevel()
	t.Cleanup(func() { logger.SetLevel(original) })

	SetLogLevel("warn")
	require.Equal(t, logrus.WarnLevel, logger.GetLevel())

	SetLogLevel("not-a-level")
	require.Equal(t, logrus.DebugLevel, logger.GetLevel(), "invalid levels should fall back to debug")
}
