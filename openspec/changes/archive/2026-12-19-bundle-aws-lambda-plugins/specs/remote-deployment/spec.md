# Spec Delta

## ADDED Requirements

### Requirement: External plugins environment management
For the native (`provided.al2023`) AWS Lambda flavour the CLI SHALL own the `IMPOSTER_EXTERNAL_PLUGINS` function environment variable, setting it to `true` when the deployment package contains bundled plugins and `false` when it does not. The JVM Lambda flavour SHALL be left unmanaged. Setting the `externalPlugins` remote configuration key to `unmanaged` SHALL exempt a function from CLI management of the variable.

#### Scenario: Environment enabled with bundled plugins
- **WHEN** plugins are configured and the user runs `imposter remote deploy` for a native Lambda function
- **THEN** the function's environment contains `IMPOSTER_EXTERNAL_PLUGINS=true`
- **AND** other environment variables already configured on the function are preserved

#### Scenario: Environment disabled when plugins removed
- **WHEN** a native Lambda function was deployed with plugins and the user removes the plugins and runs `imposter remote deploy` again
- **THEN** the deployment package contains no plugins
- **AND** `IMPOSTER_EXTERNAL_PLUGINS` is set to `false` on the function

#### Scenario: No unnecessary configuration updates
- **WHEN** the user runs `imposter remote deploy` and the function's `IMPOSTER_EXTERNAL_PLUGINS` already matches whether plugins are bundled
- **THEN** no function configuration change is made

#### Scenario: Toggling plugins across redeploys
- **WHEN** the user runs `imposter remote deploy` immediately after a deployment that changed whether plugins are bundled
- **THEN** the environment change is applied only after the preceding function update finishes, without a conflict error

#### Scenario: JVM flavour warning
- **WHEN** plugins are configured and the user runs `imposter remote deploy` with `engineVersion` resolving to the JVM Lambda flavour
- **THEN** the CLI logs a warning that plugins are not bundled for this flavour
- **AND** no plugins are bundled and the function environment is not modified

#### Scenario: Opt out of environment management
- **WHEN** `externalPlugins=unmanaged` is configured for the remote and the user runs `imposter remote deploy` for a native Lambda function
- **THEN** the CLI does not set or change `IMPOSTER_EXTERNAL_PLUGINS` on the function

## MODIFIED Requirements

### Requirement: Supported remote configuration keys
The CLI SHALL accept these `remote config` keys and reject unknown keys with `unsupported config key`. With no arguments it SHALL print usage and the supported keys for the active remote to standard error and exit with status 1.

- awslambda: anonAccess, architecture, createAlias, engineVersion, externalPlugins, functionName, iamRoleName, memory, publishVersion, region, s3BucketName, s3ObjectKey, snapStart, uploadToS3
- mockscloud: mockId, token, url

#### Scenario: No arguments
- **WHEN** the active remote is `mockscloud` and the user runs `imposter remote config`
- **THEN** `Supported config keys: mockId, token, url` is printed to standard error after the usage
- **AND** the CLI exits with status 1

#### Scenario: Set a supported key
- **WHEN** the active remote is `awslambda` and the user runs `imposter remote config externalPlugins=unmanaged`
- **THEN** `externalPlugins` is stored as `unmanaged`

### Requirement: AWS Lambda code upload
Deploying to `awslambda` SHALL build a deployment package as `imposter bundle -t awslambda` does, for the `engineVersion` (resolved as in engine-management) and `architecture` settings, including configured plugins for the native flavour. Unless `uploadToS3` is `false`, the package SHALL be uploaded to the S3 bucket `s3BucketName`, creating it if needed, under key `s3ObjectKey` (default `imposter-bundle.zip`); otherwise it SHALL be uploaded directly to Lambda.

#### Scenario: Direct upload
- **WHEN** `uploadToS3=false` is configured and the user runs `imposter remote deploy`
- **THEN** the package is sent directly to Lambda without using S3

#### Scenario: Configured plugins bundled automatically
- **WHEN** `imposter-project.yaml` in the workspace lists `plugins: [swaggerui]`, `architecture=arm64` is configured and the user runs `imposter remote deploy`
- **THEN** the deployment package contains `plugins/plugin-swaggerui` built for Linux arm64
