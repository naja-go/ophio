package main

import (
	"fmt"

	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/providers/structs"
)

var k = ophio.New(".")

type parentStruct struct {
	Name   string      `ophio:"name"`
	ID     int         `ophio:"id"`
	Child1 childStruct `ophio:"child1"`
}
type childStruct struct {
	Name        string            `ophio:"name"`
	Type        string            `ophio:"type"`
	Empty       map[string]string `ophio:"empty"`
	Grandchild1 grandchildStruct  `ophio:"grandchild1"`
}
type grandchildStruct struct {
	Ids []int `ophio:"ids"`
	On  bool  `ophio:"on"`
}
type sampleStruct struct {
	Type    string            `ophio:"type"`
	Empty   map[string]string `ophio:"empty"`
	Parent1 parentStruct      `ophio:"parent1"`
}

func main() {
	s := sampleStruct{
		Type:  "json",
		Empty: make(map[string]string),
		Parent1: parentStruct{
			Name: "parent1",
			ID:   1234,
			Child1: childStruct{
				Name:  "child1",
				Type:  "json",
				Empty: make(map[string]string),
				Grandchild1: grandchildStruct{
					Ids: []int{1, 2, 3},
					On:  true,
				},
			},
		},
	}

	k.Load(structs.Provider(s, "ophio"), nil)

	fmt.Printf("name is = `%s`\n", k.String("parent1.child1.name"))
}
