package main

import (
	"fmt"
)

func main() {
	number := 10
	fmt.Println(number)
	fmt.Println(&number)

	
	fmt.Printf("Passed Value Addition: %v\n", addtonumber(number))
	fmt.Printf("number after addtonumber: %v\n", number)
	fmt.Printf("Passed Memory Pointer Addition: %v\n", addtonumberPointer(&number))
	fmt.Printf("number after addtonumberPointer: %v\n", number)
}

func addtonumber(num int) int {
	return num + 10
}

func addtonumberPointer(num *int) int {
	*num += 10
	return *num
}