package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListRemoveIf(l *List, data_ref interface{}) {
	// Remove all matching nodes from the beginning
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// If list became empty, update Tail to nil
	if l.Head == nil {
		l.Tail = nil
		return
	}

	// Remove matching nodes from the rest of the list
	current := l.Head
	for current.Next != nil {
		if current.Next.Data == data_ref {
			current.Next = current.Next.Next
			// If we removed the last node, update Tail
			if current.Next == nil {
				l.Tail = current
			}
		} else {
			current = current.Next
		}
	}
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
