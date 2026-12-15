package plugin

import (
	"github.com/imposter-project/imposter-cli/internal/config"
	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestList(t *testing.T) {
	// Setup temporary config directory
	configDir, err := os.MkdirTemp(os.TempDir(), "imposter-plugin-list-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(configDir)
	config.DirPath = configDir

	version := "4.9.1"

	// isolate from any base dir left in the shared viper state by other tests
	viper.Set("plugin.baseDir", filepath.Join(configDir, "plugins"))
	defer viper.Set("plugin.baseDir", nil)

	// Set up isolated config directory
	oldDirPath := config.DirPath
	defer func() { config.DirPath = oldDirPath }()

	// Create plugin directory
	pluginDir, err := EnsurePluginDir(version)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		engineType    engine.EngineType
		version       string
		setupFiles    []string
		expectedCount int
		expectError   bool
	}{
		{
			name:          "empty plugin directory",
			engineType:    engine.EngineTypeDockerCore,
			version:       version,
			setupFiles:    []string{},
			expectedCount: 0,
			expectError:   false,
		},
		{
			name:          "single jvm plugin",
			engineType:    engine.EngineTypeDockerCore,
			version:       version,
			setupFiles:    []string{"imposter-plugin-store-redis.jar"},
			expectedCount: 1,
			expectError:   false,
		},
		{
			name:          "multiple jvm plugins",
			engineType:    engine.EngineTypeDockerCore,
			version:       version,
			setupFiles:    []string{"imposter-plugin-store-redis.jar", "imposter-plugin-js-graal.zip"},
			expectedCount: 2,
			expectError:   false,
		},
		{
			name:       "native plugin",
			engineType: engine.EngineTypeNative,
			version:    version,
			setupFiles: func() []string {
				if runtime.GOOS == "windows" {
					return []string{"plugin-swaggerui.exe"}
				}
				return []string{"plugin-swaggerui"}
			}(),
			expectedCount: 1,
			expectError:   false,
		},
		{
			name:          "mixed valid and invalid files",
			engineType:    engine.EngineTypeDockerCore,
			version:       version,
			setupFiles:    []string{"imposter-plugin-store-redis.jar", "not-a-plugin.txt", "imposter-plugin-js-graal.zip"},
			expectedCount: 2,
			expectError:   false,
		},
		{
			name:          "empty setup for non-existent version",
			engineType:    engine.EngineTypeDockerCore,
			version:       "0.0.0",
			setupFiles:    []string{},
			expectedCount: 0,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test files
			if tt.version == version {
				// Clean plugin directory first
				files, err := os.ReadDir(pluginDir)
				if err == nil {
					for _, file := range files {
						os.Remove(filepath.Join(pluginDir, file.Name()))
					}
				}

				// Create test plugin files
				for _, filename := range tt.setupFiles {
					filePath := filepath.Join(pluginDir, filename)
					file, err := os.Create(filePath)
					if err != nil {
						t.Fatal(err)
					}
					file.Close()
				}
			}

			// Test List function
			plugins, err := List(tt.engineType, tt.version)
			if (err != nil) != tt.expectError {
				t.Errorf("List() error = %v, expectError %v", err, tt.expectError)
				return
			}

			if !tt.expectError && len(plugins) != tt.expectedCount {
				t.Errorf("List() returned %d plugins, expected %d", len(plugins), tt.expectedCount)
			}

			// Verify plugin metadata structure
			for _, plugin := range plugins {
				if plugin.Version != tt.version {
					t.Errorf("Plugin version = %v, expected %v", plugin.Version, tt.version)
				}
				if plugin.EngineType != tt.engineType {
					t.Errorf("Plugin engine type = %v, expected %v", plugin.EngineType, tt.engineType)
				}
				if plugin.Name == "" {
					t.Error("Plugin name should not be empty")
				}
			}
		})
	}
}

