package awslambda

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLambdaProviderBundle_RejectPlugins verifies that the Lambda provider
// rejects a bundle request that includes plugin files: the Lambda engine
// flavours do not currently load external plugins from the deployment
// package (see imposter-project/imposter-go#140).
func TestLambdaProviderBundle_RejectPlugins(t *testing.T) {
	provider := &LambdaProvider{}

	err := provider.Bundle("config", "bundle.zip", []string{"/some/plugin.jar"})
	if err == nil {
		t.Fatal("expected an error when bundling plugins for the awslambda engine type")
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Errorf("unexpected error: %v", err)
	}
}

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
	})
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

	dst, err := addFilesToZip(sourceZip, []string{configFile})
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
