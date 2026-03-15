package main

import (
	"fmt"

	"github.com/tmilos/godi"
	"github.com/tmilos/godi/examples/basic/internal/di"
	"github.com/tmilos/godi/examples/basic/pkg"
)

func main() {
	c := godi.New(di.MethodMap)
	if _, err := c.Invoke(func(app pkg.App) error {
		fmt.Println("Hello from main!")
		x := app.Run(1, 2)
		fmt.Println(x)
		return nil
	}); err != nil {
		panic(err)
	}
}
