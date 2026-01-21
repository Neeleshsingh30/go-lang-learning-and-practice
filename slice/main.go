package main

import "fmt"

func main() {
	// numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// fmt.Println("Original slices: ", numbers)
	// fmt.Println("---------------------------")
	// fmt.Printf("numbers has data type of : %T\n)", numbers)
	// fmt.Println("---------------------------------")
	// numbers = append(numbers, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20)
	// fmt.Println("After appending new elements: ", numbers)
	// fmt.Println("---------------------------------")

	// // slicing the slice through index
	// sliceNumbers := numbers[5:15]
	// fmt.Println("Sliced numbers from index 5 to 15: ", sliceNumbers)
	// fmt.Println("---------------------------------")
	// // slicing the slice from start to index
	// sliceNumbersStart := numbers[:10]
	// fmt.Println("Sliced numbers from start to index 10: ", sliceNumbersStart)
	// fmt.Println("---------------------------------")
	// fmt.Println("slice :", numbers)
	// fmt.Println("length :", len(numbers))
	// fmt.Println("capacity :", cap(numbers))
	// fmt.Println("---------------------------------")
	// slicing the slice from index to end

	nums := make([]int, 5, 8)
	// fmt.Println("Sliced numbers from index 3 to end: ", sliceNumbersEnd)
	// fmt.Println("---------------------------------")
	nums = append(nums, 4)
	fmt.Println("slice :", nums)
	fmt.Println("length :", len(nums))
	fmt.Println("capacity :", cap(nums))
	fmt.Println("---------------------------------")

}
