package native

import (
	"testing"

	"github.com/imposter-project/imposter-cli/internal/engine"
	"github.com/imposter-project/imposter-cli/internal/stringutil"
)

func TestBuildEnvPropagatesDebugHost(t *testing.T) {
	t.Setenv("JAVA_TOOL_OPTIONS", "")
	mockEngine := NativeMockEngine{configDir: "/tmp/imposter-config"}
	env := mockEngine.buildEnv(engine.StartOptions{
		Port:            8080,
		DebugMode:       true,
		DebugHost:       "192.0.2.10",
		EnablePlugins:   false,
		EnableFileCache: false,
	})

	want := "JAVA_TOOL_OPTIONS=-agentlib:jdwp=transport=dt_socket,server=y,suspend=n,address=192.0.2.10:8000"
	if !stringutil.Contains(env, want) {
		t.Errorf("expected native debug listener %q, got env: %v", want, env)
	}
}
