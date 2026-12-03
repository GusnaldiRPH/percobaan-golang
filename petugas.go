package main

import (
	"net/http"
	"net/url"
	"time"

	"belajar-go/queue"
)

// DataPetugas adalah data untuk halaman area petugas.
type DataPetugas struct {
	DataHalaman
	Layanan        []queue.RingkasanLayanan
	Loket          []queue.Loket
	LoketTerpilih  queue.Loket
	AdaLoket       bool
	TiketAktif     *queue.Tiket
	StatusAktif    string
	Berikutnya     []queue.Tiket
	JumlahMenunggu int
	SisaMenunggu   int
	BisaPanggil    bool
	Terakhir       *queue.Tiket
}

func (a *Aplikasi) petugas(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/petugas" {
		http.NotFound(w, r)
		return
	}

	state := a.data.Snapshot()
	loket, ada := pilihLoket(state, r.URL.Query().Get("loket"))

	data := DataPetugas{
		DataHalaman: DataHalaman{
			Judul: "Area Petugas — Hutan Antrean",
			Hujan: false,
		},
		Layanan:  queue.RingkasanPerLayanan(state),
		Loket:    daftarLoketAktif(state),
		AdaLoket: ada,
		Terakhir: tiketTerakhir(state),
	}

	if ada {
		data.LoketTerpilih = loket
		if tiket, ok := queue.TiketAktifLoket(state, loket.ID); ok {
			data.TiketAktif = &tiket
			data.StatusAktif = labelStatus(tiket.Status)
		}

		semua := queue.TiketMenungguLoket(state, loket.ID, 0)
		data.JumlahMenunggu = len(semua)
		data.BisaPanggil = data.TiketAktif == nil && data.JumlahMenunggu > 0

		if len(semua) > 5 {
			semua = semua[:5]
		}
		data.Berikutnya = semua
		data.SisaMenunggu = data.JumlahMenunggu - len(semua)
	}

	a.render(w, "petugas", data)
}

func (a *Aplikasi) aksiPetugas(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/petugas", http.StatusSeeOther)
		return
	}

	loketID := r.FormValue("loket")
	aksi := r.FormValue("aksi")
	sekarang := time.Now()

	a.data.Update(func(s *queue.State) {
		if !loketAktif(*s, loketID) {
			return
		}

		switch aksi {
		case "panggil":
			*s = queue.PanggilBerikutnya(*s, loketID, sekarang)
		case "panggil-ulang":
			*s = queue.PanggilUlang(*s, loketID, sekarang)
		case "lewati":
			*s = queue.LewatiTiket(*s, loketID)
		case "layani":
			*s = queue.MulaiLayani(*s, loketID, sekarang)
		case "selesai":
			*s = queue.SelesaikanTiket(*s, loketID, sekarang)
		}
	})

	tujuan := "/petugas"
	if loketID != "" {
		tujuan += "?loket=" + url.QueryEscape(loketID)
	}
	http.Redirect(w, r, tujuan, http.StatusSeeOther)
}

func daftarLoketAktif(s queue.State) []queue.Loket {
	hasil := make([]queue.Loket, 0, len(s.Loket))
	for _, loket := range s.Loket {
		if loket.Aktif {
			hasil = append(hasil, loket)
		}
	}
	return hasil
}

func pilihLoket(s queue.State, id string) (queue.Loket, bool) {
	if id != "" {
		for _, loket := range s.Loket {
			if loket.ID == id && loket.Aktif {
				return loket, true
			}
		}
	}
	for _, loket := range s.Loket {
		if loket.Aktif {
			return loket, true
		}
	}
	return queue.Loket{}, false
}

func loketAktif(s queue.State, id string) bool {
	for _, loket := range s.Loket {
		if loket.ID == id {
			return loket.Aktif
		}
	}
	return false
}

func tiketTerakhir(s queue.State) *queue.Tiket {
	var terakhir *queue.Tiket
	for i := range s.Tiket {
		t := &s.Tiket[i]
		if t.Status == queue.StatusCancelled {
			continue
		}
		if terakhir == nil || t.DibuatPada > terakhir.DibuatPada {
			terakhir = t
		}
	}
	return terakhir
}
