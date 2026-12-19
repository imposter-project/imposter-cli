package plugin

import (
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/engine"
	library2 "github.com/imposter-project/imposter-cli/internal/library"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"text/template"
)

type pluginFileTemplate struct {
	PluginName string
	Ext        string
	OS         string
	Arch       string
}

// Platform identifies a target operating system and CPU architecture,
// for cases where plugin files are downloaded for a machine other than
// the host (e.g. bundling Linux plugins into an AWS Lambda ZIP on macOS).
type Platform struct {
	OS   string
	Arch string
}

// HostPlatform returns the platform of the machine running the CLI.
func HostPlatform() Platform {
	return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
}

// GetPluginLocalPath returns the plugin file name and the
// local file path for the specified plugin name, engine type, and version.
func GetPluginLocalPath(
	pluginName string,
	engineType engine.EngineType,
	version string,
) (fileName string, localPath string, err error) {
	return getPluginLocalPath(pluginName, engineType, version, HostPlatform())
}

// GetPluginLocalPathForPlatform returns the plugin file name and the local
// file path for the specified plugin name and version, targeting a specific
// platform using the native (imposter-go-plugins) plugin format.
//
// Cross-platform plugin files are cached in a platform-specific
// subdirectory of the versioned plugin directory, so that artefacts
// downloaded for a bundle never collide with host-targeted plugins.
func GetPluginLocalPathForPlatform(
	pluginName string,
	version string,
	platform Platform,
) (fileName string, localPath string, err error) {
	return getPluginLocalPath(pluginName, engine.EngineTypeNative, version, platform)
}

func getPluginLocalPath(
	pluginName string,
	engineType engine.EngineType,
	version string,
	platform Platform,
) (fileName string, localPath string, err error) {
	pluginDir, err := EnsurePluginDir(version)
	if err != nil {
		return "", "", err
	}

	if platform != HostPlatform() {
		pluginDir = filepath.Join(pluginDir, fmt.Sprintf("%s_%s", platform.OS, platform.Arch))
		if err := ensurePluginDirExists(pluginDir); err != nil {
			return "", "", err
		}
	}

	fileName, err = getPluginFileName(engineType, pluginName, false, platform)
	if err != nil {
		return "", "", fmt.Errorf("error determining plugin local file name for %s: %s", engineType, err)
	}

	localPath = filepath.Join(pluginDir, fileName)
	return fileName, localPath, err
}

// getPluginRemoteFileName returns the remote file name for the specified plugin
func getPluginRemoteFileName(engineType engine.EngineType, pluginName string, platform Platform) (string, error) {
	fileName, err := getPluginFileName(engineType, pluginName, true, platform)
	if err != nil {
		return "", fmt.Errorf("error determining plugin remote file name for %s: %s", engineType, err)
	}
	return fileName, nil
}

// isValidPluginFile checks if the given file path is a valid plugin file
// for the specified engine type. It returns true if valid, along with the plugin name.
func isValidPluginFile(candidateFilePath string, engineType engine.EngineType) (bool, string) {
	pluginConfig := determinePluginConfig(engineType)

	for _, ext := range pluginConfig.extensions {
		tmpl, err := template.New("pluginPattern").Parse(pluginConfig.localFileTemplate)
		if err != nil {
			continue
		}
		tmplData := pluginFileTemplate{
			PluginName: "PLUGINNAME_PLACEHOLDER",
			Ext:        ext,
			OS:         runtime.GOOS,
			Arch:       runtime.GOARCH,
		}
		var patternBuilder strings.Builder
		if err = tmpl.Execute(&patternBuilder, tmplData); err != nil {
			continue
		}

		fileBasePattern := regexp.QuoteMeta(patternBuilder.String())
		fileBasePattern = strings.ReplaceAll(fileBasePattern, "PLUGINNAME_PLACEHOLDER", "([a-zA-Z0-9_-]+)")
		fileBasePattern = "^" + fileBasePattern + "$"

		matched, err := regexp.Compile(fileBasePattern)
		if err == nil {
			matchedFile := matched.FindStringSubmatch(candidateFilePath)
			if len(matchedFile) > 1 {
				return true, matchedFile[1]
			}
		}
	}
	return false, ""
}

