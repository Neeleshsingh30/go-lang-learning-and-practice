package main

import "fmt"

func emptyStringArray() {
	var name [5]string

	fmt.Println("empty string array: ", name)
}
func main() {
	// fmt.Println("I am learning array in golang")
	// var cars = [4]string{"BMW", "Volvo", "Ford", "Mazda"}
	// fmt.Println("the cars are: ", cars)
	// fmt.Print("-----------------------------------\n")
	// fmt.Println("the first car is: ", cars[0])
	// fmt.Println("the second car is: ", cars[1])
	// fmt.Println("the third car is: ", cars[2])
	// fmt.Println("the fourth car is: ", cars[3])
	// fmt.Print("-----------------------------------")
	// fmt.Println("\n length of the array is : ", len(cars))
	// fmt.Println(("------------------------------------------"))
	// fmt.Println(" name of the car at index 2 is : ", cars[2])
	// fmt.Println("------------------------------------------")

	var price = [5]int{}
	price[1] = 200
	price[3] = 400
	fmt.Println("price is : ", price)
	fmt.Println("------------------------------------------")
	fmt.Printf("price array is : %v\n", price)
	fmt.Printf("------------------------------------------\n")
	fmt.Printf("length of the price array is : %d\n", len(price))
	fmt.Println("------------------------------------------")

	//  printing empty string array
	emptyStringArray()
}

// fmt.Println("length of the price array is : ", len(price))
// fmt.Println("------------------------------------------")
