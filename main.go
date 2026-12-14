package main

/*
	using this file as a playground
*/

import (
	"data-structures-algorithms-golang/binarySearch"
	"fmt"
)

func main() {

	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	searchRes := binarySearch.BinarySearch(0, len(arr)-1, arr, 11)

	fmt.Println(searchRes)

}
