package plugin

import (
	"fmt"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func Test_buildPluginFileName(t *testing.T) {
	tests := []struct {
		name         string
		pluginConfig pluginConfiguration
		pluginName   string
		ext          string
		remote       bool
		want         string
	}{
		{
			name: "native plugin local file",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "plugin-{{ .PluginName }}",
				remoteFileTemplate: "plugin-{{ .PluginName }}_{{ .OS }}_{{ .Arch }}{{ .Ext }}",
				extensions:         []string{".zip"},
			},
			pluginName: "test-plugin",
			ext:        ".zip",
			remote:     false,
			want:       "plugin-test-plugin",
		},
		{
			name: "native plugin remote file",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "plugin-{{ .PluginName }}",
				remoteFileTemplate: "plugin-{{ .PluginName }}_{{ .OS }}_{{ .Arch }}{{ .Ext }}",
				extensions:         []string{".zip"},
			},
			pluginName: "test-plugin",
			ext:        ".zip",
			remote:     true,
			want:       "plugin-test-plugin_" + runtime.GOOS + "_" + runtime.GOARCH + ".zip",
		},
		{
			name: "jvm plugin local file",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				remoteFileTemplate: "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				extensions:         []string{".jar", ".zip"},
			},
			pluginName: "store-redis",
			ext:        ".jar",
			remote:     false,
			want:       "imposter-plugin-store-redis.jar",
		},
		{
			name: "jvm plugin remote file",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				remoteFileTemplate: "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				extensions:         []string{".jar", ".zip"},
			},
			pluginName: "store-redis",
			ext:        ".jar",
			remote:     true,
			want:       "imposter-plugin-store-redis.jar",
		},
		{
			name: "plugin with empty name",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "plugin-{{ .PluginName }}",
				remoteFileTemplate: "plugin-{{ .PluginName }}_{{ .OS }}_{{ .Arch }}{{ .Ext }}",
				extensions:         []string{".zip"},
			},
			pluginName: "",
			ext:        ".zip",
			remote:     false,
			want:       "plugin-",
		},
		{
			name: "plugin with different extension",
			pluginConfig: pluginConfiguration{
				localFileTemplate:  "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				remoteFileTemplate: "imposter-plugin-{{ .PluginName }}{{ .Ext }}",
				extensions:         []string{".jar", ".zip"},
			},
			pluginName: "multi-ext",
			ext:        ".zip",
			remote:     false,
			want:       "imposter-plugin-multi-ext.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPluginFileName(tt.pluginConfig, tt.pluginName, tt.ext, tt.remote, HostPlatform())
			if got != tt.want {
				t.Errorf("buildPluginFileName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_GetPluginLocalPath(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	type args struct {
		pluginName string
		version    string
		engineType engine.EngineType
	}
	tests := []struct {
		name                   string
		args                   args
		wantFullPluginFileName string
		wantPluginFilePath     string
		wantErr                bool
	}{
		{
			name:                   "get plugin local path for jvm plugin",
			args:                   args{pluginName: "store-redis", engineType: engine.EngineTypeDockerCore, version: "4.9.1"},
			wantFullPluginFileName: "imposter-plugin-store-redis.jar",
			wantPluginFilePath:     filepath.Join(homeDir, pluginBaseDir, "4.9.1", "imposter-plugin-store-redis.jar"),
			wantErr:                false,
		},
		{
			name:                   "get plugin local path with zip suffix",
			args:                   args{pluginName: "js-graal:zip", engineType: engine.EngineTypeDockerCore, version: "4.9.1"},
			wantFullPluginFileName: "imposter-plugin-js-graal.zip",
			wantPluginFilePath:     filepath.Join(homeDir, pluginBaseDir, "4.9.1", "imposter-plugin-js-graal.zip"),
			wantErr:                false,
		},
		{
			name: "get plugin local path for native plugin",
			args: args{pluginName: "swaggerui", engineType: engine.EngineTypeNative, version: "1.2.2"},
			wantFullPluginFileName: func() string {
				if runtime.GOOS == "windows" {
					return "plugin-swaggerui.exe"
				}
				return "plugin-swaggerui"
			}(),
			wantPluginFilePath: func() string {
				fileName := "plugin-swaggerui"
				if runtime.GOOS == "windows" {
					fileName = "plugin-swaggerui.exe"
				}
				return filepath.Join(homeDir, pluginBaseDir, "1.2.2", fileName)
			}(),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFullPluginFileName, gotPluginFilePath, err := GetPluginLocalPath(tt.args.pluginName, tt.args.engineType, tt.args.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPluginLocalPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotFullPluginFileName != tt.wantFullPluginFileName {
				t.Errorf("GetPluginLocalPath() gotFullPluginFileName = %v, want %v", gotFullPluginFileName, tt.wantFullPluginFileName)
			}
			if gotPluginFilePath != tt.wantPluginFilePath {
				t.Errorf("GetPluginLocalPath() gotPluginFilePath = %v, want %v", gotPluginFilePath, tt.wantPluginFilePath)
			}
		})
	}
}

func Test_getPluginFileName(t *testing.T) {
	tests := []struct {
		name       string
		engineType engine.EngineType
		pluginName string
		remote     bool
		want       string
		wantErr    bool
	}{
		{
			name:       "native plugin local name",
			engineType: engine.EngineTypeNative,
			pluginName: "swaggerui",
			remote:     false,
			want: func() string {
				if runtime.GOOS == "windows" {
					return "plugin-swaggerui.exe"
				}
				return "plugin-swaggerui"
			}(),
			wantErr: false,
		},
		{
			name:       "native plugin remote name",
			engineType: engine.EngineTypeNative,
			pluginName: "swaggerui",
			remote:     true,
			want:       fmt.Sprintf("plugin-swaggerui_%s_%s.zip", runtime.GOOS, runtime.GOARCH),
			wantErr:    false,
		},
		{
			name:       "jvm plugin local name",
			engineType: engine.EngineTypeDockerCore,
			pluginName: "store-redis",
			remote:     false,
			want:       "imposter-plugin-store-redis.jar",
			wantErr:    false,
		},
		{
			name:       "jvm plugin remote name",
			engineType: engine.EngineTypeDockerCore,
			pluginName: "store-redis",
			remote:     true,
			want:       "imposter-plugin-store-redis.jar",
			wantErr:    false,
		},
		{
			name:       "jvm plugin with zip extension",
			engineType: engine.EngineTypeDockerCore,
			pluginName: "js-graal:zip",
			remote:     false,
			want:       "imposter-plugin-js-graal.zip",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getPluginFileName(tt.engineType, tt.pluginName, tt.remote, HostPlatform())
			if (err != nil) != tt.wantErr {
				t.Errorf("getPluginFileName() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("getPluginFileName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isValidPluginFile(t *testing.T) {
	tests := []struct {
		name           string
		candidateFile  string
		engineType     engine.EngineType
		wantValid      bool
		wantPluginName string
	}{
		{
			name:           "invalid file extension",
			candidateFile:  "imposter-plugin-test.txt",
			engineType:     engine.EngineTypeDockerCore,
			wantValid:      false,
			wantPluginName: "",
		},
		{
			name:           "invalid file prefix",
			candidateFile:  "wrong-prefix-test.jar",
			engineType:     engine.EngineTypeDockerCore,
			wantValid:      false,
			wantPluginName: "",
		},
		{
			name: "valid native plugin file",
			candidateFile: func() string {
				if runtime.GOOS == "windows" {
					return "plugin-swaggerui.exe"
				}
				return "plugin-swaggerui"
			}(),
			engineType:     engine.EngineTypeNative,
			wantValid:      true,
			wantPluginName: "swaggerui",
		},
		{
			name:           "valid jvm plugin file",
			candidateFile:  "imposter-plugin-store-redis.jar",
			engineType:     engine.EngineTypeDockerCore,
			wantValid:      true,
			wantPluginName: "store-redis",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValid, gotPluginName := isValidPluginFile(tt.candidateFile, tt.engineType)
			if gotValid != tt.wantValid {
				t.Errorf("isValidPluginFile() gotValid = %v, want %v", gotValid, tt.wantValid)
			}
			if gotPluginName != tt.wantPluginName {
				t.Errorf("isValidPluginFile() gotPluginName = %v, want %v", gotPluginName, tt.wantPluginName)
			}
		})
	}
}

func Test_getPluginFileName_forTargetPlatform(t *testing.T) {
	platform := Platform{OS: "linux", Arch: "arm64"}

	remote, err := getPluginFileName(engine.EngineTypeNative, "swaggerui", true, platform)
	if err != nil {
		t.Fatal(err)
	}
	if want := "plugin-swaggerui_linux_arm64.zip"; remote != want {
		t.Errorf("remote file name = %v, want %v", remote, want)
	}

	local, err := getPluginFileName(engine.EngineTypeNative, "swaggerui", false, platform)
	if err != nil {
		t.Fatal(err)
	}
	if want := "plugin-swaggerui"; local != want {
		t.Errorf("local file name = %v, want %v", local, want)
	}
}

func Test_GetPluginLocalPathForPlatform_usesPlatformSubdir(t *testing.T) {
	baseDir := t.TempDir()
	viper.Set("plugin.baseDir", baseDir)
	t.Cleanup(func() { viper.Set("plugin.baseDir", nil) })

	// pick a target platform guaranteed to differ from the test host
	platform := platformOtherThanHost()
	fileName, localPath, err := GetPluginLocalPathForPlatform("grpc", "5.1.0", platform)
	if err != nil {
		t.Fatal(err)
	}

	if want := "plugin-grpc"; fileName != want {
		t.Errorf("file name = %v, want %v", fileName, want)
	}
	want := filepath.Join(baseDir, "5.1.0", fmt.Sprintf("%s_%s", platform.OS, platform.Arch), "plugin-grpc")
	if localPath != want {
		t.Errorf("local path = %v, want %v", localPath, want)
	}

	// the directory must exist, as downloads extract the plugin binary into it
	if info, err := os.Stat(filepath.Dir(localPath)); err != nil || !info.IsDir() {
		t.Errorf("expected platform plugin directory to exist: %v", err)
	}
}

// platformOtherThanHost returns a Linux platform that never matches the
// machine running the tests, so cross-platform assertions hold on any host.
func platformOtherThanHost() Platform {
	if runtime.GOARCH == "arm64" {
		return Platform{OS: "linux", Arch: "amd64"}
	}
	return Platform{OS: "linux", Arch: "arm64"}
}

func Test_GetPluginLocalPathForPlatform_hostPlatformUsesVersionedDir(t *testing.T) {
	baseDir := t.TempDir()
	viper.Set("plugin.baseDir", baseDir)
	t.Cleanup(func() { viper.Set("plugin.baseDir", nil) })

	_, localPath, err := GetPluginLocalPathForPlatform("grpc", "5.1.0", HostPlatform())
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(baseDir, "5.1.0", "plugin-grpc")
	if localPath != want {
		t.Errorf("local path = %v, want %v", localPath, want)
	}
}

func TestValidatePluginName(t *testing.T) {
	valid := []string{"swaggerui", "store-redis", "fake-data", "wsdlweb", "abc123"}
	for _, name := range valid {
		if err := validatePluginName(name); err != nil {
			t.Errorf("expected %q to be valid, got: %v", name, err)
		}
	}

	invalid := []string{"", "a/b", "..", "../evil", "a/../b", `a\b`, "plug in", "swaggerui:", ".hidden", "emoji🚀"}
	for _, name := range invalid {
		if err := validatePluginName(name); err == nil {
			t.Errorf("expected %q to be rejected", name)
		}
	}
}

func TestGetPluginFileName_RejectsUnsafeNames(t *testing.T) {
	for _, name := range []string{"../../evil", "a/b", ""} {
		if _, err := getPluginFileName(engine.EngineTypeNative, name, false, HostPlatform()); err == nil {
			t.Errorf("expected native local name for %q to be rejected", name)
		}
		if _, err := getPluginFileName(engine.EngineTypeNative, name, true, HostPlatform()); err == nil {
			t.Errorf("expected native remote name for %q to be rejected", name)
		}
	}

	// the colon suffix format must still work for multi-extension engine types
	fileName, err := getPluginFileName(engine.EngineTypeDockerCore, "js-graal:zip", false, HostPlatform())
	if err != nil {
		t.Fatalf("expected js-graal:zip to be accepted, got: %v", err)
	}
	if fileName != "imposter-plugin-js-graal.zip" {
		t.Errorf("unexpected file name: %s", fileName)
	}
}
