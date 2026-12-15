package awslambda

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// minimalEngineZip creates a minimal Lambda engine zip, containing an
// executable bootstrap entry, as if downloaded for the deployment package.
func minimalEngineZip(t *testing.T) string {
	t.Helper()
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	header := &zip.FileHeader{Name: "bootstrap", Method: zip.Deflate}
	header.SetMode(0755)
	f, err := zw.CreateHeader(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("#!/bin/sh\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(t.TempDir(), "engine.zip")
	if err := os.WriteFile(file, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestAddFilesToZip_WithPlugins(t *testing.T) {
	sourceZip := minimalEngineZip(t)

	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "rest-config.yaml"), []byte("plugin: rest\n"), 0644); err != nil {
		t.Fatal(err)
	}

	pluginDir := t.TempDir()
	pluginFile := filepath.Join(pluginDir, "plugin-swaggerui")
	if err := os.WriteFile(pluginFile, []byte("#!/bin/sh\n"), 0600); err != nil {
		t.Fatal(err)
	}

	dst, err := addFilesToZip(sourceZip, []string{filepath.Join(configDir, "rest-config.yaml")}, []string{pluginFile})
	if err != nil {
		t.Fatal(err)
	}

	reader, err := zip.NewReader(bytes.NewReader(dst.Bytes()), int64(dst.Len()))
	if err != nil {
		t.Fatal(err)
	}

	entries := make(map[string]fs.FileMode)
	for _, f := range reader.File {
		entries[f.Name] = f.Mode()
	}

	// the engine binary is copied through unchanged
	if mode, ok := entries["bootstrap"]; !ok {
		t.Error("expected bootstrap entry to be present")
	} else if mode&0111 == 0 {
		t.Errorf("expected bootstrap to remain executable, got mode %v", mode)
	}

	// config files are bundled under config/
	if _, ok := entries[path.Join("config", "rest-config.yaml")]; !ok {
		t.Error("expected config/rest-config.yaml entry to be present")
	}

	// plugins are bundled under plugins/ with an executable mode,
	// regardless of the source file's mode
	mode, ok := entries[path.Join("plugins", "plugin-swaggerui")]
	if !ok {
		t.Fatal("expected plugins/plugin-swaggerui entry to be present")
	}
	if mode != 0755 {
		t.Errorf("expected plugin entry mode 0755, got %v", mode)
	}
}

func TestAddFilesToZip_NoPlugins(t *testing.T) {
	sourceZip := minimalEngineZip(t)

	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "rest-config.yaml"), []byte("plugin: rest\n"), 0644); err != nil {
		t.Fatal(err)
	}

	dst, err := addFilesToZip(sourceZip, []string{filepath.Join(configDir, "rest-config.yaml")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	reader, err := zip.NewReader(bytes.NewReader(dst.Bytes()), int64(dst.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range reader.File {
		if strings.HasPrefix(f.Name, "plugins/") {
			t.Errorf("unexpected plugins entry in bundle without plugins: %s", f.Name)
		}
	}
}

func TestAddFilesToZip_DuplicatePluginNames(t *testing.T) {
	sourceZip := minimalEngineZip(t)

	// two plugin files with the same base name in different directories,
	// which would otherwise produce colliding plugins/ entries
	dirA := t.TempDir()
	dirB := t.TempDir()
	for _, dir := range []string{dirA, dirB} {
		if err := os.WriteFile(filepath.Join(dir, "plugin-swaggerui"), []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	_, err := addFilesToZip(sourceZip, nil, []string{
		filepath.Join(dirA, "plugin-swaggerui"),
		filepath.Join(dirB, "plugin-swaggerui"),
	})
	if err == nil {
		t.Fatal("expected duplicate plugin base names to be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate plugin file name") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAddFilesToZip_DuplicateConfigNames(t *testing.T) {
	sourceZip := minimalEngineZip(t)

	// two config files with the same base name in different directories,
	// which would otherwise produce colliding config/ entries in the ZIP
	dirA := t.TempDir()
	dirB := t.TempDir()
	for _, dir := range []string{dirA, dirB} {
		if err := os.WriteFile(filepath.Join(dir, "rest-config.yaml"), []byte("plugin: rest\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	_, err := addFilesToZip(sourceZip, []string{
		filepath.Join(dirA, "rest-config.yaml"),
		filepath.Join(dirB, "rest-config.yaml"),
	}, nil)
	if err == nil {
		t.Fatal("expected duplicate config base names to be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate file name") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAddFilesToZip_PortableConfigEntryNames(t *testing.T) {
	sourceZip := minimalEngineZip(t)

	configDir := t.TempDir()
	configFile := filepath.Join(configDir, "pet-config.yaml")
	if err := os.WriteFile(configFile, []byte("plugin: rest\n"), 0644); err != nil {
		t.Fatal(err)
	}

	dst, err := addFilesToZip(sourceZip, []string{configFile}, nil)
	if err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(dst.Bytes()), int64(dst.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, item := range zr.File {
		if strings.Contains(item.Name, `\`) {
			t.Errorf("zip entry contains a backslash: %s", item.Name)
		}
		if item.Name == "config/pet-config.yaml" {
			found = true
		}
	}
	if !found {
		t.Error("expected config/pet-config.yaml entry in the bundle")
	}
}
