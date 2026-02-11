package gosort

import (
	"reflect"
)

type HeapSorter[T any] struct {
	s Stats
}

func iLeftChild(i int) int {
	return 2*i + 1
}

func heapSort[T any](a []T, id uint64, s *Stats) {
	if len(a) < 2 {
		return
	}

	c := CompareFunc(a[0])
	if c == nil {
		return
	}

	swap := reflect.Swapper(a)
	n := len(a)

	s.ResetStat(id, n)
	start := n / 2
	end := n

	for end > 1 {
		if start > 0 {
			start--
		} else {
			end--
			swap(end, 0)
			s.IncStatSwap(id, 1)
		}

		root := start

		for iLeftChild(root) < end {
			child := iLeftChild(root)
			s.IncStatCmp(id, 2)

			if child+1 < end && c(a[child], a[child+1]) < 0 {
				child++
			}
			if c(a[root], a[child]) >= 0 {
				break
			}

			swap(root, child)
			s.IncStatSwap(id, 1)

			root = child
		}
	}
}

func (s *HeapSorter[T]) Sort(a []T, id uint64) {
	heapSort(a, id, &s.s)
}

func (s *HeapSorter[T]) Stats(id uint64) (SortStat, bool) {
	stats, ok := s.s.stats[id]
	return stats, ok
}

func NewHeapSorter[T any]() Sorter[T] {
	return &HeapSorter[T]{Stats{
		stats: make(map[uint64]SortStat),
	}}
}
