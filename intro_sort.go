package gosort

import (
	"sync"
)

type IntroSorter[T any] struct {
	s Stats
}

func _introSort[T any](a []T, lo, hi, maxdepth int, id uint64, s *Stats, c CompareFn[T]) {
	var wg sync.WaitGroup

	if lo >= hi || lo < 0 {
		return
	}

	n := hi - lo + 1
	if n < 16 {
		insertionSort(a[lo:hi+1], id, s)
		return
	}

	if maxdepth == 0 {
		heapSort(a[lo:hi+1], id, s)
		return
	}

	p := partition(a, lo, hi, id, s, c)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_introSort(a, lo, p-1, maxdepth-1, id, s, c)
	}()
	go func() {
		defer wg.Done()
		_introSort(a, p+1, hi, maxdepth-1, id, s, c)
	}()
	wg.Wait()
}

func introSort[T any](a []T, id uint64, s *Stats) {
	n := len(a)
	if n < 2 {
		return
	}

	c := CompareFunc(a[0])
	if c == nil {
		return
	}

	s.ResetStat(id, n)
	maxdepth := 0
	pow2 := 1
	for pow2 < n {
		maxdepth++
		pow2 *= 2
	}

	pivot(a, 0, n-1, id, s, c)
	_introSort(a, 0, n-1, maxdepth, id, s, c)
}

func (i *IntroSorter[T]) Sort(a []T, id uint64) {
	introSort(a, id, &i.s)
}

func (i *IntroSorter[T]) Stats(id uint64) (SortStat, bool) {
	stats, ok := i.s.stats[id]
	return stats, ok
}

func NewIntroSorter[T any]() Sorter[T] {
	return &IntroSorter[T]{Stats{
		stats: make(map[uint64]SortStat),
	}}
}
