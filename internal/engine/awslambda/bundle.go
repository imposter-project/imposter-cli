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

package awslambda

import (
	"archive/zip"
	"bytes"
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/fileutil"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (p *LambdaProvider) Bundle(configDir string, dest string, pluginFiles []string) error {
	deploymentPackage, err := CreateDeploymentPackage(p.Version, configDir, p.Architecture, pluginFiles...)
	if err != nil {
		return fmt.Errorf("failed to create bundle: %v", err)
	}

	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("destination bundle file already exists: %s", dest)
	}

	err = os.WriteFile(dest, *deploymentPackage, 0644)
	if err != nil {
		return fmt.Errorf("error writing bundle file: %s: %v", dest, err)
	}
	return nil
}

// CreateDeploymentPackage assembles the AWS Lambda zip for the given engine
// version, embedding the configuration directory contents. arch selects the
// underlying binary's CPU architecture (Go-style: "amd64" or "arm64") for
// engine flavours whose binaries are arch-specific (the native engine);
// callers may pass "" to fall back to DefaultLambdaArch.
//
// Optional pluginFiles are included under the plugins directory within the
// package, with executable file modes, ready for the Lambda engine to load
// (IMPOSTER_EXTERNAL_PLUGINS must be enabled on the function).
func CreateDeploymentPackage(version string, dir string, arch string, pluginFiles ...string) (*[]byte, error) {
	binaryPath, err := checkOrDownloadBinary(version, arch)
	if err != nil {
		return nil, err
	}
	local, err := fileutil.ListFiles(dir, false)
	if err != nil {
		return nil, err
	}
	pkg, err := addFilesToZip(binaryPath, local, pluginFiles)
	if err != nil {
		return nil, err
	}
	logger.Debug("created deployment package")
	contents := pkg.Bytes()
	return &contents, nil
}

// pluginFileMode is the file mode applied to plugin binaries added to the
// deployment package, so that the Lambda runtime can execute them.
const pluginFileMode = 0755

func addFilesToZip(zipPath string, files []string, pluginFiles []string) (*bytes.Buffer, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source zip: %s: %v", zipPath, err)
	}
	defer zr.Close()

	dst := new(bytes.Buffer)
	zw := zip.NewWriter(dst)

	// copy existing
	for _, zipItem := range zr.File {
		zipItemReader, err := zipItem.OpenRaw()
		if err != nil {
			return nil, err
		}
		header := zipItem.FileHeader

		// work-around for https://github.com/golang/go/issues/54801
		if strings.HasSuffix(header.Name, "/") {
			continue
		}
		targetItem, err := zw.CreateRaw(&header)
		_, err = io.Copy(targetItem, zipItemReader)
		if err != nil {
			return nil, fmt.Errorf("failed to copy zip item: %s: %v", header.Name, err)
		}
	}

	logger.Infof("bundling %d files from workspace", len(files))
	configNames := make(map[string]bool)
	for _, localFile := range files {
		logger.Tracef("bundling %s", localFile)
		// filepath.ToSlash for Windows hosts, where local paths use backslashes
		baseName := filepath.ToSlash(filepath.Base(localFile))
		if configNames[baseName] {
			return nil, fmt.Errorf("duplicate file name in configuration directory: %s", baseName)
		}
		configNames[baseName] = true
		f, err := zw.Create(path.Join("config", baseName))
		if err != nil {
			return nil, err
		}
		contents, err := fileutil.ReadFile(localFile)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(*contents); err != nil {
			return nil, err
		}
	}

	if len(pluginFiles) > 0 {
		logger.Infof("bundling %d plugin(s)", len(pluginFiles))
	}
	pluginNames := make(map[string]bool)
	for _, pluginFile := range pluginFiles {
		logger.Tracef("bundling plugin %s", pluginFile)
		// filepath.ToSlash for Windows hosts, where local paths use backslashes
		baseName := filepath.ToSlash(filepath.Base(pluginFile))
		if pluginNames[baseName] {
			return nil, fmt.Errorf("duplicate plugin file name in bundle: %s", baseName)
		}
		pluginNames[baseName] = true
		header := &zip.FileHeader{
			Name:   path.Join("plugins", baseName),
			Method: zip.Deflate,
		}
		header.SetMode(pluginFileMode)
		f, err := zw.CreateHeader(header)
		if err != nil {
			return nil, fmt.Errorf("failed to add plugin to bundle: %s: %v", pluginFile, err)
		}
		contents, err := fileutil.ReadFile(pluginFile)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(*contents); err != nil {
			return nil, err
		}
	}

	// close explicitly so that a failure to finalise the archive is not
	// silently swallowed, producing a corrupt deployment package
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("failed to finalise zip archive: %v", err)
	}
	return dst, nil
}
