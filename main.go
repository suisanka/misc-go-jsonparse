package main

import (
	"fmt"
	"jsontest/json"
)

func main() {
	input := `{"name": "John Doe", "age": 30, "is_student": false, "grades": [90, 85, 95], "address": null}`
	t := json.MakeTokenizer([]rune(input))
	p := json.MakeParser(t)

	val, err := p.Parse()
	if err != nil {
		panic(err)
	}
	fmt.Printf("parsed: %v\n", val)

	fmt.Printf("stringify: %s\n", json.Stringify(val))
	fmt.Printf("pretty stringify:\n%s\n", json.PrettyStringify(val, "  "))
}
