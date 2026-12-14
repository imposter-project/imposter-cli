package awslambda

import (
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
