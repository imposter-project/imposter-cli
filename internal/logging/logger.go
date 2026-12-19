package logging

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// DefaultLogLevel is the log level used when neither the --log-level flag nor
// a log level environment variable is set.
const DefaultLogLevel = "debug"

// logLevelEnvVars are the environment variables consulted for the log level,
// in order of precedence.
var logLevelEnvVars = []string{"IMPOSTER_CLI_LOG_LEVEL", "LOG_LEVEL"}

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

// supportedLogLevels are the log levels the CLI accepts and passes to mock
// engines.
var supportedLogLevels = map[logrus.Level]string{
	logrus.TraceLevel: "trace",
	logrus.DebugLevel: "debug",
	logrus.InfoLevel:  "info",
	logrus.WarnLevel:  "warn",
	logrus.ErrorLevel: "error",
}

// ResolveLogLevel returns the effective log level. An explicitly passed flag
// value takes precedence, followed by the IMPOSTER_CLI_LOG_LEVEL and LOG_LEVEL
// environment variables, then DefaultLogLevel. The result is always one of
// the supported levels, in lower case; see NormaliseLogLevel.
func ResolveLogLevel(flagValue string, flagChanged bool) string {
	if flagChanged && strings.TrimSpace(flagValue) != "" {
		return NormaliseLogLevel(flagValue)
	}
	for _, name := range logLevelEnvVars {
		if lvl := strings.TrimSpace(os.Getenv(name)); lvl != "" {
			return NormaliseLogLevel(lvl)
		}
	}
	return DefaultLogLevel
}

// NormaliseLogLevel returns the supported level, in lower case, that lvl
// names, ignoring case and surrounding whitespace and accepting "warning" for
// "warn". An unrecognised or unsupported level yields DefaultLogLevel.
func NormaliseLogLevel(lvl string) string {
	parsed, err := logrus.ParseLevel(strings.TrimSpace(lvl))
	if err != nil {
		return DefaultLogLevel
	}
	if name, ok := supportedLogLevels[parsed]; ok {
		return name
	}
	return DefaultLogLevel
}

// GetLogger returns the configured logger.
func GetLogger() *logrus.Logger {
	return logger
}
