package main

import "fmt"

func main() {
	// 	for i := 0; i < 5; i++ {
	// 		fmt.Println("The value of i is: ", i)
	// 	}
	// }

	// counter := 0
	// for {
	// 	fmt.Println("counter value is : ", counter)
	// 	counter++
	// 	if counter == 100 {
	// 		break
	// 	}
	// }

	numbers := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	for index, value := range numbers {
		fmt.Printf("The index is %d and the value is %d\n", index, value)
		fmt.Printf("---------------------------------\n")
		fmt.Println("length of the slice is : ", len(numbers))
		fmt.Println("-------------------------------------")
		fmt.Println("capacity of the slice is : ", cap(numbers))
		fmt.Println("-------------------------------------")
		fmt.Print("Slice elements are : ")
		fmt.Println(" total elements are : ", (numbers))
		fmt.Println("-------------------------------------")
	}

	data := "Golang for loop"
	for index, char := range data {
		fmt.Println("The index is ", index, " and the character is ", string(char))
		fmt.Println("---------------------------------------")

	}
}
