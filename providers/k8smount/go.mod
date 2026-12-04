module github.com/naja-go/ophio/providers/k8smount

go 1.27

require (
	github.com/fsnotify/fsnotify v1.9.0
	github.com/naja-go/ophio v0.0.0-20261201143152-c72b6f4c6c01
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/naja-go/codec v0.0.0-20261204173836-387c99432f67 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/sys v0.13.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/naja-go/ophio/maps => ../../maps

replace github.com/naja-go/ophio => ../..
