package main

import (
	"fmt"
	"log"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/huml"
	"github.com/naja-go/ophio/providers/file"
)

// Global ophio instance. Use "." as the key path delimiter. This can be "/" or any character.
var k = ophio.New(".")

func main() {
	// Load HUML config.
	if err := k.Load(file.Provider("../../mock/mock.huml"), huml.Parser()); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	fmt.Println("app name = ", k.Get("app_name"))
	fmt.Println("version = ", k.Get("version"))
	fmt.Println("debug = ", k.Get("debug"))
	fmt.Println("port = ", k.Get("port"))
	fmt.Println("timeout = ", k.Get("timeout"))

	// Access arrays
	fmt.Println("tags = ", k.Get("tags"))
	fmt.Println("ports = ", k.Get("ports"))

	// Access nested objects
	fmt.Println("database host = ", k.Get("database.host"))
	fmt.Println("database port = ", k.Get("database.port"))
	fmt.Println("database ssl = ", k.Get("database.ssl"))

	// Access deeply nested values
	fmt.Println("http port = ", k.Get("server.http.port"))
	fmt.Println("https cert = ", k.Get("server.https.cert"))

	// Access environment-specific settings
	fmt.Println("dev debug = ", k.Get("environments.development.debug"))
	fmt.Println("prod log level = ", k.Get("environments.production.log_level"))

	// Print the entire config
	fmt.Println("\nFull configuration:")
	k.Print()
}
