# remote-deployment Specification

## Purpose
`imposter remote` configures and deploys the mock configuration in a workspace directory to a remote target, using the active workspace (see workspace-management) to decide which remote type and settings apply. Two remote types are supported: AWS Lambda (`awslambda`), which deploys the mock as a Lambda function with a function URL, and Mocks Cloud (`mockscloud`), which uploads the configuration to a hosted mock service.

## Requirements

### Requirement: Workspace directory and active workspace
The `remote` subcommands SHALL operate on the active workspace of the directory given by `-w`/`--workspace`, defaulting to the current working directory; that directory SHALL also be the mock configuration directory that is deployed. When there is no active workspace, the `config`, `deploy`, `undeploy`, `status`, `show` and `set-type` subcommands MUST exit with a fatal error containing `no active workspace`.

#### Scenario: No active workspace
- **WHEN** the directory has no active workspace and the user runs `imposter remote show`
- **THEN** the CLI exits with a fatal error `failed to load remote: no active workspace`

#### Scenario: Set remote type with no active workspace
- **WHEN** the directory has no active workspace and the user runs `imposter remote set-type awslambda`
- **THEN** the CLI exits with status 1 and a fatal error `failed to set remote type: no active workspace`
- **AND** no workspace metadata file is created or modified

#### Scenario: Explicit workspace directory
- **WHEN** the user runs `imposter remote deploy -w /path/to/mocks`
- **THEN** the active workspace of `/path/to/mocks` is deployed using the files in that directory

### Requirement: Remote types
The CLI SHALL support the remote types `awslambda` and `mockscloud`. `imposter remote set-type REMOTE_TYPE` SHALL require exactly one argument and SHALL set the remote type of the active workspace, logging `set remote type to '<type>' for remote: <workspace>`. If the type is not supported, the CLI SHALL print the command usage and `Supported remote types: ...` to standard error and MUST exit with a non-zero status without changing the workspace.

#### Scenario: Set the remote type
- **WHEN** the active workspace is `staging` and the user runs `imposter remote set-type awslambda`
- **THEN** the remote type of `staging` is stored as `awslambda`

#### Scenario: Unsupported remote type
- **WHEN** the user runs `imposter remote set-type foo`
- **THEN** usage and the list of supported remote types (`awslambda`, `mockscloud`) are printed to standard error
- **AND** the CLI exits with status 1

### Requirement: Remote configuration storage
The CLI SHALL store each workspace's remote configuration as JSON in `.imposter/<remoteType>_<workspaceName>.json` within the workspace directory, so that each remote type keeps separate settings for each workspace. When no configuration file exists, the remote SHALL use defaults: `region` set to `us-east-1` for `awslambda`, and `url` set to `https://api.mocks.cloud` for `mockscloud`.

#### Scenario: Defaults before configuration
- **WHEN** the active workspace `staging` has remote type `awslambda` and no remote configuration has been set
- **THEN** `imposter remote show` lists `region: us-east-1`

#### Scenario: Configuration file per type and workspace
- **WHEN** the user runs `imposter remote config memory=1024` for active workspace `staging` with remote type `awslambda`
- **THEN** the value is stored in `.imposter/awslambda_staging.json`

### Requirement: Setting remote configuration
`imposter remote config key=value [key=value...]` SHALL set each given key on the active workspace's remote, logging `set <key> for remote: <workspace>` for each. Arguments without `=` SHALL be skipped with a warning. Keys not supported by the remote type MUST cause a fatal error containing `unsupported config key: <key>`.

#### Scenario: Set a supported key
- **WHEN** the active remote is `awslambda` and the user runs `imposter remote config functionName=my-mock`
- **THEN** `functionName` is stored as `my-mock`

#### Scenario: Unsupported key
- **WHEN** the active remote is `mockscloud` and the user runs `imposter remote config foo=bar`
- **THEN** the CLI exits with a fatal error containing `unsupported config key: foo`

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

### Requirement: Mocks Cloud credentials
For `mockscloud`, setting `url` SHALL strip any trailing `/`. A `token` SHALL NOT be stored in the workspace's remote configuration file; it SHALL be stored in the user-level `credentials.json` preferences file (by default in `$HOME/.imposter`), keyed by the remote URL in effect at the time. When shown, the token SHALL be obfuscated as eight `*` characters followed by its last four characters, or empty if none is stored.

