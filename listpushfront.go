package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil {
		// List is empty - new node becomes both Head and Tail
		l.Head = newNode
		l.Tail = newNode
	} else {
		// List has elements - insert new node before current Head
		newNode.Next = l.Head
		l.Head = newNode
	}
}
