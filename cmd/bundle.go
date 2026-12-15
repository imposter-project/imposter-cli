/*
Copyright © 2023 Pete Cornish <outofcoffee@gmail.com>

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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	config2 "github.com/imposter-project/imposter-cli/internal/config"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/engine/awslambda"
	library2 "github.com/imposter-project/imposter-cli/internal/library"
	"github.com/imposter-project/imposter-cli/internal/plugin"
	"github.com/spf13/cobra"
)

var bundleFlags = struct {
	engineType     string
	engineVersion  string
	output         string
	architecture   string
	includePlugins bool
}{}

// bundleCmd represents the bundle command
var bundleCmd = &cobra.Command{
	Use:   "bundle [CONFIG_DIR]",
	Short: "Bundle configuration and mock engine",
	Long: `Bundles the mock engine and configuration into a single file,
appropriate for the specified engine type.

For example, a Docker image for the Docker engine type, or a ZIP file
for the AWS Lambda engine type.

If CONFIG_DIR is not specified, the current working directory is used.`,
	Args: cobra.RangeArgs(0, 1),
	Run: func(cmd *cobra.Command, args []string) {
		var configDir string
		if len(args) == 0 {
			configDir, _ = os.Getwd()
		} else {
			configDir, _ = filepath.Abs(args[0])
		}
		if err := config2.ValidateConfigExists(configDir); err != nil {
			logger.Fatal(err)
		}

		// Search for CLI config files in the mock config dir.
		config2.MergeCliConfigIfExists(configDir)

		engineType := engine.GetConfiguredTypeWithVersion(bundleFlags.engineType, bundleFlags.engineVersion)
		lib := engine.GetLibrary(engineType)

		if lib.IsSealedDistro() {
			logger.Fatal("cannot bundle a sealed distribution")
		}

		includePlugins, err := shouldBundlePlugins(engineType, bundleFlags.includePlugins, cmd.Flags().Changed("include-plugins"))
		if err != nil {
			logger.Fatal(err)
		}

		version := engine.GetConfiguredVersion(engineType, bundleFlags.engineVersion, true)

		includePlugins, err = adjustLambdaPluginInclusion(engineType, version, includePlugins, cmd.Flags().Changed("include-plugins"))
		if err != nil {
			logger.Fatal(err)
		}

		var pluginFiles []string
		if includePlugins {
			pluginFiles, err = bundlePlugins(engineType, version)
			if err != nil {
				logger.Fatal(err)
			}
		}

		bundle(&lib, version, configDir, getBundleDest(engineType), pluginFiles)
	},
}

// shouldBundlePlugins resolves whether configured plugins should be bundled
// into the package, given the value of the --include-plugins flag and whether
// it was explicitly specified by the user.
//
// Plugins are included by default for engine types that support them. For
// unsupported engine types the flag is silently ignored, unless the user
// explicitly asked for plugins, which is an error.
func shouldBundlePlugins(engineType engine.EngineType, includeFlag bool, flagExplicit bool) (bool, error) {
	supported := engine.IsDockerEngine(engineType) || engineType == engine.EngineTypeAwsLambda
	if supported {
		return includeFlag, nil
	}
	if flagExplicit && includeFlag {
		return false, fmt.Errorf("--include-plugins is not supported for the %s engine type", engineType)
	}
	return false, nil
}

// adjustLambdaPluginInclusion refines plugin inclusion for the awslambda
// engine type based on the concrete engine version: only the native
// (imposter-go) 5.x flavour loads plugins from the deployment package,
// while the JVM flavour (which 'latest' resolves to) does not.
//
// When inclusion resulted from the default and the flavour cannot load
// plugins, a warning is logged and plugins are excluded, so that the
// common `bundle -t awslambda` invocation still produces a working
// package. An explicit request for plugins on such a version is an error.
func adjustLambdaPluginInclusion(engineType engine.EngineType, version string, includePlugins bool, flagExplicit bool) (bool, error) {
	if engineType != engine.EngineTypeAwsLambda || !includePlugins {
		return includePlugins, nil
	}
	if awslambda.SupportsBundledPlugins(version) {
		return true, nil
	}
	if flagExplicit {
		return false, fmt.Errorf("bundling plugins for the awslambda engine type requires a 5.x engine version using the native runtime; version %s does not support external plugins", version)
	}
	logger.Warnf("not bundling configured plugins: engine version %s for the awslambda engine type uses the JVM runtime, which does not support external plugins (use version 5 or later)", version)
	return false, nil
}

// bundlePlugins installs any missing plugins configured in the current
// configuration context (e.g. imposter-project.yaml) and returns the local
// file paths of all configured plugins, for inclusion in the bundle.
//
// For the awslambda engine type plugins are downloaded in native form for
// the Linux target platform of the deployment package, rather than for
// the host machine.
func bundlePlugins(engineType engine.EngineType, version string) ([]string, error) {
	plugins := plugin.ConfiguredPlugins()
	if len(plugins) == 0 {
		logger.Info("no plugins configured - nothing to bundle")
		return nil, nil
	}

	logger.Infof("bundling %d plugin(s): %v", len(plugins), plugins)

	if engineType == engine.EngineTypeAwsLambda {
		return bundlePluginsForLambda(plugins, version)
	}

	if _, err := plugin.EnsurePlugins(plugins, engineType, version, false); err != nil {
		return nil, err
	}

	var pluginFiles []string
	for _, pluginName := range plugins {
		_, localPath, err := plugin.GetPluginLocalPath(pluginName, engineType, version)
		if err != nil {
			return nil, err
		}
		pluginFiles = append(pluginFiles, localPath)
	}
	return pluginFiles, nil
}

// bundlePluginsForLambda ensures each plugin is downloaded for the Lambda
// target platform (Linux, matching the bundle architecture) and returns
// the local file paths, for inclusion in the deployment package.
func bundlePluginsForLambda(plugins []string, version string) ([]string, error) {
	arch := bundleFlags.architecture
	if arch == "" {
		arch = awslambda.DefaultLambdaArch
	}
	targetPlatform := plugin.Platform{OS: "linux", Arch: arch}

	var pluginFiles []string
	for _, pluginName := range plugins {
		localPath, err := plugin.EnsurePluginForPlatform(pluginName, version, targetPlatform)
		if err != nil {
			if errors.Is(err, library2.ErrNotFound) {
				// plugin names from global or project config may only exist
				// for other engine types; skip rather than fail the bundle
				logger.Warnf("no native build for Linux/%s of plugin %s version %s - skipping (is it a JVM engine plugin?)",
					targetPlatform.Arch, pluginName, version)
				continue
			}
			return nil, fmt.Errorf("error obtaining plugin %s for %s/%s: %v", pluginName, targetPlatform.OS, targetPlatform.Arch, err)
		}
		pluginFiles = append(pluginFiles, localPath)
	}

	if len(pluginFiles) == 0 {
		return nil, nil
	}

	logger.Infof("plugins bundled into the deployment package's plugins directory; set the IMPOSTER_EXTERNAL_PLUGINS environment variable to true on the Lambda function to enable them")
	return pluginFiles, nil
}

func init() {
	bundleCmd.Flags().StringVarP(&bundleFlags.output, "output", "o", "", "The destination to write the bundle to. If using the 'docker' engine type, this must be a valid image name. Otherwise, this must be a path to a writeable file. If not specified, a name is generated.")
	bundleCmd.Flags().StringVarP(&bundleFlags.engineType, "engine-type", "t", "", "Imposter engine type (valid: awslambda,docker,jvm)")
	bundleCmd.Flags().StringVarP(&bundleFlags.engineVersion, "version", "v", "", "Imposter engine version, e.g. \"5.21.3\", \"4\" or \"5\" (latest of that engine line) or \"latest\" (default \"latest\")")
	bundleCmd.Flags().StringVarP(&bundleFlags.architecture, "architecture", "a", awslambda.DefaultLambdaArch, "Target CPU architecture for the awslambda engine bundle (amd64 or arm64). Ignored by other engine types.")
	bundleCmd.Flags().BoolVar(&bundleFlags.includePlugins, "include-plugins", true, "Include the plugins configured in the project configuration file in the bundle, installing any that are missing first. Supported for the docker engine types and awslambda with a 5.x engine version. For awslambda, plugins are downloaded for the Linux target architecture and bundled under the plugins directory; set IMPOSTER_EXTERNAL_PLUGINS=true on the Lambda function to enable them.")

	_ = bundleCmd.MarkFlagRequired("engine-type")
	registerEngineTypeCompletions(bundleCmd, engine.EngineTypeAwsLambda)
	rootCmd.AddCommand(bundleCmd)
}

func getBundleDest(engineType engine.EngineType) string {
	var dest string
	if bundleFlags.output != "" {
		dest = bundleFlags.output
	} else {
		if engineType == engine.EngineTypeDockerCore ||
			engineType == engine.EngineTypeDockerAll ||
			engineType == engine.EngineTypeDockerDistroless {

			imageTag := time.Now().Format("20060102150405")
			dest = "imposter-bundle:" + imageTag

		} else {
			temp, err := os.CreateTemp(os.TempDir(), "imposter-bundle-*.zip")
			if err != nil {
				logger.Fatal(fmt.Errorf("failed to create temporary file: %w", err))
			}
			dest = temp.Name()
			_ = os.Remove(dest)
		}
	}
	return dest
}

func bundle(lib *engine.EngineLibrary, version string, configDir string, dest string, pluginFiles []string) {
	provider := (*lib).GetProvider(version)
	if lambdaProv, ok := provider.(*awslambda.LambdaProvider); ok {
		lambdaProv.Architecture = bundleFlags.architecture
	}
	logger.Debugf("creating %s bundle %s using version %s", provider.GetEngineType(), configDir, version)

	err := provider.Provide(engine.PullIfNotPresent)
	if err != nil {
		logger.Fatal(err)
	}

	err = provider.Bundle(configDir, dest, pluginFiles)
	if err != nil {
		logger.Fatal(err)
	}
	logger.Infof("created %s bundle: %s", provider.GetEngineType(), dest)
}
