package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(" learning golang and enjoying")
	file, err := os.Create(("neelesh.txt"))
	if err != nil {
		fmt.Println("Error creating file")
		return
	}
	defer file.Close()

	// write file
	file.WriteString("go file handling\n")
	file.WriteString("enjoying it")

	// read file
	data, err := os.ReadFile("neelesh.txt")
	if err != nil {
		fmt.Println("error reading file")
		return
	}
	fmt.Println(string(data))
}
