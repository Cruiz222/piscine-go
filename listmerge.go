package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListMerge(l1 *List, l2 *List) {
	if l2.Head == nil {
		return // l2 is empty, nothing to merge
	}

	if l1.Head == nil {
		// l1 is empty, so l1 becomes l2
		l1.Head = l2.Head
		l1.Tail = l2.Tail
	} else {
		// l1 is not empty, attach l2 to the end of l1
		l1.Tail.Next = l2.Head
		l1.Tail = l2.Tail
	}

	// Clear l2 since its nodes are now part of l1
	l2.Head = nil
	l2.Tail = nil
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data}
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
	} else {
		l.Tail.Next = newNode
		l.Tail = newNode
	}
}
