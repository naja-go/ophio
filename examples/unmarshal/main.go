package main

import (
	"fmt"
	"log"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/json"
	"github.com/naja-go/ophio/providers/file"
)

// Global ophio instance. Use . as the key path delimiter. This can be / or anything.
var (
	k      = ophio.New(".")
	parser = json.Parser()
)

func main() {
	// Load JSON config.
	if err := k.Load(file.Provider("mock/mock.json"), parser); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	// Structure to unmarshal nested conf to.
	type childStruct struct {
		Name       string            `ophio:"name"`
		Type       string            `ophio:"type"`
		Empty      map[string]string `ophio:"empty"`
		GrandChild struct {
			Ids []int `ophio:"ids"`
			On  bool  `ophio:"on"`
		} `ophio:"grandchild1"`
	}

	var out childStruct

	// Quick unmarshal.
	k.Unmarshal("parent1.child1", &out)
	fmt.Println(out)

	// Unmarshal with advanced config.
	out = childStruct{}
	k.UnmarshalWithConf("parent1.child1", &out, ophio.UnmarshalConf{Tag: "ophio"})
	fmt.Println(out)

	// Marshal the instance back to JSON.
	// The parser instance can be anything, eg: json.Parser(),
	// yaml.Parser() etc.
	b, _ := k.Marshal(parser)
	fmt.Println(string(b))
}
