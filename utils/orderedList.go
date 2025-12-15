package utils

import (
	"errors"
	"fmt"
)

type OrderedNode[T Comparable] struct {
	item *T
	next *OrderedNode[T]
}

type OrderedList[T Comparable] struct {
	start *OrderedNode[T]
	count int
}

func (o *OrderedList[T]) GetLength() int {
	return o.count
}

func (o *OrderedList[T]) AddInOrder(item T) {
	o.count++
	var insertNode = &OrderedNode[T]{item: &item}
	if o.start == nil {
		o.start = insertNode
		return
	}

	var itemWeight = (item).GetObjectWeight()

	if o.start.next == nil {
		if (*o.start.item).GetObjectWeight() > itemWeight {
			o.start.next = insertNode
		} else {
			insertNode.next = o.start
			o.start = insertNode
		}
		return
	}

	var last = o.start
	for last.next != nil {
		if (*last.item).GetObjectWeight() > itemWeight {
			insertNode.next = last.next
			last.next = insertNode
			return
		}

		last = last.next
	}

	last.next = insertNode
}

func (o *OrderedList[T]) RemoveItem(item *T) bool {
	if o.start == nil {
		return false
	}
	if o.start.item == item {
		o.start = o.start.next
		return true
	}

	var node = o.start
	for node.next != nil {
		if node.next.item == item {
			return true
		}
		node = node.next
	}

	return false
}

func (o *OrderedList[T]) GetFromOrder() (*T, error) {
	if o.start == nil {
		return nil, errors.New("")
	}

	o.count--
	var node = o.start
	o.start = o.start.next
	return node.item, nil
}

func (o *OrderedList[T]) ShowAll() {
	o.ForEach(func(node T) bool { fmt.Printf("%s \n", node.ToString()); return true })
}

func (o *OrderedList[T]) ForEach(action func(node T) bool) {
	var node = o.start
	for node != nil {
		if !action(*node.item) {
			return
		}
		node = node.next
	}
}

func Reorder[T Comparable](order OrderedList[T]) *OrderedList[T] {
	var ordered = OrderedList[T]{}

	order.ForEach(func(node T) bool {
		ordered.AddInOrder(node)
		return true
	})

	return &ordered
}
