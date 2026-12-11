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
	"fmt"
	"os"
	"path/filepath"
	"time"

	config2 "github.com/imposter-project/imposter-cli/internal/config"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/engine/awslambda"
	"github.com/imposter-project/imposter-cli/internal/plugin"
	"github.com/spf13/cobra"
)

var bundleFlags = struct {
	engineType    string
	engineVersion string
	output        string
	architecture  string
	withPlugins   bool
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

		if bundleFlags.withPlugins && !engine.IsDockerEngine(engineType) {
			logger.Fatal("the --with-plugins flag is only supported for the docker engine type")
		}

		version := engine.GetConfiguredVersion(engineType, bundleFlags.engineVersion, true)

		var pluginFiles []string
		if bundleFlags.withPlugins {
			var err error
			pluginFiles, err = bundlePlugins(engineType, version)
			if err != nil {
				logger.Fatal(err)
			}
		}

		bundle(&lib, version, configDir, getBundleDest(engineType), pluginFiles)
	},
}

// bundlePlugins installs any missing plugins configured in the current
// configuration context (e.g. imposter-project.yaml) and returns the local
// file paths of all configured plugins, for inclusion in the bundle.
func bundlePlugins(engineType engine.EngineType, version string) ([]string, error) {
	plugins := plugin.ConfiguredPlugins()
	if len(plugins) == 0 {
		logger.Info("no plugins configured - nothing to bundle")
		return nil, nil
	}

	logger.Infof("bundling %d plugin(s): %v", len(plugins), plugins)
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

func init() {
	bundleCmd.Flags().StringVarP(&bundleFlags.output, "output", "o", "", "The destination to write the bundle to. If using the 'docker' engine type, this must be a valid image name. Otherwise, this must be a path to a writeable file. If not specified, a name is generated.")
	bundleCmd.Flags().StringVarP(&bundleFlags.engineType, "engine-type", "t", "", "Imposter engine type (valid: awslambda,docker,jvm)")
	bundleCmd.Flags().StringVarP(&bundleFlags.engineVersion, "version", "v", "", "Imposter engine version, e.g. \"5.21.3\", \"4\" or \"5\" (latest of that engine line) or \"latest\" (default \"latest\")")
	bundleCmd.Flags().StringVarP(&bundleFlags.architecture, "architecture", "a", awslambda.DefaultLambdaArch, "Target CPU architecture for the awslambda engine bundle (amd64 or arm64). Ignored by other engine types.")
	bundleCmd.Flags().BoolVar(&bundleFlags.withPlugins, "with-plugins", false, "Include the plugins configured in the project configuration file in the bundle. Any missing plugins are installed first. Only supported for the docker engine type.")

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
