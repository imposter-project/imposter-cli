package plugin

import (
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"os"
	"path/filepath"
)

// List returns a list of available plugins for the specified engine type and version.
//
// Plugin files cached in platform-scoped subdirectories (downloaded for
// cross-platform bundling, e.g. Linux binaries for AWS Lambda packages)
// are included as well, deduplicated by plugin name.
func List(engineType engine.EngineType, version string) ([]PluginMetadata, error) {
	pluginDir, err := getFullPluginDir(version)
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			// no plugins have been installed for this version yet
			return nil, nil
		}
		return nil, fmt.Errorf("error reading plugin directory: %v: %v", pluginDir, err)
	}

	var available []PluginMetadata
	seen := make(map[string]bool)
	appendPlugin := func(pluginName string) {
		if seen[pluginName] {
			return
		}
		seen[pluginName] = true
		available = append(available, PluginMetadata{
			Name:       pluginName,
			EngineType: engineType,
			Version:    version,
		})
	}

	for _, file := range files {
		if file.IsDir() {
			// platform-scoped cache directory, e.g. linux_arm64
			nestedDir := filepath.Join(pluginDir, file.Name())
			nestedFiles, err := os.ReadDir(nestedDir)
			if err != nil {
				logger.Tracef("ignoring subdirectory: %s, cannot read: %v", nestedDir, err)
				continue
			}
			for _, nestedFile := range nestedFiles {
				if nestedFile.IsDir() {
					continue
				}
				if validPlugin, pluginName := isValidPluginFile(nestedFile.Name(), engineType); validPlugin {
					appendPlugin(pluginName)
				}
			}
			continue
		}
		if validPlugin, pluginName := isValidPluginFile(file.Name(), engineType); validPlugin {
			appendPlugin(pluginName)
		} else {
			logger.Tracef("ignoring file: %s, not a valid plugin file", file.Name())
		}
	}
	return available, nil
}

// ListVersionDirs returns the names of the versioned directories under
// the plugin base dir. This is only the list of versions, not fully qualified
// paths.
func ListVersionDirs() ([]string, error) {
	basePluginDir, err := getBasePluginDir()
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(basePluginDir)
	if err != nil {
		return nil, fmt.Errorf("error reading plugin base directory: %v: %v", basePluginDir, err)
	}
	var dirs []string
	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		dirs = append(dirs, file.Name())
	}
	return dirs, nil
}
