package main

import (
	"fmt"
	"log"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/json"
	"github.com/naja-go/ophio/providers/file"
)

// Global ophio instance. Use . as the key path delimiter. This can be / or anything.
var k = ophio.New(".")

func main() {
	// Load JSON config.
	if err := k.Load(file.Provider("mock/mock.json"), json.Parser()); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	type rootFlat struct {
		Type                        string            `ophio:"type"`
		Empty                       map[string]string `ophio:"empty"`
		Parent1Name                 string            `ophio:"parent1.name"`
		Parent1ID                   int               `ophio:"parent1.id"`
		Parent1Child1Name           string            `ophio:"parent1.child1.name"`
		Parent1Child1Type           string            `ophio:"parent1.child1.type"`
		Parent1Child1Empty          map[string]string `ophio:"parent1.child1.empty"`
		Parent1Child1Grandchild1IDs []int             `ophio:"parent1.child1.grandchild1.ids"`
		Parent1Child1Grandchild1On  bool              `ophio:"parent1.child1.grandchild1.on"`
	}

	// Unmarshal the whole root with FlatPaths: True.
	var o1 rootFlat
	k.UnmarshalWithConf("", &o1, ophio.UnmarshalConf{Tag: "ophio", FlatPaths: true})
	fmt.Println(o1)

	// Unmarshal a child structure of "parent1".
	type subFlat struct {
		Name                 string            `ophio:"name"`
		ID                   int               `ophio:"id"`
		Child1Name           string            `ophio:"child1.name"`
		Child1Type           string            `ophio:"child1.type"`
		Child1Empty          map[string]string `ophio:"child1.empty"`
		Child1Grandchild1IDs []int             `ophio:"child1.grandchild1.ids"`
		Child1Grandchild1On  bool              `ophio:"child1.grandchild1.on"`
	}

	var o2 subFlat
	k.UnmarshalWithConf("parent1", &o2, ophio.UnmarshalConf{Tag: "ophio", FlatPaths: true})
	fmt.Println(o2)
}