// validPluginNamePattern constrains plugin names to a safe character set.
// It matches the pattern used to recognise installed plugin files, and
// prevents names sourced from configuration from escaping the plugin
// directory via path separators or '..' when interpolated into file
// paths and download URLs.
var validPluginNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// validatePluginName rejects plugin names that would yield unsafe local
// file paths or remote URLs.
func validatePluginName(pluginName string) error {
	if !validPluginNamePattern.MatchString(pluginName) {
		return fmt.Errorf("invalid plugin name: %s (must match %s)", pluginName, validPluginNamePattern.String())
	}
	return nil
}

// getPluginFileName returns the plugin file name based on the engine type and plugin name.
func getPluginFileName(engineType engine.EngineType, pluginName string, remote bool, platform Platform) (string, error) {
	pluginConfig := determinePluginConfig(engineType)
	switch len(pluginConfig.extensions) {
	case 0:
		return "", fmt.Errorf("plugin extensions not specified for engine type: %s", string(engineType))

	case 1:
		if err := validatePluginName(pluginName); err != nil {
			return "", err
		}
		fileName := buildPluginFileName(pluginConfig, pluginName, pluginConfig.extensions[0], remote, platform)
		return fileName, nil

	default:
		// Multiple extensions are supported, so we need to check the plugin name
		if strings.Contains(pluginName, ":") {
			// The format is indicated by the presence of a colon in the plugin name.
			// JVM/Docker archive format plugins use .zip extension, supported in JVM/Docker engine since v3.35.0,
			// as well as the default .jar extension.
			for _, ext := range pluginConfig.extensions {
				extAsSuffix := ":" + ext[1:]
				if strings.HasSuffix(pluginName, extAsSuffix) {
					trimmedPluginName := strings.TrimSuffix(pluginName, extAsSuffix)
					if err := validatePluginName(trimmedPluginName); err != nil {
						return "", err
					}
					fileName := buildPluginFileName(pluginConfig, trimmedPluginName, ext, remote, platform)
					return fileName, nil
				}
			}
			return "", fmt.Errorf("no matching plugin extension found for engine type: %s and plugin name: %s", string(engineType), pluginName)

		} else {
			// use the default extension
			if err := validatePluginName(pluginName); err != nil {
				return "", err
			}
			fileName := buildPluginFileName(pluginConfig, pluginName, pluginConfig.extensions[0], remote, platform)
			return fileName, nil
		}
	}
}

// buildPluginFileName builds the plugin file name based on the file name template
func buildPluginFileName(
	pluginConfig pluginConfiguration,
	pluginName string,
	ext string,
	remote bool,
	platform Platform,
) string {
	var fileTemplate string
	if remote {
		fileTemplate = pluginConfig.remoteFileTemplate
	} else {
		fileTemplate = pluginConfig.localFileTemplate
	}
	tmpl, err := template.New("pluginFileName").Parse(fileTemplate)
	if err != nil {
		panic(fmt.Errorf("error parsing plugin file name template: %s", err))
	}

	tmplData := pluginFileTemplate{
		PluginName: pluginName,
		Ext:        ext,
		OS:         platform.OS,
		Arch:       platform.Arch,
	}
	var fileNameBuilder strings.Builder
	if err = tmpl.Execute(&fileNameBuilder, tmplData); err != nil {
		panic(fmt.Errorf("error executing plugin file name template: %s", err))
	}
	fileName := fileNameBuilder.String()
	logger.Tracef("plugin file name [remote=%v]: %s", remote, fileName)
	return fileName
}

func ensurePluginDirExists(dir string) error {
	// use the shared helper so the mode matches other plugin directories
	return library2.EnsureDir(dir)
}
