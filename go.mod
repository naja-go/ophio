module github.com/naja-go/ophio

go 1.23.0

require (
	github.com/go-viper/mapstructure/v2 v2.4.0
	github.com/mitchellh/copystructure v1.2.0
	github.com/naja-go/ophio/maps v0.0.0-20261201141546-280266da33cb
)

require github.com/mitchellh/reflectwalk v1.0.2 // indirect

replace github.com/naja-go/ophio/maps => ./maps
