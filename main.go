package main

import "fmt"

/*
	using this file as a playground
*/

func main() {

	adj := []int{1, 2, 3}

	for list := range adj {
		fmt.Println(list)
	}

}
