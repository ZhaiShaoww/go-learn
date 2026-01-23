package main

import (
	"fmt"

	"www.github.com/learning/grammer_advance"
)

func interfaceDemo() {
	var person grammer_advance.Person
	fmt.Println(person)
}

func main() {
	// interfaceDemo()
	grammer_advance.ConcurrentDemo()
}