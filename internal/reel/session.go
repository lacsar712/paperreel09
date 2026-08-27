package reel

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

// CloneSession forks the mother session so the副本 can continue the same
// 节拍: the mother-only独享序号 n is carried over, so the clone's next Inc()
// lands on K+1 instead of restarting at 1 (换卷交接节拍偏移, 工单824).
func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &LiveSession{label: s.label, n: s.n}
}
