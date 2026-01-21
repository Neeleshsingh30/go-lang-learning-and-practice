package main

import (
	"fmt"
	"strings"
)

func main() {
	data := "Neelesh,anshu, rahul, deepak"
	part := strings.Split(data, ",")
	fmt.Println(part)

	str := "one,two,three,four,five,two, two, three"
	count := strings.Count(str, "two")
	fmt.Println("count : ", count)

	// joint two or more strings
	str1 := "Neelesh"
	str2 := "Choursiya"
	result := strings.Join([]string{str1, " ", str2}, "")
	fmt.Println("Joined string :", result)

}
