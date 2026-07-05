package main

import "fmt"

func main() {

	var tasks = []string{"Watch SCARFACE", "Do your home work"}

	for index,task := range tasks {
		fmt.Printf("%d. %s\n", index+1, task)
	}
}