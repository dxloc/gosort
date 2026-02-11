package gosort

import (
	"reflect"
)

type InsertionSorter[T any] struct {
	s Stats
}

func insertionSort[T any](a []T, id uint64, s *Stats) {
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

	for i := 0; i < n; i++ {
		for j := i; j > 0; j-- {
			s.IncStatCmp(id, 1)
			if c(a[j-1], a[j]) > 0 {
				swap(j-1, j)
				s.IncStatSwap(id, 1)
			} else {
				break
			}
		}
	}
}

func (s *InsertionSorter[T]) Sort(a []T, id uint64) {
	insertionSort(a, id, &s.s)
}

func (s *InsertionSorter[T]) Stats(id uint64) (SortStat, bool) {
	stats, ok := s.s.stats[id]
	return stats, ok
}

func NewInsertionSorter[T any]() Sorter[T] {
	return &InsertionSorter[T]{Stats{
		stats: make(map[uint64]SortStat),
	}}
}
