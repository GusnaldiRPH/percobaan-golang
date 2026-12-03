package store

import (
	"path/filepath"
	"testing"
	"time"

	"belajar-go/queue"
)

func TestNewBerkasMenyimpanDanMemuat(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "data", "antrean.json")
	s := NewBerkas(berkas)

	var baru queue.Tiket
	var berhasil bool
	s.Update(func(state *queue.State) {
		var hasil queue.State
		hasil, baru, berhasil = queue.AmbilTiketBaru(*state, "lyn-a", time.Now())
		*state = hasil
	})
	if !berhasil {
		t.Fatal("gagal membuat tiket")
	}

	s2 := NewBerkas(berkas)
	state := s2.Snapshot()
	for _, tiket := range state.Tiket {
		if tiket.ID == baru.ID {
			return
		}
	}
	t.Fatalf("tiket %s tidak ditemukan setelah memuat ulang berkas", baru.ID)
}
