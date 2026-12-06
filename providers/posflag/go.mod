module github.com/naja-go/ophio/providers/posflag

go 1.27

require (
	github.com/naja-go/gpflag v0.0.0-20261206132750-41ed79d45e92
	github.com/naja-go/ophio v0.0.0-20261204175619-cb57dfb8c177
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
)

require (
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/naja-go/codec v0.0.0-20261204173836-387c99432f67 // indirect
)

replace github.com/naja-go/ophio/maps => ../../maps

replace github.com/naja-go/ophio => ../..
