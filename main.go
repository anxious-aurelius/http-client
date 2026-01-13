package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	fmt.Println("Hello World!!")
	if len(args) < 2 {
		fmt.Println("There should be at least one command line argument supplied.")
	} else {
		fmt.Printf("\nArguments : %v", args[1:])
	}

}
