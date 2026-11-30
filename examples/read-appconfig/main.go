package main

import (
	"log"
	"os"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/json"
	"github.com/naja-go/ophio/providers/appconfig"
)

// Global ophio instance. Use "." as the key path delimiter. This can be "/" or any character.
var k = ophio.New(".")

func main() {
	provider, err := appconfig.Provider(appconfig.Config{
		Application:   os.Getenv("AWS_APPCONFIG_APPLICATION"),
		ClientID:      os.Getenv("AWS_APPCONFIG_CLIENT_ID"),
		Configuration: os.Getenv("AWS_APPCONFIG_CONFIG_NAME"),
		Environment:   os.Getenv("AWS_APPCONFIG_ENVIRONMENT"),
	})
	if err != nil {
		log.Fatalf("Failed to instantiate appconfig provider: %v", err)
	}

	// Load the provider and parse configuration as JSON.
	if err := k.Load(provider, json.Parser()); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	k.Print()

	// Watch for all configuration updates.
	provider.Watch(func(event any, err error) {
		if err != nil {
			log.Printf("watch error: %v", err)
			return
		}

		log.Println("config changed. Reloading ...")
		k = ophio.New(".")
		k.Load(provider, json.Parser())
		k.Print()
	})

	log.Println("waiting forever.")
	<-make(chan bool)
}
