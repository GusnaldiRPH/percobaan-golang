package store

import (
	"sync"
	"time"

	"belajar-go/queue"
)

// Store menyimpan seluruh state antrean di memori dengan akses aman.
type Store struct {
	mu    sync.RWMutex
	state queue.State
}

// New membuat store dengan data seed.
func New() *Store {
	return &Store{state: queue.SeedState()}
}

// Snapshot mengembalikan salinan state agar aman dibaca tanpa mengunci lama.
func (s *Store) Snapshot() queue.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return salinState(s.state)
}

// Update menjalankan perubahan state di bawah lock.
func (s *Store) Update(fn func(*queue.State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.state)
	s.state = queue.NormalisasiHari(s.state, time.Now())
}

// ResetDemo mengembalikan seluruh data ke seed awal.
func (s *Store) ResetDemo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = queue.SeedState()
}

func salinState(s queue.State) queue.State {
	hasil := s
	hasil.Layanan = append([]queue.Layanan(nil), s.Layanan...)

	hasil.Loket = make([]queue.Loket, len(s.Loket))
	for i, l := range s.Loket {
		l.LayananIDs = append([]string(nil), l.LayananIDs...)
		hasil.Loket[i] = l
	}

	hasil.Tiket = append([]queue.Tiket(nil), s.Tiket...)
	return hasil
}
