package main

import (
	"fmt"
	"strconv"
)

func main() {
	var num int = 2
	fmt.Println("Value of num:", num)
	fmt.Printf("type of num: %T\n", num)
	fmt.Println("-----------------------------")

	num = 1234
	str := strconv.Itoa(num)
	fmt.Println("String value:", str)
	fmt.Printf("type of str: %T\n", str)
	fmt.Println("-----------------------------")
	//  convert string back to int

	number_string := "564"
	number_int, _ := strconv.Atoi(number_string)
	number_int = number_int + 100
	fmt.Println("Integer value:", number_int)
	fmt.Printf("type of number_int: %T\n", number_int)
	fmt.Println("-----------------------------")

	// convert into flaot64
	float_str := "3.1415"
	float_num, _ := strconv.ParseFloat(float_str, 64)
	fmt.Println("Float value:", float_num)
	fmt.Printf("type of float_num: %T\n", float_num)
	fmt.Println("-----------------------------")

	// convert float64 to int
	int_from_float := "31.99"
	float_value, _ := strconv.ParseFloat(int_from_float, 64)
	int_from_float = strconv.Itoa(int(float_value))
	fmt.Println("Integer from float value:", int_from_float)
	fmt.Println("-----------------------------")
}
