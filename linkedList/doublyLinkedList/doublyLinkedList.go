package doublyLinkedList

type DoublyLinkedList struct {
	Data int
	Next *DoublyLinkedList
	Prev *DoublyLinkedList
}

func NewDoublyLinkedList(data int) *DoublyLinkedList {
	return &DoublyLinkedList{
		Data: data,
		Next: nil,
	}

}
