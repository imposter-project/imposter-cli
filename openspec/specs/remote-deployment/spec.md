# remote-deployment Specification

## Purpose
`imposter remote` configures and deploys the mock configuration in a workspace directory to a remote target, using the active workspace (see workspace-management) to decide which remote type and settings apply. Two remote types are supported: AWS Lambda (`awslambda`), which deploys the mock as a Lambda function with a function URL, and Mocks Cloud (`mockscloud`), which uploads the configuration to a hosted mock service.

## Requirements

### Requirement: Workspace directory and active workspace
The `remote` subcommands (`set-type`, `config`, `deploy`, `undeploy`, `status`, `show`) SHALL operate on the directory given by the `-w`/`--workspace` flag, defaulting to the current working directory, and SHALL act on that directory's active workspace. The workspace directory SHALL also be the mock configuration directory that is deployed. When there is no active workspace, the `config`, `deploy`, `undeploy`, `status` and `show` subcommands MUST exit with a fatal error containing `no active workspace`.

#### Scenario: No active workspace
- **WHEN** the directory has no active workspace and the user runs `imposter remote show`
- **THEN** the CLI exits with a fatal error `failed to load remote: no active workspace`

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
`imposter remote config key=value [key=value...]` SHALL set each given key on the active workspace's remote, logging `set <key> for remote: <workspace>` for each. Arguments without `=` SHALL be skipped with a warning. Keys not supported by the remote type MUST cause a fatal error containing `unsupported config key: <key>`. When invoked with no arguments, the CLI SHALL print the command usage and `Supported config keys: ...` for the active remote type to standard error and MUST exit with a non-zero status. The supported keys SHALL be:
- `awslambda`: `anonAccess`, `architecture`, `createAlias`, `engineVersion`, `functionName`, `iamRoleName`, `memory`, `publishVersion`, `region`, `s3BucketName`, `s3ObjectKey`, `snapStart`, `uploadToS3`
- `mockscloud`: `mockId`, `token`, `url`

#### Scenario: Set a supported key
- **WHEN** the active remote is `awslambda` and the user runs `imposter remote config functionName=my-mock`
- **THEN** `functionName` is stored as `my-mock`

#### Scenario: Unsupported key
- **WHEN** the active remote is `mockscloud` and the user runs `imposter remote config foo=bar`
- **THEN** the CLI exits with a fatal error containing `unsupported config key: foo`

#### Scenario: No arguments
- **WHEN** the active remote is `mockscloud` and the user runs `imposter remote config`
- **THEN** `Supported config keys: mockId, token, url` is printed to standard error after the usage
- **AND** the CLI exits with status 1

### Requirement: Mocks Cloud credentials
For the `mockscloud` remote, setting `url` SHALL strip any trailing `/`. Setting `token` SHALL NOT store the token in the workspace's remote configuration file; instead it SHALL be stored in the user-level `credentials.json` preferences file (by default in `$HOME/.imposter`), keyed by the remote URL in effect at the time. When the configuration is shown, the token SHALL be displayed obfuscated as eight `*` characters followed by its last four characters, or empty if no token is stored for the URL.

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

### Requirement: Deploy to AWS Lambda
`imposter remote deploy` for the `awslambda` remote SHALL deploy the workspace directory's mock configuration as an AWS Lambda function using the user's default AWS credentials, as follows:
- The `region` setting MUST be non-empty, otherwise deployment SHALL fail; when the `AWS_DEFAULT_REGION` environment variable is set it SHALL take precedence over the configured region.
- The IAM role named by `iamRoleName` (default `ImposterLambdaExecutionRole`) SHALL be used, and SHALL be created with a Lambda trust policy and the `AWSLambdaExecute` managed policy if it does not exist.
- A deployment package SHALL be built in the same way as `imposter bundle -t awslambda`, for the engine version in `engineVersion` (resolved as described in engine-management) and the `architecture` setting (`x86_64` by default, or `arm64`).
- Unless `uploadToS3` is `false`, the package SHALL be uploaded to the S3 bucket named by `s3BucketName` under the key `s3ObjectKey` (default `imposter-bundle.zip`), creating the bucket if needed; when no bucket name is configured, one named `imposter-mock-<random>` SHALL be generated and saved to the remote configuration. When `uploadToS3` is `false` the package SHALL be uploaded directly to Lambda.
- The function name SHALL be `functionName` if set; otherwise it SHALL be derived from the workspace directory name, prefixed with `imposter-` unless it already starts with `imposter` (case-insensitively), and truncated to 64 characters.
- If the function does not exist it SHALL be created with `memory` MB of memory (default 768); if it exists its code SHALL be updated. Engine versions in the 5.x line SHALL use the `provided.al2023` runtime; other versions SHALL use the Java 11 runtime.
- `snapStart=true` SHALL enable SnapStart on published versions for the Java runtime; for the `provided.al2023` runtime the CLI SHALL log a warning and ignore it.
- `publishVersion=true` SHALL publish a new function version, and `createAlias=true` SHALL create or update an alias named `live` pointing at the published version (or `$LATEST`).
- A function URL with no authentication type SHALL be created for the function (or the `live` alias) if one does not exist. `anonAccess=true` SHALL grant public permission to invoke the function URL; otherwise that permission SHALL be removed.

#### Scenario: First deployment to Lambda
- **WHEN** the active remote is `awslambda` with default settings in directory `petstore`, `AWS_DEFAULT_REGION` is not set, and the user runs `imposter remote deploy`
- **THEN** a Lambda function named `imposter-petstore` is created in `us-east-1` with a function URL
- **AND** a generated S3 bucket name is saved to the workspace's remote configuration

#### Scenario: Redeployment updates code
- **WHEN** the function already exists and the user runs `imposter remote deploy`
- **THEN** the existing function's code is updated rather than a new function being created

#### Scenario: SnapStart with the native engine
- **WHEN** `snapStart=true` and `engineVersion=5` are configured and the user runs `imposter remote deploy`
- **THEN** the CLI logs a warning that SnapStart is not supported by the runtime and deploys without it

### Requirement: Deploy to Mocks Cloud
`imposter remote deploy` for the `mockscloud` remote MUST fail if the `url` is empty or no token is stored for it. Otherwise it SHALL authenticate with the stored token as a bearer token and SHALL: create a new mock if no `mockId` is configured, saving the returned ID to the remote configuration; set the mock state to `DRAFT`; upload each regular, non-hidden top-level file in the workspace directory; delete remote files that are not present locally; set the mock state to `LIVE`; and wait up to 120 seconds for the mock status to become `ACTIVE`, failing if the status becomes `FAILED` or the wait times out.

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
`imposter remote status` SHALL log `Workspace '<name>' remote status: <status>` and `Last modified: <time>`, showing `never` when no last-modified time is known. For `awslambda` the status SHALL be the Lambda function's state, or `not deployed` if the function does not exist; for `mockscloud` it SHALL be the status reported by the service. When the status is `ACTIVE` (compared case-insensitively) the CLI SHALL also show the `Base URL:`, `Spec:` and `Status:` endpoint lines, logging a warning instead if they cannot be retrieved.

#### Scenario: Lambda not deployed
- **WHEN** the active remote is `awslambda` and the function does not exist
- **THEN** the CLI logs `remote status: not deployed` and `Last modified: never`

#### Scenario: Active deployment
- **WHEN** the remote reports status `Active`
- **THEN** the output also includes the base URL and status URL of the deployment
