package logging

import (
	"os"

	"github.com/sirupsen/logrus"
)

// DefaultLogLevel is the log level used when neither the --log-level flag nor
// a log level environment variable is set.
const DefaultLogLevel = "debug"

// logLevelEnvVars are the environment variables consulted for the log level,
// in order of precedence.
var logLevelEnvVars = []string{"LOG_LEVEL", "IMPOSTER_CLI_LOG_LEVEL"}

var logger = logrus.New()

func SetLogLevel(lvl string) {
	ll, err := logrus.ParseLevel(lvl)
	if err != nil {
		ll = logrus.DebugLevel
	}
	logger.SetLevel(ll)

	if ll != logrus.TraceLevel {
		// quieten the default logger
		logrus.SetLevel(logrus.InfoLevel)
	}
}

// ResolveLogLevel returns the effective log level. An explicitly passed flag
// value takes precedence, followed by the LOG_LEVEL and IMPOSTER_CLI_LOG_LEVEL
// environment variables, then DefaultLogLevel.
func ResolveLogLevel(flagValue string, flagChanged bool) string {
	if flagChanged && flagValue != "" {
		return flagValue
	}
	for _, name := range logLevelEnvVars {
		if lvl := os.Getenv(name); lvl != "" {
			return lvl
		}
	}
	return DefaultLogLevel
}

// GetLogger returns the configured logger.
func GetLogger() *logrus.Logger {
	return logger
}
