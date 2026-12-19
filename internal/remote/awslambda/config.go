package awslambda

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"

	"github.com/araddon/dateparse"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	lambdatypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/imposter-project/imposter-cli/internal/logging"
	remote2 "github.com/imposter-project/imposter-cli/internal/remote"
	"github.com/imposter-project/imposter-cli/internal/workspace"
)

type LambdaArchitecture string

const (
	LambdaArchitectureX86_64 LambdaArchitecture = "x86_64"
	LambdaArchitectureArm64  LambdaArchitecture = "arm64"
)

// goArchFor translates an AWS Lambda architecture name to the Go arch name
// used by per-architecture binary releases (e.g. imposter-go's Lambda zips).
func goArchFor(a LambdaArchitecture) string {
	if a == LambdaArchitectureArm64 {
		return "arm64"
	}
	return "amd64"
}

const remoteType = "awslambda"
const defaultArchitecture = LambdaArchitectureX86_64
const defaultRegion = "us-east-1"
const defaultMemory = 768

const configKeyAnonAccess = "anonAccess"
const configKeyArchitecture = "architecture"
const configKeyCreateAlias = "createAlias"
const configKeyEngineVersion = "engineVersion"
const configKeyExternalPlugins = "externalPlugins"
const configKeyFuncName = "functionName"
const configKeyIamRoleName = "iamRoleName"
const configKeyMemory = "memory"
const configKeyPublishVersion = "publishVersion"
const configKeyRegion = "region"
const configKeyS3BucketName = "s3BucketName"
const configKeyS3ObjectKey = "s3ObjectKey"
const configKeySnapStart = "snapStart"
const configKeyUploadToS3 = "uploadToS3"

var configKeys = []string{
	configKeyAnonAccess,
	configKeyArchitecture,
	configKeyCreateAlias,
	configKeyEngineVersion,
	configKeyExternalPlugins,
	configKeyFuncName,
	configKeyIamRoleName,
	configKeyMemory,
	configKeyPublishVersion,
	configKeyRegion,
	configKeyS3BucketName,
	configKeyS3ObjectKey,
	configKeySnapStart,
	configKeyUploadToS3,
}

var logger = logging.GetLogger()

// ctx is a package-level context that is cancelled on SIGINT/SIGTERM,
// allowing in-flight AWS operations to be interrupted with ctrl+c.
var ctx, _ = signal.NotifyContext(context.Background(), os.Interrupt)

type LambdaRemote struct {
	remote2.RemoteMetadata
}

func Register() {
	remote2.Register(remoteType, func(dir string, workspace *workspace.Workspace) (remote2.Remote, error) {
		return Load(dir, workspace)
	})
}

func Load(dir string, w *workspace.Workspace) (LambdaRemote, error) {
	c, err := remote2.LoadConfig(dir, w, func() *map[string]string {
		return &map[string]string{
			configKeyRegion: defaultRegion,
		}
	})
	if err != nil {
		return LambdaRemote{}, err
	}

	r := LambdaRemote{
		remote2.RemoteMetadata{
			Workspace: w,
			Dir:       dir,
			Config:    *c,
		},
	}
	return r, nil
}

func (LambdaRemote) GetType() string {
	return remoteType
}

func (LambdaRemote) GetConfigKeys() []string {
	return configKeys
}

func (m LambdaRemote) SetConfigValue(key string, value string) error {
	if err := m.CheckConfigKey(m.GetConfigKeys(), key); err != nil {
		return err
	}

	m.Config[key] = value
	return m.SaveConfig()
}

func (m LambdaRemote) GetConfig() (*map[string]string, error) {
	return remote2.CloneMap(&m.Config), nil
}

func (m LambdaRemote) GetStatus() (*remote2.Status, error) {
	functionStatus, lastModified, err := m.getFunctionStatus()
	if err != nil {
		return nil, err
	}
	status := remote2.Status{
		Status:       functionStatus,
		LastModified: lastModified,
	}
	return &status, nil
}

func (m LambdaRemote) getFunctionStatus() (status string, lastModified int64, err error) {
	_, cfg, err := m.loadAwsConfig()
	if err != nil {
		return "", 0, fmt.Errorf("failed to load AWS config: %v", err)
	}
	svc := lambda.NewFromConfig(cfg)
	functionName := m.getFunctionName()
	result, err := svc.GetFunction(ctx, &lambda.GetFunctionInput{
		FunctionName: &functionName,
	})
	if err == nil {
		if result.Configuration.LastModified != nil {
			logger.Tracef("function configuration: %+v", result.Configuration)
			if parsed, err := dateparse.ParseStrict(*result.Configuration.LastModified); err == nil {
				lastModified = parsed.UnixMilli()
			}
		}
		return string(result.Configuration.State), lastModified, nil
	} else {
		var notFoundErr *lambdatypes.ResourceNotFoundException
		if errors.As(err, &notFoundErr) {
			return "not deployed", 0, nil
		}
	}
	return "", 0, err
}

func (m LambdaRemote) getMemorySize() int32 {
	if configuredMem := m.Config[configKeyMemory]; configuredMem != "" {
		mem, err := strconv.Atoi(configuredMem)
		if err != nil {
			panic(fmt.Errorf("failed to get memory configuration value: %v", err))
		}
		return int32(mem)
	}
	return defaultMemory
}

func (m LambdaRemote) getArchitecture() LambdaArchitecture {
	if configuredArch := m.Config[configKeyArchitecture]; configuredArch != "" {
		return LambdaArchitecture(configuredArch)
	}
	return defaultArchitecture
}
