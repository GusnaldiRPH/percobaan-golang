package main

import (
	"net/http"

	"belajar-go/queue"
)

// DataPetugas adalah data untuk halaman area petugas.
type DataPetugas struct {
	DataHalaman
	Layanan  []queue.RingkasanLayanan
	Terakhir *queue.Tiket
}

func (a *Aplikasi) petugas(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/petugas" {
		http.NotFound(w, r)
		return
	}

	state := a.data.Snapshot()

	var terakhir *queue.Tiket
	for i := range state.Tiket {
		t := &state.Tiket[i]
		if t.Status == queue.StatusCancelled {
			continue
		}
		if terakhir == nil || t.DibuatPada > terakhir.DibuatPada {
			terakhir = t
		}
	}

	data := DataPetugas{
		DataHalaman: DataHalaman{
			Judul: "Area Petugas — Hutan Antrean",
			Hujan: false,
		},
		Layanan:  queue.RingkasanPerLayanan(state),
		Terakhir: terakhir,
	}

	a.render(w, "petugas", data)
}
