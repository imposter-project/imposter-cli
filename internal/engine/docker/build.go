package docker

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/imposter-project/imposter-cli/internal/fileutil"
	"io"
	"os"
	"path/filepath"
)

const buildContextConfigDir = "config"
const bundleConfigDestDir = "/opt/imposter/config"

const buildContextPluginDir = "plugins"
const bundlePluginDestDir = "/opt/imposter/plugins"

// pluginFileMode is the mode applied to plugin files within the build
// context. Downloaded plugin files are private to the downloading user,
// but the container engine runs as a non-root user, so the bundled copies
// must be world-readable.
const pluginFileMode = 0644

type buildOutput struct {
	Stream string `json:"stream"`
	Error  string `json:"error"`
}

// buildImage builds a Docker image using the specified build context.
func buildImage(buildCtx *bytes.Buffer, destImageAndTag string) error {
	logger.Tracef("building image with tag %s", destImageAndTag)
	ctx, cli, err := buildCliClient()
	if err != nil {
		return err
	}
	defer cli.Close()

	buildResponse, err := cli.ImageBuild(
		ctx,
		buildCtx,
		types.ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{destImageAndTag},
			Labels: map[string]string{
				"builtwith": "imposter-cli",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("error building image: %v", err)
	}
	return awaitBuildComplete(buildResponse)
}

// addFilesToTar adds the files in the specified directory to a tar archive.
// pluginFiles contains absolute paths of plugin files to include in the build
// context, if any.
func addFilesToTar(dir string, parentImage string, pluginFiles []string) (*bytes.Buffer, error) {
	buf := new(bytes.Buffer)
	tarWriter := tar.NewWriter(buf)

	local, err := fileutil.ListFiles(dir, false)
	if err != nil {
		return nil, err
	}

	for _, localFile := range local {
		err := addFileToTar(tarWriter, buildContextConfigDir, localFile)
		if err != nil {
			return nil, err
		}
	}

	for _, pluginFile := range pluginFiles {
		err := addPluginFileToTar(tarWriter, pluginFile)
		if err != nil {
			return nil, err
		}
	}

	if err := addDockerfile(tarWriter, parentImage, len(pluginFiles) > 0); err != nil {
		return nil, err
	}

	tarWriter.Close()
	return buf, nil
}

func addDockerfile(tarWriter *tar.Writer, parentImage string, includePlugins bool) error {
	dockerfileContent := fmt.Sprintf(`FROM %s
COPY %s %s
`, parentImage, buildContextConfigDir, bundleConfigDestDir)

	if includePlugins {
		dockerfileContent += fmt.Sprintf("COPY %s %s\n", buildContextPluginDir, bundlePluginDestDir)
	}

	header := &tar.Header{
		Name: "Dockerfile",
		Size: int64(len(dockerfileContent)),
	}

	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}

	if _, err := tarWriter.Write([]byte(dockerfileContent)); err != nil {
		return err
	}

	logger.Tracef("added Dockerfile to build context:\n%s", dockerfileContent)
	return nil
}

// addFileToTar adds the specified file to the tar archive, storing it under
// the given build context directory.
func addFileToTar(writer *tar.Writer, contextDir string, file string) error {
	header, err := buildTarHeader(file)
	if err != nil {
		return err
	}

	header.Name = contextDir + "/" + filepath.Base(file)

	return writeTarEntry(writer, header, file)
}

// addPluginFileToTar adds the specified plugin file to the tar archive,
// storing it under the plugins build context directory.
func addPluginFileToTar(writer *tar.Writer, file string) error {
	header, err := buildTarHeader(file)
	if err != nil {
		return err
	}

	header.Name = buildContextPluginDir + "/" + filepath.Base(file)
	// downloaded plugin files may be private to the downloading user, but
	// the container engine runs as a non-root user
	header.Mode = pluginFileMode

	return writeTarEntry(writer, header, file)
}

func buildTarHeader(file string) (*tar.Header, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("error stating file: %v", err)
	}

	header, err := tar.FileInfoHeader(stat, "")
	if err != nil {
		return nil, fmt.Errorf("error creating tar header for: %v: %v", file, err)
	}
	return header, nil
}

func writeTarEntry(writer *tar.Writer, header *tar.Header, file string) error {
	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer f.Close()

	if err := writer.WriteHeader(header); err != nil {
		return err
	}

	if _, err := io.Copy(writer, f); err != nil {
		return err
	}

	return nil
}

// awaitBuildComplete waits for the build process to complete.
func awaitBuildComplete(buildResponse types.ImageBuildResponse) error {
	defer buildResponse.Body.Close()
	decoder := json.NewDecoder(buildResponse.Body)
	for {
		var output buildOutput
		if err := decoder.Decode(&output); err != nil {
			if err == io.EOF {
				break // end of the build output
			}
			// handle other errors
			return fmt.Errorf("error reading JSON stream: %v\n", err)
		}

		if output.Error != "" {
			return fmt.Errorf("failed to build image: %s", output.Error)
		}

		if output.Stream != "" {
			fmt.Print(output.Stream) // Print build output
		}
	}

	// At this point, the build process is complete.
	logger.Infof("build process completed")
	return nil
}
