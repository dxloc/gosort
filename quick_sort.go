package gosort

import (
	"reflect"
	"sync"
)

type QuickSorter[T any] struct {
	s Stats
}

func pivot[T any](a []T, lo, hi int, id uint64, s *Stats, c CompareFn[T]) {
	swap := reflect.Swapper(a)
	mid := (lo + hi) / 2

	s.IncStatCmp(id, 3)
	if c(a[mid], a[lo]) < 0 {
		swap(lo, mid)
		s.IncStatSwap(id, 1)
	}
	if c(a[hi], a[lo]) < 0 {
		swap(lo, hi)
		s.IncStatSwap(id, 1)
	}
	if c(a[mid], a[hi]) < 0 {
		swap(mid, hi)
		s.IncStatSwap(id, 1)
	}
}

func partition[T any](a []T, lo, hi int, id uint64, s *Stats, c CompareFn[T]) int {
	swap := reflect.Swapper(a)
	pv := a[hi]

	i := lo
	for j := lo; j < hi; j++ {
		s.IncStatCmp(id, 1)
		if c(a[j], pv) <= 0 {
			if i != j {
				swap(i, j)
				s.IncStatSwap(id, 1)
			}
			i++
		}
	}

	if i != hi {
		swap(i, hi)
		s.IncStatSwap(id, 1)
	}

	return i
}

func __quickSort[T any](a []T, lo, hi int, id uint64, s *Stats, c CompareFn[T]) {
	if lo >= hi || lo < 0 {
		return
	}
	p := partition(a, lo, hi, id, s, c)
	__quickSort(a, lo, p-1, id, s, c)
	__quickSort(a, p+1, hi, id, s, c)
}

func _quickSort[T any](a []T, lo, hi int, id uint64, s *Stats, c CompareFn[T]) {
	var wg sync.WaitGroup

	if lo >= hi || lo < 0 {
		return
	}
	if hi-lo < 32 {
		__quickSort(a, lo, hi, id, s, c)
		return
	}

	p := partition(a, lo, hi, id, s, c)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_quickSort(a, lo, p-1, id, s, c)
	}()
	go func() {
		defer wg.Done()
		_quickSort(a, p+1, hi, id, s, c)
	}()
	wg.Wait()
}

func quickSort[T any](a []T, id uint64, s *Stats) {
	n := len(a)
	if n < 2 {
		return
	}

	c := CompareFunc(a[0])
	if c == nil {
		return
	}

	s.ResetStat(id, n)
	pivot(a, 0, n-1, id, s, c)
	_quickSort(a, 0, n-1, id, s, c)
}

func (q *QuickSorter[T]) Sort(a []T, id uint64) {
	quickSort(a, id, &q.s)
}

func (q *QuickSorter[T]) Stats(id uint64) (SortStat, bool) {
	stats, ok := q.s.stats[id]
	return stats, ok
}

func NewQuickSorter[T any]() Sorter[T] {
	return &QuickSorter[T]{Stats{
		stats: make(map[uint64]SortStat),
	}}
}
