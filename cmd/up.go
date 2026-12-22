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
	"fmt"
	config2 "github.com/imposter-project/imposter-cli/internal/config"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/fileutil"
	"github.com/imposter-project/imposter-cli/internal/impostermodel"
	"github.com/imposter-project/imposter-cli/internal/plugin"
	"github.com/imposter-project/imposter-cli/internal/stringutil"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

var upFlags = struct {
	deduplicate         string
	engineType          string
	engineVersion       string
	forcePull           bool
	port                int
	restartOnChange     bool
	scaffoldMissing     bool
	enablePlugins       bool
	ensurePlugins       bool
	enableFileCache     bool
	environment         []string
	dirMounts           []string
	recursiveConfigScan bool
	debugMode           bool
	debugHost           string
	detach              string
	logFile             string
	idFile              string
}{}

// upCmd represents the up command
var upCmd = &cobra.Command{
	Use:   "up [CONFIG_DIR]",
	Short: "Start live mocks of APIs",
	Long: `Starts a live mock of your APIs, using their Imposter configuration.

If CONFIG_DIR is not specified, the current working directory is used.`,
	Args: cobra.RangeArgs(0, 1),
	Run: func(cmd *cobra.Command, args []string) {
		debugHost, err := applyDebugOptions(upFlags.debugMode, upFlags.debugHost, cmd.Flags().Changed("debug-host"))
		if err != nil {
			logger.Fatal(err)
		}

		injectExplicitEnvironment(upFlags.environment)

		var configDir string
		if len(args) == 0 {
			configDir, _ = os.Getwd()
		} else {
			configDir, _ = filepath.Abs(args[0])
		}
		if err := config2.ValidateConfigExists(configDir); err != nil {
			if !upFlags.scaffoldMissing {
				logger.Fatal(err)
			}
			logger.Infof("scaffolding Imposter configuration files")
			impostermodel.Create(configDir, false, false, impostermodel.ScriptEngineNone, true)
		}

		// Search for CLI config files in the mock config dir.
		config2.MergeCliConfigIfExists(configDir)

		pullPolicy := resolvePullPolicy(upFlags.forcePull)

		engineType := engine.GetConfiguredTypeWithVersion(upFlags.engineType, upFlags.engineVersion)
		lib := engine.GetLibrary(engineType)

		var version string
		if !lib.IsSealedDistro() {
			// only resolve version if not a sealed distro, to avoid prefs write
			version = engine.GetConfiguredVersion(engineType, upFlags.engineVersion, pullPolicy != engine.PullAlways)

			// only ensure (and potentially fetch) default plugins if not a sealed distro
			if upFlags.ensurePlugins && lib.ShouldEnsurePlugins() {
				_, err := plugin.EnsureConfiguredPlugins(engineType, version)
				if err != nil {
					logger.Fatal(err)
				}
			}
		}

		startOptions := engine.StartOptions{
			Port:            upFlags.port,
			Version:         version,
			PullPolicy:      pullPolicy,
			LogLevel:        config2.Config.LogLevel,
			ReplaceRunning:  true,
			Deduplicate:     upFlags.deduplicate,
			EnablePlugins:   upFlags.enablePlugins,
			EnableFileCache: upFlags.enableFileCache,
			Environment:     buildStartEnvironment(upFlags.environment),
			DirMounts:       upFlags.dirMounts,
			DebugMode:       upFlags.debugMode,
			DebugHost:       debugHost,
		}
		restartOnChange := applyDetachOptions(&startOptions, engineType, upFlags.detach, upFlags.logFile, upFlags.idFile, upFlags.restartOnChange)

		start(&lib, startOptions, configDir, restartOnChange)
	},
}

// applyDebugOptions validates the debug bind address and emits warnings before
// any engine provisioning takes place.
func applyDebugOptions(debugMode bool, debugHost string, debugHostChanged bool) (string, error) {
	if debugHost == "" && !debugHostChanged {
		debugHost = engine.DefaultDebugHost
	}
	ip := net.ParseIP(debugHost)
	if ip == nil {
		return "", fmt.Errorf("invalid --debug-host %q: must be an IP address", debugHost)
	}

	if !debugMode {
		if debugHostChanged {
			logger.Warn("--debug-host is ignored without --debug-mode")
		}
		return debugHost, nil
	}

	if !ip.IsLoopback() {
		address := net.JoinHostPort(debugHost, strconv.Itoa(engine.DefaultDebugPort))
		logger.Warnf("JVM debug agent will listen on %s without authentication; only use this on trusted networks", address)
	}
	return debugHost, nil
}

