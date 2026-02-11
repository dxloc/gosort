package gosort

import "sync"

type SortStat struct {
	Nent int
	Cmp  int
	Swap int
}

type Stats struct {
	stats map[uint64]SortStat
	mutex sync.Mutex
}

func (s *Stats) ResetStat(id uint64, nent int) {
	s.stats[id] = SortStat{
		Nent: nent,
		Cmp:  0,
		Swap: 0,
	}
}

func (s *Stats) IncStatCmp(id uint64, n int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	stat := s.stats[id]
	stat.Cmp += n
	s.stats[id] = stat
}

func (s *Stats) IncStatSwap(id uint64, n int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	stat := s.stats[id]
	stat.Swap += n
	s.stats[id] = stat
}

func (s *Stats) GetStatBySqn(id uint64) (SortStat, bool) {
	stat, ok := s.stats[id]
	return stat, ok
}