#### Scenario: Token stored outside the workspace
- **WHEN** the user runs `imposter remote config token=abcdef123456` with the default URL
- **THEN** `$HOME/.imposter/credentials.json` maps `https://api.mocks.cloud` to the token
- **AND** the workspace's remote configuration file does not contain the token

#### Scenario: Token obfuscated in output
- **WHEN** a token `abcdef123456` is stored for the configured URL and the user runs `imposter remote show`
- **THEN** the token is shown as `********3456`

### Requirement: Show remote configuration
`imposter remote show` SHALL print `Workspace '<name>' remote:` followed by `Provider: <type>` and a `Configuration:` section listing each configuration key and value of the active workspace's remote.

#### Scenario: Show Lambda remote
- **WHEN** the active workspace `staging` has remote type `awslambda` with `functionName` set to `x`
- **THEN** the output contains `Provider: awslambda`, `region: us-east-1` and `functionName: x`

### Requirement: AWS Lambda region and IAM role
Deploying to the `awslambda` remote SHALL use the user's default AWS credentials. The `region` setting MUST be non-empty, otherwise deployment SHALL fail; when the `AWS_DEFAULT_REGION` environment variable is set it SHALL take precedence over the configured region. The IAM role named by `iamRoleName` (default `ImposterLambdaExecutionRole`) SHALL be used, and SHALL be created with a Lambda trust policy and the `AWSLambdaExecute` managed policy if it does not exist.

#### Scenario: Default role created
- **WHEN** no `iamRoleName` is configured, the role `ImposterLambdaExecutionRole` does not exist, and the user runs `imposter remote deploy`
- **THEN** the role is created and used for the function

#### Scenario: Region from environment
- **WHEN** `region` is `us-east-1` and `AWS_DEFAULT_REGION=eu-west-1` is set
- **THEN** the deployment targets `eu-west-1`

### Requirement: AWS Lambda code upload
Deploying to `awslambda` SHALL build a deployment package as `imposter bundle -t awslambda` does, for the `engineVersion` (resolved as in engine-management) and `architecture` settings, including configured plugins for the native flavour. Unless `uploadToS3` is `false`, the package SHALL be uploaded to the S3 bucket `s3BucketName`, creating it if needed, under key `s3ObjectKey` (default `imposter-bundle.zip`); otherwise it SHALL be uploaded directly to Lambda.

#### Scenario: Direct upload
- **WHEN** `uploadToS3=false` is configured and the user runs `imposter remote deploy`
- **THEN** the package is sent directly to Lambda without using S3

#### Scenario: Configured plugins bundled automatically
- **WHEN** `imposter-project.yaml` in the workspace lists `plugins: [swaggerui]`, `architecture=arm64` is configured and the user runs `imposter remote deploy`
- **THEN** the deployment package contains `plugins/plugin-swaggerui` built for Linux arm64

### Requirement: Generated S3 bucket name
When uploading to S3 and no `s3BucketName` is configured, the CLI SHALL generate a bucket name of the form `imposter-mock-<random>` and SHALL save it to the workspace's remote configuration so that later deployments reuse it.

#### Scenario: Bucket name saved
- **WHEN** no `s3BucketName` is configured and the user runs `imposter remote deploy`
- **THEN** a generated `imposter-mock-...` bucket name is stored as `s3BucketName`

### Requirement: AWS Lambda function name
The Lambda function name SHALL be `functionName` if set; otherwise it SHALL be derived from the workspace directory name, prefixed with `imposter-` unless it already starts with `imposter` (case-insensitively), and truncated to 64 characters.

#### Scenario: Derived function name
- **WHEN** no `functionName` is configured and the workspace directory is named `petstore`
- **THEN** the function is named `imposter-petstore`

#### Scenario: Directory already prefixed
- **WHEN** no `functionName` is configured and the workspace directory is named `imposter-orders`
- **THEN** the function is named `imposter-orders`

### Requirement: AWS Lambda function creation and update
If the function does not exist the CLI SHALL create it with `memory` MB of memory (default 768) and the `architecture` setting (`x86_64` by default, or `arm64`), using the `provided.al2023` runtime for 5.x engine versions and the Java 11 runtime otherwise; if it exists its code SHALL be updated. `snapStart=true` SHALL enable SnapStart on published versions for the Java runtime, and SHALL be ignored with a warning for `provided.al2023`.

#### Scenario: First deployment to Lambda
- **WHEN** the function does not exist and the user runs `imposter remote deploy` with default settings
- **THEN** a function with 768 MB of memory and `x86_64` architecture is created

