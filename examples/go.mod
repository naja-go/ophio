module github.com/naja-go/ophio/examples

go 1.27

require (
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.8.2
	github.com/aws/aws-sdk-go-v2 v1.36.3
	github.com/aws/aws-sdk-go-v2/config v1.29.14
	github.com/aws/aws-sdk-go-v2/service/ssm v1.58.2
	github.com/hashicorp/consul/api v1.32.0
	github.com/naja-go/gpflag v0.0.0-20261206140529-7f2a6125bc98
	github.com/naja-go/ophio v0.0.0-20261201143152-c72b6f4c6c01
	github.com/naja-go/ophio/parsers/huml v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/json v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/toml v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/yaml v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/appconfig v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/azkeyvault v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/confmap v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/consul v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/env v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/etcd v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/file v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/k8smount v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/kiln v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/parameterstore v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/posflag v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/rawbytes v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/s3 v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/structs v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/vault v0.0.0-00010101000000-000000000000
	go.etcd.io/etcd/client/v3 v3.5.21
)

require (
	filippo.io/age v1.2.1 // indirect
	filippo.io/edwards25519 v1.1.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.18.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.11.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets v1.3.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/internal v1.1.1 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.4.2 // indirect
	github.com/BurntSushi/toml v1.5.0 // indirect
	github.com/alecthomas/kong v1.12.0 // indirect
	github.com/armon/go-metrics v0.4.1 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.17.67 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.16.30 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.3.34 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.6.34 // indirect
	github.com/aws/aws-sdk-go-v2/internal/ini v1.8.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/appconfig v1.37.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.12.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.12.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.25.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.30.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.33.19 // indirect
	github.com/aws/smithy-go v1.22.3 // indirect
	github.com/cenkalti/backoff/v4 v4.3.0 // indirect
	github.com/coreos/go-semver v0.3.1 // indirect
	github.com/coreos/go-systemd/v22 v22.5.0 // indirect
	github.com/fatih/color v1.18.0 // indirect
	github.com/fatih/structs v1.1.0 // indirect
	github.com/fsnotify/fsnotify v1.9.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.6 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.2.2 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-hclog v1.6.3 // indirect
	github.com/hashicorp/go-immutable-radix v1.3.1 // indirect
	github.com/hashicorp/go-metrics v0.5.4 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/hashicorp/go-rootcerts v1.0.2 // indirect
	github.com/hashicorp/go-secure-stdlib/parseutil v0.2.0 // indirect
	github.com/hashicorp/go-secure-stdlib/strutil v0.1.2 // indirect
	github.com/hashicorp/go-sockaddr v1.0.7 // indirect
	github.com/hashicorp/golang-lru v1.0.2 // indirect
	github.com/hashicorp/hcl v1.0.1-vault-7 // indirect
	github.com/hashicorp/serf v0.10.2 // indirect
	github.com/hashicorp/vault/api v1.23.0 // indirect
	github.com/huml-lang/go-huml v0.2.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/go-homedir v1.1.0 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/naja-go/codec v0.0.0-20261204173836-387c99432f67 // indirect
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/rhnvrm/simples3 v0.8.4 // indirect
	github.com/ryanuber/go-glob v1.0.0 // indirect
	github.com/thunderbottom/kiln v1.0.3 // indirect
	go.etcd.io/etcd/api/v3 v3.5.21 // indirect
	go.etcd.io/etcd/client/pkg/v3 v3.5.21 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.27.0 // indirect
	go.yaml.in/yaml/v3 v3.0.3 // indirect
	golang.org/x/crypto v0.55.0 // indirect
	golang.org/x/exp v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/term v0.45.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	golang.org/x/time v0.15.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/grpc v1.83.2 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace github.com/naja-go/ophio/parsers/huml => ../parsers/huml

replace github.com/naja-go/ophio/parsers/json => ../parsers/json

replace github.com/naja-go/ophio/parsers/toml => ../parsers/toml

replace github.com/naja-go/ophio/parsers/yaml => ../parsers/yaml

replace github.com/naja-go/ophio/providers/appconfig => ../providers/appconfig

replace github.com/naja-go/ophio/providers/azkeyvault => ../providers/azkeyvault

replace github.com/naja-go/ophio/providers/confmap => ../providers/confmap

replace github.com/naja-go/ophio/providers/consul => ../providers/consul

replace github.com/naja-go/ophio/providers/env => ../providers/env

replace github.com/naja-go/ophio/providers/etcd => ../providers/etcd

replace github.com/naja-go/ophio/providers/file => ../providers/file

replace github.com/naja-go/ophio/providers/k8smount => ../providers/k8smount

replace github.com/naja-go/ophio/providers/kiln => ../providers/kiln

replace github.com/naja-go/ophio/providers/parameterstore => ../providers/parameterstore

replace github.com/naja-go/ophio/providers/posflag => ../providers/posflag

replace github.com/naja-go/ophio/providers/rawbytes => ../providers/rawbytes

replace github.com/naja-go/ophio/providers/s3 => ../providers/s3

replace github.com/naja-go/ophio/providers/structs => ../providers/structs

replace github.com/naja-go/ophio/providers/vault => ../providers/vault

replace github.com/naja-go/ophio => ..

replace github.com/naja-go/ophio/maps => ../maps