// resolvePullPolicy maps a 'force pull' flag to the pull policy used to
// provision the engine. Forcing a pull re-fetches the engine image or
// binary even if it is already cached.
func resolvePullPolicy(forcePull bool) engine.PullPolicy {
	if forcePull {
		return engine.PullAlways
	}
	return engine.PullIfNotPresent
}

// applyDetachOptions resolves the detach-related flags onto startOptions
// and returns the (possibly disabled) auto-restart setting. Auto-restart
// is incompatible with detaching because the config-dir watcher lives in
// the foreground CLI process, which exits once the mock is backgrounded.
func applyDetachOptions(startOptions *engine.StartOptions, engineType engine.EngineType, detach string, logFile string, idFile string, restartOnChange bool) bool {
	switch detach {
	case "":
		if idFile != "" {
			logger.Warn("--id-file is ignored without --detach")
		}
		return restartOnChange
	case "healthy":
		startOptions.Detach = engine.DetachHealthy
	case "now":
		startOptions.Detach = engine.DetachNow
	default:
		logger.Fatalf("invalid --detach mode %q (valid: healthy, now)", detach)
	}

	startOptions.DetachIdFile = idFile

	if restartOnChange {
		logger.Warn("--auto-restart is not supported with --detach; auto-restart disabled")
		restartOnChange = false
	}

	if engine.IsDockerEngine(engineType) {
		if logFile != "" {
			logger.Warn("--log-file is ignored for the docker engine; use 'docker logs' instead")
		}
	} else if logFile != "" {
		startOptions.DetachLog, _ = filepath.Abs(logFile)
	} else {
		detachLog, err := engine.DefaultDetachLogPath(startOptions.Port)
		if err != nil {
			logger.Fatal(err)
		}
		startOptions.DetachLog = detachLog
	}
	return restartOnChange
}

func init() {
	upCmd.Flags().StringVarP(&upFlags.engineType, "engine-type", "t", "", "Imposter engine type (valid: docker,native,jvm - default \"docker\")")
	upCmd.Flags().StringVarP(&upFlags.engineVersion, "version", "v", "", "Imposter engine version, e.g. \"5.21.3\", \"4\" or \"5\" (latest of that engine line) or \"latest\" (default \"latest\")")
	upCmd.Flags().IntVarP(&upFlags.port, "port", "p", 8080, "Port on which to listen")
	upCmd.Flags().BoolVar(&upFlags.forcePull, "pull", false, "Force engine pull, even if the engine image or binary is already cached")
	upCmd.Flags().BoolVar(&upFlags.restartOnChange, "auto-restart", true, "Automatically restart when config dir contents change")
	upCmd.Flags().BoolVarP(&upFlags.scaffoldMissing, "scaffold", "s", false, "Scaffold Imposter configuration for all OpenAPI and WSDL files")
	upCmd.Flags().StringVar(&upFlags.deduplicate, "deduplicate", "", "Override deduplication ID for replacement of containers")
	upCmd.Flags().BoolVar(&upFlags.enablePlugins, "enable-plugins", true, "Enable plugins")
	upCmd.Flags().BoolVar(&upFlags.ensurePlugins, "install-default-plugins", true, "Install missing default plugins")
	upCmd.Flags().BoolVar(&upFlags.enableFileCache, "enable-file-cache", true, "Enable file cache")
	upCmd.Flags().StringArrayVarP(&upFlags.environment, "env", "e", []string{}, "Explicit environment variables to set")
	upCmd.Flags().StringArrayVar(&upFlags.dirMounts, "mount-dir", []string{}, "(Docker engine type only) Extra directory bind-mounts in the form HOST_PATH:CONTAINER_PATH (e.g. $HOME/somedir:/opt/imposter/somedir) or simply HOST_PATH, which will mount the directory at /opt/imposter/<dir>")
	upCmd.Flags().BoolVarP(&upFlags.recursiveConfigScan, "recursive-config-scan", "r", false, "Scan for config files in subdirectories")
	upCmd.Flags().BoolVar(&upFlags.debugMode, "debug-mode", false, fmt.Sprintf("Enable JVM debug mode (unauthenticated) on port %v, loopback only by default", engine.DefaultDebugPort))
	upCmd.Flags().StringVar(&upFlags.debugHost, "debug-host", engine.DefaultDebugHost, "IP address for the JVM debug listener and Docker debug-port publishing (only with --debug-mode; non-loopback addresses warn)")
	upCmd.Flags().StringVarP(&upFlags.detach, "detach", "d", "", "Run the mock in the background and return control to the terminal. Optional mode: 'healthy' (default, wait for the healthcheck before detaching) or 'now' (detach immediately)")
	upCmd.Flags().Lookup("detach").NoOptDefVal = "healthy"
	upCmd.Flags().StringVar(&upFlags.logFile, "log-file", "", "(Process engine types only) File to write detached mock logs to (default ~/.imposter/logs/imposter-<port>.log)")
	upCmd.Flags().StringVar(&upFlags.idFile, "id-file", "", "(Detach mode only) File to write the started mock ID to (plaintext, no newline)")
	registerEngineTypeCompletions(upCmd)
	rootCmd.AddCommand(upCmd)
}

