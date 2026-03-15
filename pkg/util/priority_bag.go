package util

import "iter"

const MaxPriority = 1000

type PriorityBag[T any] struct {
	items map[int][]T
}

func NewPriorityBag[T any]() *PriorityBag[T] {
	return &PriorityBag[T]{
		items: make(map[int][]T),
	}
}

func (pb *PriorityBag[T]) Add(item T, priority int) {
	if priority > MaxPriority {
		priority = MaxPriority
	}
	pb.items[priority] = append(pb.items[priority], item)
}

func (pb *PriorityBag[T]) IterateAll() iter.Seq[T] {
	return func(yield func(T) bool) {
		for priority := 0; priority <= MaxPriority; priority++ {
			if items, exists := pb.items[priority]; exists {
				for _, item := range items {
					if !yield(item) {
						return
					}
				}
			}
		}
	}
}

func (pb *PriorityBag[T]) GetAll() []T {
	var result []T
	for priority := 0; priority <= MaxPriority; priority++ {
		if items, exists := pb.items[priority]; exists {
			result = append(result, items...)
		}
	}
	return result
}
