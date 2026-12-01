module github.com/naja-go/ophio

go 1.27

require (
	github.com/go-viper/mapstructure/v2 v2.4.0
	github.com/mitchellh/copystructure v1.2.0
	github.com/naja-go/codec v0.0.0-20261201173047-f87873557a3f
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
)

require github.com/mitchellh/reflectwalk v1.0.2 // indirect

replace github.com/naja-go/ophio/maps => ./maps
