package plugin

import (
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/logging"
	"github.com/imposter-project/imposter-cli/internal/stringutil"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
	"strings"
)

type PluginMetadata struct {
	Name       string
	EngineType engine.EngineType
	Version    string
}

var logger = logging.GetLogger()

func EnsurePlugins(plugins []string, engineType engine.EngineType, version string, saveDefault bool) (int, error) {
	logger.Tracef("ensuring %d plugins: %v", len(plugins), plugins)
	if len(plugins) == 0 {
		return 0, nil
	}
	for _, plugin := range plugins {
		err := EnsurePlugin(plugin, engineType, version)
		if err != nil {
			return 0, fmt.Errorf("error ensuring plugin %s: %s", plugin, err)
		}
		logger.Debugf("plugin %s version %s is installed", plugin, version)
	}
	if saveDefault {
		err := addDefaultPlugins(plugins)
		if err != nil {
			logger.Warnf("error setting plugins as default: %s", err)
		}
	}
	return len(plugins), nil
}

// ConfiguredPlugins collects the plugin names from both the global CLI
// config, as well those within the current configuration context, such
// as config files within the working directory. The top-level 'plugins'
// key and the deprecated 'default.plugins' key are merged, and the
// resulting names are deduplicated.
func ConfiguredPlugins() []string {
	// this includes the config from the current configuration context,
	// not just the global CLI config file, so it includes any
	// configuration in the working directory
	plugins := viper.GetStringSlice(pluginsConfigKey)

	deprecated := viper.GetStringSlice(defaultPluginsConfigKey)
	if len(deprecated) > 0 {
		logger.Warnf("'default.plugins' config key is deprecated; use top-level 'plugins' instead")
		plugins = append(plugins, deprecated...)
	}

	var expanded []string
	for _, plugin := range plugins {
		// work-around for https://github.com/spf13/viper/issues/380
		if strings.Contains(plugin, ",") {
			expanded = append(expanded, strings.Split(plugin, ",")...)
		} else {
			expanded = append(expanded, plugin)
		}
	}
	plugins = stringutil.Unique(expanded)

	logger.Tracef("found %d configured plugin(s): %v", len(plugins), plugins)
	return plugins
}

// EnsureConfiguredPlugins installs the plugins from both the global CLI
// config, as well those within the current configuration context, such
// as config files within the working directory
func EnsureConfiguredPlugins(engineType engine.EngineType, version string) (int, error) {
	return EnsurePlugins(ConfiguredPlugins(), engineType, version, false)
}

func EnsurePlugin(pluginName string, engineType engine.EngineType, version string) error {
	_, localFilePath, err := GetPluginLocalPath(pluginName, engineType, version)
	if err != nil {
		return err
	}
	if _, err := os.Stat(localFilePath); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("unable to stat plugin file: %s: %s", localFilePath, err)
		}
	} else {
		logger.Tracef("plugin %s version %s already exists at: %s", pluginName, version, localFilePath)
		return nil
	}
	logger.Debugf("plugin %s version %s is not installed", pluginName, version)
	err = downloadPlugin(engineType, pluginName, version, HostPlatform())
	if err != nil {
		return err
	}
	return nil
}

// EnsurePluginForPlatform downloads the specified plugin for a target platform,
// using the native (imposter-go-plugins) plugin format, if it is not already
// cached locally, and returns the local file path of the plugin.
//
// It is used for cross-platform bundling, such as including Linux plugin
// binaries within an AWS Lambda deployment package created on another OS.
func EnsurePluginForPlatform(pluginName string, version string, platform Platform) (string, error) {
	_, localFilePath, err := GetPluginLocalPathForPlatform(pluginName, version, platform)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(localFilePath); err == nil {
		logger.Tracef("plugin %s version %s (%s/%s) already exists at: %s", pluginName, version, platform.OS, platform.Arch, localFilePath)
		return localFilePath, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("unable to stat plugin file: %s: %s", localFilePath, err)
	}

	logger.Debugf("plugin %s version %s for %s/%s is not cached", pluginName, version, platform.OS, platform.Arch)
	if err := downloadPlugin(engine.EngineTypeNative, pluginName, version, platform); err != nil {
		return "", err
	}
	return localFilePath, nil
}

// UninstallPlugins removes the specified plugins from disk and optionally
// from the default plugins configuration.
func UninstallPlugins(plugins []string, engineType engine.EngineType, version string, removeDefault bool) (int, error) {
	logger.Tracef("uninstalling %d plugins: %v", len(plugins), plugins)
	if len(plugins) == 0 {
		return 0, nil
	}

	var removed int
	for _, plugin := range plugins {
		wasInstalled, err := UninstallPlugin(plugin, engineType, version)
		if err != nil {
			return removed, fmt.Errorf("error uninstalling plugin %s: %s", plugin, err)
		}
		if wasInstalled {
			logger.Debugf("plugin %s version %s is uninstalled", plugin, version)
			removed++
		} else {
			logger.Debugf("plugin %s version %s was not installed", plugin, version)
		}
	}

	if removeDefault {
		err := removeDefaultPlugins(plugins)
		if err != nil {
			logger.Warnf("error removing plugins from default list: %s", err)
		}
	}

	return removed, nil
}

// UninstallPlugin removes a single plugin from disk, including any copies
// cached in platform-scoped subdirectories from cross-platform bundling.
// Returns true if the plugin was installed and removed, false if it wasn't installed.
func UninstallPlugin(pluginName string, engineType engine.EngineType, version string) (bool, error) {
	_, localFilePath, err := GetPluginLocalPath(pluginName, engineType, version)
	if err != nil {
		return false, err
	}

	// collect the host-targeted file, if present, plus any variants
	// downloaded into platform-scoped subdirectories (e.g. linux_arm64)
	var candidates []string
	if _, err := os.Stat(localFilePath); err == nil {
		candidates = append(candidates, localFilePath)
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("unable to stat plugin file: %s: %s", localFilePath, err)
	}

	pluginDir := filepath.Dir(localFilePath)
	fileName := filepath.Base(localFilePath)
	if entries, err := os.ReadDir(pluginDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			variant := filepath.Join(pluginDir, entry.Name(), fileName)
			if stat, err := os.Stat(variant); err == nil && !stat.IsDir() {
				candidates = append(candidates, variant)
			}
		}
	}

	if len(candidates) == 0 {
		logger.Debugf("plugin %s version %s is not installed at: %s", pluginName, version, localFilePath)
		return false, nil
	}

	for _, candidate := range candidates {
		if err := os.Remove(candidate); err != nil {
			return false, fmt.Errorf("failed to remove plugin file %s: %s", candidate, err)
		}
		logger.Infof("removed plugin %s version %s from: %s", pluginName, version, candidate)
	}
	return true, nil
}
