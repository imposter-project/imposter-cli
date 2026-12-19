package awslambda

import (
	lambdatypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/imposter-project/imposter-cli/internal/engine"
)

// lambdaFlavour captures the runtime-specific differences between the
// JVM-engine AWS Lambda binary (imposter-jvm-engine) and the native
// imposter-go binary that runs on a custom Amazon Linux runtime.
type lambdaFlavour struct {
	runtime           lambdatypes.Runtime
	handler           string
	envVars           map[string]string
	supportsSnapStart bool

	// managesExternalPluginsEnv is true for flavours where the CLI owns
	// the IMPOSTER_EXTERNAL_PLUGINS environment variable, reflecting
	// whether plugins are bundled within the deployment package.
	managesExternalPluginsEnv bool
}

// EnvExternalPlugins is the native engine's toggle for loading external
// (out-of-process) plugins from the plugin directory.
const EnvExternalPlugins = "IMPOSTER_EXTERNAL_PLUGINS"

var jvmLambdaFlavour = lambdaFlavour{
	runtime: lambdatypes.RuntimeJava11,
	handler: "io.gatehill.imposter.awslambda.HandlerV2",
	envVars: map[string]string{
		"IMPOSTER_CONFIG_DIR": "/var/task/config",
		"JAVA_TOOL_OPTIONS":   "-XX:+TieredCompilation -XX:TieredStopAtLevel=1",
	},
	supportsSnapStart: true,
}

// nativeLambdaFlavour targets the imposter-go binary deployed on the
// provided.al2023 custom runtime. The handler must be named "bootstrap" by
// AWS convention (the zip's executable is invoked directly). SnapStart is a
// JVM-only feature and is not configured for this flavour.
var nativeLambdaFlavour = lambdaFlavour{
	runtime: lambdatypes.RuntimeProvidedal2023,
	handler: "bootstrap",
	envVars: map[string]string{
		"IMPOSTER_CONFIG_DIR": "/var/task/config",
	},
	supportsSnapStart:         false,
	managesExternalPluginsEnv: true,
}

// flavourForVersion picks the Lambda flavour implied by the engine version,
// matching the binary-download gating in engine/awslambda/binary.go.
func flavourForVersion(version string) lambdaFlavour {
	if engine.DeriveEngineTypeFromVersion(version) == engine.EngineTypeNative {
		return nativeLambdaFlavour
	}
	return jvmLambdaFlavour
}

func (f lambdaFlavour) buildEnv() *lambdatypes.Environment {
	env := make(map[string]string, len(f.envVars))
	for k, v := range f.envVars {
		env[k] = v
	}
	return &lambdatypes.Environment{Variables: env}
}

// withBundledPlugins returns a copy of the flavour with the desired value
// of the external plugins toggle set in its environment variables,
// reflecting whether plugins are bundled within the deployment package.
// Flavours whose environment the CLI does not manage are returned unchanged.
func (f lambdaFlavour) withBundledPlugins(bundled bool) lambdaFlavour {
	if !f.managesExternalPluginsEnv {
		return f
	}

	env := make(map[string]string, len(f.envVars)+1)
	for k, v := range f.envVars {
		env[k] = v
	}
	value := "false"
	if bundled {
		value = "true"
	}
	env[EnvExternalPlugins] = value

	f.envVars = env
	return f
}
