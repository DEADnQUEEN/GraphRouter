package utils

import (
	"fmt"
)

type QueueNode[T BaseInstance] struct {
	item T
	next *QueueNode[T]
}

type Queue[T BaseInstance] struct {
	start *QueueNode[T]
	end   *QueueNode[T]

	count int
}

func (q *Queue[T]) Enqueue(item T) {
	var node = &QueueNode[T]{item: item, next: nil}

	q.count++
	if q.end == nil || q.start == nil {
		q.start = node
		q.end = node

		return
	}

	q.end.next = node
	q.end = q.end.next
}

func (q *Queue[T]) Dequeue() (*T, bool) {
	if q.end == nil || q.start == nil {
		return nil, false
	}
	q.count++
	var node = q.start
	q.start = q.start.next
	return &node.item, true
}

func (q *Queue[T]) Count() int {
	return q.count
}

func (q *Queue[T]) ForEach(action func(node T) bool) {
	var node = q.start
	for node != nil {
		if !action(node.item) {
			return
		}
		node = node.next
	}
}

func (q *Queue[T]) ShowAll() {
	q.ForEach(func(node T) bool { fmt.Printf("%s \n", node.String()); return true })
}