#### Scenario: Redeployment updates code
- **WHEN** the function already exists and the user runs `imposter remote deploy`
- **THEN** the existing function's code is updated rather than a new function being created

#### Scenario: SnapStart with the native engine
- **WHEN** `snapStart=true` and `engineVersion=5` are configured and the user runs `imposter remote deploy`
- **THEN** the CLI logs a warning that SnapStart is not supported by the runtime and deploys without it

### Requirement: AWS Lambda versions, alias and function URL
`publishVersion=true` SHALL publish a new function version, and `createAlias=true` SHALL create or update an alias named `live` pointing at it (or at `$LATEST`). A function URL with authentication type `NONE` SHALL be created for the function, or the `live` alias, if absent. `anonAccess=true` SHALL grant public permission to invoke the function URL; otherwise that permission SHALL be removed.

#### Scenario: Alias with published version
- **WHEN** `publishVersion=true` and `createAlias=true` are configured and the user runs `imposter remote deploy`
- **THEN** a new version is published, the `live` alias points at it, and the function URL is attached to the alias

#### Scenario: Anonymous access
- **WHEN** `anonAccess=true` is configured and the user runs `imposter remote deploy`
- **THEN** a permission allowing anyone to invoke the function URL is added

### Requirement: Deploy to Mocks Cloud
Deploying to `mockscloud` MUST fail if `url` is empty or no token is stored for it. Otherwise, using the token as a bearer token, the CLI SHALL create a mock if no `mockId` is configured (saving the new ID), set its state to `DRAFT`, upload each regular, non-hidden top-level file in the workspace directory, delete remote files absent locally, set the state to `LIVE`, and wait up to 120 seconds for status `ACTIVE`, failing on status `FAILED` or timeout.

#### Scenario: Missing token
- **WHEN** the active remote is `mockscloud` with no token stored and the user runs `imposter remote deploy`
- **THEN** the CLI exits with a fatal error containing `auth token cannot be null`

#### Scenario: First deployment to Mocks Cloud
- **WHEN** a token is configured, no `mockId` is set, and the user runs `imposter remote deploy`
- **THEN** a new mock is created and its ID is saved as `mockId`
- **AND** the local configuration files are uploaded and the mock is set live

### Requirement: Deployment result
After a successful deployment the CLI SHALL log `deployed workspace '<name>'` followed by `Base URL:`, `Spec:` and `Status:` lines. The status URL SHALL be the base URL joined with `/system/status`. For `awslambda` the base URL SHALL be the function URL and the spec URL SHALL be empty; for `mockscloud` the base and spec URLs SHALL be those reported by the service. Any deployment error MUST cause a fatal error.

#### Scenario: Endpoint details after deployment
- **WHEN** a Lambda deployment succeeds with function URL `https://abc.lambda-url.us-east-1.on.aws/`
- **THEN** the CLI logs the base URL and a status URL ending in `/system/status`

### Requirement: Undeploy
`imposter remote undeploy` SHALL remove the active workspace's deployment, logging `workspace '<name>' is undeployed from remote` on success. For `awslambda` it SHALL delete the Lambda function, succeeding without error if the function does not exist. For `mockscloud` it SHALL set the mock state back to `DRAFT`.

#### Scenario: Undeploy a Lambda function that does not exist
- **WHEN** the active remote is `awslambda` and no function with the derived name exists
- **THEN** `imposter remote undeploy` completes successfully

#### Scenario: Undeploy from Mocks Cloud
- **WHEN** the active remote is `mockscloud` and the user runs `imposter remote undeploy`
- **THEN** the mock's state is set to `DRAFT`

### Requirement: Remote status
`imposter remote status` SHALL log `Workspace '<name>' remote status: <status>` and `Last modified: <time>` (`never` if unknown). For `awslambda` the status SHALL be the function's state, or `not deployed` if it does not exist; for `mockscloud` it SHALL be the status reported by the service. When the status is `ACTIVE` (case-insensitively) the CLI SHALL also show the `Base URL:`, `Spec:` and `Status:` lines, or log a warning if they cannot be retrieved.

#### Scenario: Lambda not deployed
- **WHEN** the active remote is `awslambda` and the function does not exist
- **THEN** the CLI logs `remote status: not deployed` and `Last modified: never`

#### Scenario: Active deployment
- **WHEN** the remote reports status `Active`
- **THEN** the output also includes the base URL and status URL of the deployment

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
