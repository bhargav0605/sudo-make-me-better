type listNode struct {
	value int
	next  *listNode
}

type LinkedList struct {
	head *listNode
	tail *listNode
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

func (ll *LinkedList) nodeAt(index int) *listNode {
	if index < 0 {
		return nil
	}

	current := ll.head
	for i := 0; i < index && current != nil; i++ {
		current = current.next
	}
	return current
}

func (ll *LinkedList) Get(index int) int {
	node := ll.nodeAt(index)
	if node == nil {
		return -1
	}
	return node.value
}

func (ll *LinkedList) InsertHead(val int) {
	node := &listNode{value: val, next: ll.head}
	ll.head = node

	if ll.tail == nil {
		ll.tail = node
	}
}

func (ll *LinkedList) InsertTail(val int) {
	node := &listNode{value: val}

	if ll.tail == nil {
		ll.head = node
	} else {
		ll.tail.next = node
	}
	ll.tail = node
}

func (ll *LinkedList) Remove(index int) bool {
	if index < 0 || ll.head == nil {
		return false
	}

	if index == 0 {
		ll.head = ll.head.next
		if ll.head == nil {
			ll.tail = nil
		}
		return true
	}

	prev := ll.nodeAt(index - 1)
	if prev == nil || prev.next == nil {
		return false
	}

	removed := prev.next
	prev.next = removed.next
	if removed == ll.tail {
		ll.tail = prev
	}
	return true
}

func (ll *LinkedList) GetValues() []int {
	values := []int{}
	for current := ll.head; current != nil; current = current.next {
		values = append(values, current.value)
	}
	return values
}