func TestListVersionDirs(t *testing.T) {
	// Setup temporary config directory
	configDir, err := os.MkdirTemp(os.TempDir(), "imposter-plugin-version-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(configDir)
	config.DirPath = configDir

	tests := []struct {
		name             string
		setupVersions    []string
		expectedVersions []string
		expectError      bool
	}{
		{
			name:             "no version directories",
			setupVersions:    []string{},
			expectedVersions: []string{},
			expectError:      false,
		},
		{
			name:             "single version directory",
			setupVersions:    []string{"4.9.1"},
			expectedVersions: []string{"4.9.1"},
			expectError:      false,
		},
		{
			name:             "multiple version directories",
			setupVersions:    []string{"4.9.1", "4.2.1", "latest"},
			expectedVersions: []string{"4.2.1", "4.9.1", "latest"}, // Should be sorted
			expectError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up any existing plugin directories
			baseDir, err := getBasePluginDir()
			if err == nil {
				os.RemoveAll(baseDir)
			}

			// Setup version directories
			for _, version := range tt.setupVersions {
				_, err := EnsurePluginDir(version)
				if err != nil {
					t.Fatal(err)
				}
			}

			// Test ListVersionDirs function
			versions, err := ListVersionDirs()
			if (err != nil) != tt.expectError {
				t.Errorf("ListVersionDirs() error = %v, expectError %v", err, tt.expectError)
				return
			}

			if !tt.expectError {
				if len(versions) != len(tt.expectedVersions) {
					t.Errorf("ListVersionDirs() returned %d versions, expected %d", len(versions), len(tt.expectedVersions))
					return
				}

				// Check that all expected versions are present
				versionMap := make(map[string]bool)
				for _, version := range versions {
					versionMap[version] = true
				}

				for _, expected := range tt.expectedVersions {
					if !versionMap[expected] {
						t.Errorf("Expected version %s not found in result", expected)
					}
				}
			}
		})
	}
}

func TestList_IncludesPlatformSubdirectories(t *testing.T) {
	configDir := t.TempDir()
	oldDirPath := config.DirPath
	t.Cleanup(func() { config.DirPath = oldDirPath })
	config.DirPath = configDir

	// isolate from any base dir left in the shared viper state by other tests
	baseDir := filepath.Join(configDir, "plugins")
	viper.Set("plugin.baseDir", baseDir)
	t.Cleanup(func() { viper.Set("plugin.baseDir", nil) })

	version := "5.22.0"
	pluginDir, err := EnsurePluginDir(version)
	if err != nil {
		t.Fatal(err)
	}
	if pluginDir != filepath.Join(baseDir, version) {
		t.Fatalf("unexpected plugin dir: %s", pluginDir)
	}

	// a plugin cached only for a foreign platform, from cross-platform bundling
	platformDir := filepath.Join(pluginDir, "linux_amd64")
	if err := os.MkdirAll(platformDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(platformDir, "plugin-swaggerui"), []byte("#!/bin/sh\n"), 0644); err != nil {
		t.Fatal(err)
	}

	plugins, err := List(engine.EngineTypeNative, version)
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 1 || plugins[0].Name != "swaggerui" {
		t.Fatalf("expected one plugin 'swaggerui' from the platform subdirectory, got: %v", plugins)
	}

	// the same plugin for the host platform must not double-list
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin-swaggerui"), []byte("#!/bin/sh\n"), 0644); err != nil {
		t.Fatal(err)
	}
	plugins, err = List(engine.EngineTypeNative, version)
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 1 {
		t.Fatalf("expected deduplicated listing of swaggerui, got %d entries: %v", len(plugins), plugins)
	}

	// a distinct plugin present only in a platform directory is listed
	otherPlatformDir := filepath.Join(pluginDir, "linux_arm64")
	if err := os.MkdirAll(otherPlatformDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(otherPlatformDir, "plugin-grpc"), []byte("#!/bin/sh\n"), 0644); err != nil {
		t.Fatal(err)
	}
	plugins, err = List(engine.EngineTypeNative, version)
	if err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 2 {
		t.Fatalf("expected 2 plugins (swaggerui, grpc), got: %v", plugins)
	}
}

func TestList_MissingPluginDir(t *testing.T) {
	configDir, err := os.MkdirTemp(os.TempDir(), "imposter-plugin-list-missing-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(configDir)
	config.DirPath = configDir
	defer func() { config.DirPath = "" }()

	// isolate from any base dir left in the shared viper state by other tests
	viper.Set("plugin.baseDir", filepath.Join(configDir, "plugins"))
	defer viper.Set("plugin.baseDir", nil)

	// a version that has never had plugins installed has no directory at all
	plugins, err := List(engine.EngineTypeDockerCore, "0.0.0-not-installed")
	if err != nil {
		t.Fatalf("expected no error listing an uninstalled version, got: %v", err)
	}
	if len(plugins) != 0 {
		t.Fatalf("expected no plugins, got: %v", plugins)
	}
}
