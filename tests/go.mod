module github.com/naja-go/ophio/tests

go 1.27

replace (
	github.com/naja-go/ophio => ..
	github.com/naja-go/ophio/maps => ../maps
	github.com/naja-go/ophio/parsers/dotenv => ../parsers/dotenv
	github.com/naja-go/ophio/parsers/hcl => ../parsers/hcl
	github.com/naja-go/ophio/parsers/hjson => ../parsers/hjson
	github.com/naja-go/ophio/parsers/json => ../parsers/json
	github.com/naja-go/ophio/parsers/toml => ../parsers/toml
	github.com/naja-go/ophio/parsers/yaml => ../parsers/yaml
	github.com/naja-go/ophio/providers/basicflag => ../providers/basicflag
	github.com/naja-go/ophio/providers/confmap => ../providers/confmap
	github.com/naja-go/ophio/providers/env => ../providers/env
	github.com/naja-go/ophio/providers/file => ../providers/file
	github.com/naja-go/ophio/providers/fs => ../providers/fs
	github.com/naja-go/ophio/providers/posflag => ../providers/posflag
	github.com/naja-go/ophio/providers/rawbytes => ../providers/rawbytes
	github.com/naja-go/ophio/providers/structs => ../providers/structs
)

require (
	github.com/go-viper/mapstructure/v2 v2.4.0
	github.com/naja-go/gpflag v0.0.0-20261206140529-7f2a6125bc98
	github.com/naja-go/ophio v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
	github.com/naja-go/ophio/parsers/dotenv v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/hcl v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/hjson v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/json v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/toml v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/parsers/yaml v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/basicflag v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/confmap v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/env v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/file v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/fs v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/posflag v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/rawbytes v0.0.0-00010101000000-000000000000
	github.com/naja-go/ophio/providers/structs v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.9.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/fatih/structs v1.1.0 // indirect
	github.com/fsnotify/fsnotify v1.9.0 // indirect
	github.com/hashicorp/hcl v1.0.0 // indirect
	github.com/hjson/hjson-go/v4 v4.6.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/naja-go/codec v0.0.0-20261204173836-387c99432f67 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.3 // indirect
	golang.org/x/sys v0.32.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
