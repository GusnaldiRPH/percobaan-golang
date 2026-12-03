package queue

import "testing"

func TestTiketMenungguLoket(t *testing.T) {
	state := SeedState()

	semua := TiketMenungguLoket(state, "lkt-3", 0)
	if len(semua) != 2 {
		t.Fatalf("lkt-3: dapat %d tiket, mau 2", len(semua))
	}
	if semua[0].Nomor != "B-001" || semua[1].Nomor != "B-002" {
		t.Fatalf("lkt-3: urutan salah: %+v", semua)
	}

	satu := TiketMenungguLoket(state, "lkt-1", 1)
	if len(satu) != 1 || satu[0].Nomor != "A-005" {
		t.Fatalf("lkt-1 batas 1: %+v", satu)
	}

	if hasil := TiketMenungguLoket(state, "lkt-tidak-ada", 0); hasil != nil {
		t.Fatalf("loket tidak ada: %+v", hasil)
	}
}
