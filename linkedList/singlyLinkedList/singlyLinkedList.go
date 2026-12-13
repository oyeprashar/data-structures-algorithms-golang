package singlyLinkedList

/*
	On production, we need getters and setters but for interviews we keep them exported for ease and
	faster problem solving
*/

type LinkedList struct {
	Next *LinkedList
	Data int
}

func NewLinkedList(data int) *LinkedList {
	return &LinkedList{
		Next: nil,
		Data: data,
	}
}
