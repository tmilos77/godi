package basic

// A comment before imports

import "fmt"

// A comment below imports

// +godi:noop above SomeInterface godoc - related to SomeInterface

// SomeInterface is an example interface.
// Second line of SomeInterface godoc.
// +godi:noop in the godoc of SomeInterface interface
type SomeInterface interface {
	DoSomething()
}

// A comment between SomeInterface and SomeStruct

// +godi:noop above SomeStruct godoc - related to SomeStruct struct

// SomeStruct is an example struct.
// Second line of SomeStruct godoc.
// +godi:noop in the godoc of SomeStruct struct
type SomeStruct struct {
	Field1 string
	Field2 int
}

// A comment between SomeStruct and NewSomeInterface

// +godi:noop above NewSomeInterface godoc - related to NewSomeInterface function

// NewSomeInterface is a constructor for SomeInterface.
// A comment before the NewSomeInterface function.
// +godi:noop before NewSomeInterface function
func NewSomeInterface() SomeInterface {
	if internalFunc() != "" {
		return nil
	}
	return nil
}

// A comment between NewSomeInterface and internalFunc

// +godi:noop before internalFunc function - related to internalFunc function

// internalFunc a godoc comment.
// +godi:noop in the godoc of internalFunc function
func internalFunc() string {
	return fmt.Sprintf("SomeInterface")
}
