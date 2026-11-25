package manager

import "sync"

type Sequencer struct {
	mu    sync.Mutex
	index uint16
}

func (s *Sequencer) Next() uint16 {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.index == 65535 {
		// we skip 0
		s.index = 1
	} else {
		s.index += 1
	}
	return s.index
}
