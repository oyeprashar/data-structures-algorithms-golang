package main

import "fmt"

/*
	using this file as a playground
*/

func modifyInt(ans *int) {
	*ans = 2
}


func modifySlice(someSlice *[]int) {
	*someSlice = append(*someSlice, 123)
}


// map needs no pointer to be modified in place
func modifyMap(someMap map[int]int) {
	someMap[100] = 200
}

func main() {

	var ans int

	modifyInt(&ans)

	fmt.Println("the ans variable is :", ans)

	someSlice := []int{}
	modifySlice(&someSlice)

	fmt.Println("the slice is now :", someSlice)
	

	someMap := make(map[int]int)
	modifyMap(someMap)


	fmt.Println("the map is now :", someMap)







}
