package binaryTree


/*

	left and right are pointers to type of Node because if there were no pointer
	the compiler wont be able to compute the memory needed to allocate. 

	• Without a pointer :  it is like trying to put a box inside an identical copy of itself forever.
	• With a pointer: just 8 bytes (a memory address) is allocatred for that member var
	

*/
type Node struct {

	Data int
	Left *Node
	Right *Node

}