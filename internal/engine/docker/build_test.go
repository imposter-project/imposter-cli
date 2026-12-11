package docker

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func Test_addFilesToTar(t *testing.T) {
	config := []byte("plugin: rest\nresponse: { content: \"hello\" }")
	dockerfile := []byte("FROM imposter:latest\nCOPY config /opt/imposter/config\n")

	tempDir := t.TempDir()
	t.Logf("temp dir: %s", tempDir)
	err := os.WriteFile(tempDir+"/test-config-yaml", config, 0644)
	if err != nil {
		t.Fatal(fmt.Errorf("error writing test config file: %s", err.Error()))
	}

	type args struct {
		dir         string
		parentImage string
	}
	type want struct {
		header tar.Header
		body   []byte
	}
	tests := []struct {
		name    string
		args    args
		want    []want
		wantErr bool
	}{
		{
			name: "should add files to tar",
			args: args{
				dir:         tempDir,
				parentImage: "imposter:latest",
			},
			want: []want{
				{
					header: tar.Header{
						Name: "config/test-config-yaml",
						Size: int64(len(config)),
					},
					body: config,
				},
				{
					header: tar.Header{
						Name: "Dockerfile",
						Size: int64(len(dockerfile)),
					},
					body: dockerfile,
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := addFilesToTar(tt.args.dir, tt.args.parentImage, nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("addFilesToTar() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			tarReader := tar.NewReader(got)

			for _, f := range tt.want {
				header, err := tarReader.Next()
				if err != nil {
					t.Errorf("addFilesToTar() error reading tar header = %v", err)
					return
				}
				if header.Name != f.header.Name {
					t.Errorf("addFilesToTar() header name = %v, want %v", header.Name, f.header.Name)
				}
				if header.Size != f.header.Size {
					t.Errorf("addFilesToTar() header size = %v, want %v", header.Size, f.header.Size)
				}

				body, err := io.ReadAll(tarReader)
				if err != nil {
					t.Errorf("addFilesToTar() error reading tar body = %v", err)
					return
				}
				if !reflect.DeepEqual(body, f.body) {
					t.Errorf("addFilesToTar() body = %v, want %v", string(body), string(f.body))
				}
			}
		})
	}
}

func Test_addFilesToTar_withPlugins(t *testing.T) {
	config := []byte("plugin: rest\nresponse: { content: \"hello\" }")
	pluginContents := []byte("fake plugin jar")
	dockerfile := []byte("FROM imposter:latest\n" +
		"COPY config /opt/imposter/config\n" +
		"COPY plugins /opt/imposter/plugins\n")

	configDir := t.TempDir()
	if err := os.WriteFile(configDir+"/test-config-yaml", config, 0644); err != nil {
		t.Fatal(err)
	}

	pluginDir := t.TempDir()
	pluginFile := filepath.Join(pluginDir, "imposter-plugin-store-redis.jar")
	// downloaded plugin files are private to the downloading user
	if err := os.WriteFile(pluginFile, pluginContents, 0600); err != nil {
		t.Fatal(err)
	}

	got, err := addFilesToTar(configDir, "imposter:latest", []string{pluginFile})
	if err != nil {
		t.Fatalf("addFilesToTar() error = %v", err)
	}

	entries := map[string]*tar.Header{}
	bodies := map[string][]byte{}
	tarReader := tar.NewReader(got)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("addFilesToTar() error reading tar header = %v", err)
		}
		body, err := io.ReadAll(tarReader)
		if err != nil {
			t.Fatalf("addFilesToTar() error reading tar body = %v", err)
		}
		headerCopy := *header
		entries[header.Name] = &headerCopy
		bodies[header.Name] = body
	}

	// config file is included as before
	if _, ok := entries["config/test-config-yaml"]; !ok {
		t.Errorf("expected config/test-config-yaml in tar, got entries: %v", mapKeys(entries))
	}
	if !reflect.DeepEqual(bodies["config/test-config-yaml"], config) {
		t.Errorf("config body = %v, want %v", string(bodies["config/test-config-yaml"]), string(config))
	}

	// plugin file is included under the plugins context dir, and made
	// world-readable so the container engine user can read it
	pluginHeader, ok := entries["plugins/imposter-plugin-store-redis.jar"]
	if !ok {
		t.Fatalf("expected plugins/imposter-plugin-store-redis.jar in tar, got entries: %v", mapKeys(entries))
	}
	if pluginHeader.Mode != pluginFileMode {
		t.Errorf("plugin header mode = %v, want %v", pluginHeader.Mode, pluginFileMode)
	}
	if !reflect.DeepEqual(bodies["plugins/imposter-plugin-store-redis.jar"], pluginContents) {
		t.Errorf("plugin body = %v, want %v", string(bodies["plugins/imposter-plugin-store-redis.jar"]), string(pluginContents))
	}

	// Dockerfile copies the plugins into the image
	dockerfileHeader, ok := entries["Dockerfile"]
	if !ok {
		t.Fatalf("expected Dockerfile in tar, got entries: %v", mapKeys(entries))
	}
	if dockerfileHeader.Size != int64(len(dockerfile)) {
		t.Errorf("Dockerfile size = %v, want %v", dockerfileHeader.Size, len(dockerfile))
	}
	if !reflect.DeepEqual(bodies["Dockerfile"], dockerfile) {
		t.Errorf("Dockerfile = %v, want %v", string(bodies["Dockerfile"]), string(dockerfile))
	}
}

func mapKeys(m map[string]*tar.Header) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