func injectExplicitEnvironment(cliEnvArgs []string) {
	for _, env := range cliEnvArgs {
		envParts := strings.Split(env, "=")
		if len(envParts) > 1 {
			_ = os.Setenv(envParts[0], envParts[1])
		}
	}
	if upFlags.recursiveConfigScan {
		_ = os.Setenv("IMPOSTER_CONFIG_SCAN_RECURSIVE", "true")
	}
}

func buildStartEnvironment(cliEnvArgs []string) []string {
	env := append([]string{}, cliEnvArgs...)

	// include environment variables from CLI config file, under the 'env' key, such as:
	// ```yaml
	// env:
	//   IMPOSTER_FOO: bar
	//   IMPOSTER_BAZ: qux
	// ```
	for k, v := range viper.GetStringMapString("env") {
		envKey := strings.ToUpper(k)
		// environment variables passed as command-line arguments take precedence
		// over those in the config file
		if !stringutil.ContainsPrefix(env, envKey+"=") {
			env = append(env, envKey+"="+v)
		}
	}

	return env
}

func start(lib *engine.EngineLibrary, startOptions engine.StartOptions, configDir string, restartOnChange bool) {
	provider := (*lib).GetProvider(startOptions.Version)
	mockEngine := provider.Build(configDir, startOptions)

	wg := &sync.WaitGroup{}
	var interrupted atomic.Bool

	if startOptions.IsDetached() {
		// DetachHealthy still traps Ctrl+C so an abort during the
		// healthcheck wait stops the mock; DetachNow returns immediately
		// so there is nothing to interrupt.
		if startOptions.Detach == engine.DetachHealthy {
			trapExit(mockEngine, wg, &interrupted)
		}
		if !mockEngine.Start(wg) {
			// on a healthcheck timeout the engine has already stopped the
			// mock it started; exit non-zero so the failed start is
			// visible. A false return with interrupted set means the wait
			// was aborted (e.g. Ctrl+C), which is a clean shutdown.
			if !interrupted.Load() {
				os.Exit(1)
			}
			return
		}
		printDetachSummary(mockEngine, startOptions)
		return
	}

	trapExit(mockEngine, wg, &interrupted)
	success := mockEngine.Start(wg)

	if !success {
		// wait for any in-progress cleanup (the engine stops a mock that
		// timed out; Ctrl+C triggers StopImmediately) to finish before
		// returning, so we never leak a running mock.
		wg.Wait()
		if !interrupted.Load() {
			os.Exit(1)
		}
		return
	}

	if restartOnChange {
		dirUpdated := fileutil.WatchDir(configDir)
		go func() {
			for {
				<-dirUpdated
				logger.Infof("detected change in: %v - triggering restart", configDir)
				mockEngine.Restart(wg)
			}
		}()
	}

	wg.Wait()
	logger.Debug("shutting down")
}

func printDetachSummary(mockEngine engine.MockEngine, startOptions engine.StartOptions) {
	id := mockEngine.GetID()
	if startOptions.DetachIdFile != "" {
		if err := writeMockIDFile(startOptions.DetachIdFile, id); err != nil {
			logger.Warnf("failed to write mock ID to %s: %s", startOptions.DetachIdFile, err)
		}
	}
	logger.Infof("mock running in the background (id: %s, port: %d)", id, startOptions.Port)
	if startOptions.DetachLog != "" {
		logger.Infof("logs: %s", startOptions.DetachLog)
	}
	logger.Info("use 'imposter ls' to list running mocks, or 'imposter down' to stop them")
}

// writeMockIDFile writes the mock ID to path as plaintext with no trailing
// newline, so the file can be consumed directly by scripts.
func writeMockIDFile(path string, id string) error {
	return os.WriteFile(path, []byte(id), 0644)
}

// listen for an interrupt from the OS, then attempt engine cleanup.
// interrupted is set before cleanup begins so the caller can tell an
// abort apart from a healthcheck timeout once Start returns.
func trapExit(mockEngine engine.MockEngine, wg *sync.WaitGroup, interrupted *atomic.Bool) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		interrupted.Store(true)
		println()
		mockEngine.StopImmediately(wg)
	}()
}
