package gosort

const (
	IntroSort = iota
	InsertionSort
	QuickSort
	HeapSort
)

type Comparable[T any] interface {
	Compare(T, T) int
}

type Sorter[T any] interface {
	Sort(a []T, id uint64)
	Stats(id uint64) (SortStat, bool)
}

func NewSorter[T any](alg int) Sorter[T] {
	switch alg {
	case IntroSort:
		return NewIntroSorter[T]()
	case InsertionSort:
		return NewInsertionSorter[T]()
	case QuickSort:
		return NewQuickSorter[T]()
	case HeapSort:
		return NewHeapSorter[T]()
	}
	return nil
}
