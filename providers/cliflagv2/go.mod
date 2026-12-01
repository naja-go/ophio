module github.com/naja-go/ophio/providers/cliflagv2

go 1.27

require (
	github.com/naja-go/ophio v0.0.0-20261201143152-c72b6f4c6c01
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
	github.com/stretchr/testify v1.9.0
	github.com/urfave/cli/v2 v2.27.6
)

require (
	github.com/cpuguy83/go-md2man/v2 v2.0.6 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/naja-go/codec v0.0.0-20261201173047-f87873557a3f // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/russross/blackfriday/v2 v2.1.0 // indirect
	github.com/xrash/smetrics v0.0.0-20240521201337-686a1a2994c1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/naja-go/ophio/maps => ../../maps

replace github.com/naja-go/ophio => ../..
