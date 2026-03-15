package main

import (
	"fmt"
	"io/ioutil"

	"golang.org/x/mod/modfile"
)

func main() {
	// Create a dummy go.mod file for demonstration
	dummyModContent := []byte(`module example.com/mymodule

go 1.20

require (
	golang.org/x/text v0.3.7
	rsc.io/quote v1.5.2 // indirect
)
`)
	err := ioutil.WriteFile("dummy.go.mod", dummyModContent, 0644)
	if err != nil {
		fmt.Printf("Error creating dummy go.mod: %v\n", err)
		return
	}

	data, err := ioutil.ReadFile("dummy.go.mod")
	if err != nil {
		fmt.Printf("Error reading go.mod: %v\n", err)
		return
	}

	f, err := modfile.Parse("dummy.go.mod", data, nil)
	if err != nil {
		fmt.Printf("Error parsing go.mod: %v\n", err)
		return
	}

	fmt.Printf("Module path: %s\n", f.Module.Mod.Path)
	fmt.Printf("Go version: %s\n", f.Go.Version)

	fmt.Println("Required modules:")
	for _, req := range f.Require {
		fmt.Printf("  - %s %s (indirect: %t)\n", req.Mod.Path, req.Mod.Version, req.Indirect)
	}
}
