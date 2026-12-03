package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"belajar-go/queue"
	"belajar-go/store"
)

func TestAksiPetugasAlurLoket(t *testing.T) {
	app := &Aplikasi{data: store.New()}

	aksi := func(nama string) {
		t.Helper()
		form := url.Values{"loket": {"lkt-3"}, "aksi": {nama}}
		r := httptest.NewRequest(http.MethodPost, "/petugas/aksi", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		app.aksiPetugas(w, r)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("%s: status %d", nama, w.Code)
		}
		lokasi, err := url.Parse(w.Header().Get("Location"))
		if err != nil {
			t.Fatalf("%s: lokasi tidak valid: %v", nama, err)
		}
		if lokasi.Path != "/petugas" || lokasi.Query().Get("loket") != "lkt-3" || lokasi.Query().Get("pesan") != nama {
			t.Fatalf("%s: lokasi %q", nama, lokasi.String())
		}
	}

	aksi("panggil")
	aktif, ada := queue.TiketAktifLoket(app.data.Snapshot(), "lkt-3")
	if !ada || aktif.Status != queue.StatusCalled {
		t.Fatalf("setelah panggil: aktif=%+v ada=%v", aktif, ada)
	}
	dipanggilAwal := aktif.DipanggilPada

	aksi("panggil-ulang")
	aktif, ada = queue.TiketAktifLoket(app.data.Snapshot(), "lkt-3")
	if !ada || aktif.Status != queue.StatusCalled {
		t.Fatalf("setelah panggil ulang: %+v", aktif)
	}
	if aktif.DipanggilPada <= dipanggilAwal {
		t.Fatalf("waktu panggil tidak bertambah: %d -> %d", dipanggilAwal, aktif.DipanggilPada)
	}

	aksi("layani")
	aktif, ada = queue.TiketAktifLoket(app.data.Snapshot(), "lkt-3")
	if !ada || aktif.Status != queue.StatusServing {
		t.Fatalf("setelah layani: %+v", aktif)
	}

	aksi("selesai")
	if _, ada := queue.TiketAktifLoket(app.data.Snapshot(), "lkt-3"); ada {
		t.Fatal("tiket masih aktif setelah selesai")
	}
}

func TestAksiPetugasLoketTidakAktif(t *testing.T) {
	app := &Aplikasi{data: store.New()}
	sebelum := app.data.Snapshot()

	form := url.Values{"loket": {"lkt-tidak-ada"}, "aksi": {"panggil"}}
	r := httptest.NewRequest(http.MethodPost, "/petugas/aksi", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	app.aksiPetugas(w, r)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status %d", w.Code)
	}
	lokasi, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatalf("lokasi tidak valid: %v", err)
	}
	if lokasi.Query().Get("pesan") != "gagal" {
		t.Fatalf("pesan %q, mau gagal", lokasi.Query().Get("pesan"))
	}
	sesudah := app.data.Snapshot()
	if !reflect.DeepEqual(sebelum.Tiket, sesudah.Tiket) {
		t.Fatal("tiket berubah untuk loket tidak aktif")
	}
}
