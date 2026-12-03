package store

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"belajar-go/queue"
)

// Store menyimpan seluruh state antrean di memori dengan akses aman.
// Bila berkas diisi, state juga dipersistensikan ke disk agar bertahan
// setelah server restart.
type Store struct {
	mu     sync.RWMutex
	state  queue.State
	berkas string
}

// New membuat store dengan data seed tanpa persistensi.
func New() *Store {
	return &Store{state: queue.SeedState()}
}

// NewBerkas membuat store yang memuat data dari berkas bila ada.
// Bila berkas belum ada atau rusak, store dimulai dari data seed.
func NewBerkas(berkas string) *Store {
	s := &Store{berkas: berkas, state: queue.SeedState()}
	if err := s.muat(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("gagal membaca data %s: %v (mulai dari seed)", berkas, err)
		}
		if err := s.simpan(); err != nil {
			log.Printf("gagal menyimpan data awal %s: %v", berkas, err)
		}
		return s
	}

	s.state = queue.NormalisasiHari(s.state, time.Now())
	return s
}

func (s *Store) muat() error {
	data, err := os.ReadFile(s.berkas)
	if err != nil {
		return err
	}

	var state queue.State
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	s.state = state
	return nil
}

func (s *Store) simpan() error {
	if s.berkas == "" {
		return nil
	}

	if dir := filepath.Dir(s.berkas); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}

	sementara := s.berkas + ".tmp"
	if err := os.WriteFile(sementara, data, 0o644); err != nil {
		return err
	}
	return os.Rename(sementara, s.berkas)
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
	if err := s.simpan(); err != nil {
		log.Printf("gagal menyimpan data %s: %v", s.berkas, err)
	}
}

// ResetDemo mengembalikan seluruh data ke seed awal.
func (s *Store) ResetDemo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = queue.SeedState()
	if err := s.simpan(); err != nil {
		log.Printf("gagal menyimpan data %s: %v", s.berkas, err)
	}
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
