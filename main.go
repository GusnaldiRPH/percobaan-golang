package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"time"

	"belajar-go/queue"
	"belajar-go/store"
)

//go:embed web/templates/*.html
var berkasTemplate embed.FS

//go:embed web/static
var berkasStatis embed.FS

// Aplikasi menyimpan dependensi yang dipakai semua handler.
type Aplikasi struct {
	// Satu set template per halaman agar blok "konten" tidak saling menimpa.
	tmpl map[string]*template.Template
	data *store.Store
}

// DataHalaman berisi field yang dipakai layout.
type DataHalaman struct {
	Judul string
	Hujan bool
}

// DataAntrean adalah data untuk halaman antrean pengunjung.
type DataAntrean struct {
	DataHalaman
	Layanan       []queue.RingkasanLayanan
	TiketTerakhir *queue.Tiket
	Riwayat       []queue.Tiket
}

// DataTiket adalah data untuk halaman status satu tiket.
type DataTiket struct {
	DataHalaman
	Tiket       queue.Tiket
	KodeLayanan string
	NamaLayanan string
	Posisi      int
	Estimasi    int
	StatusLabel string
	Loket       string
	BisaBatal   bool
}

func (a *Aplikasi) daftarRute(mux *http.ServeMux) {
	mux.HandleFunc("/", a.beranda)
	mux.HandleFunc("/antrean", a.antrean)
	mux.HandleFunc("GET /petugas", a.petugas)
	mux.HandleFunc("POST /petugas/aksi", a.aksiPetugas)
	mux.HandleFunc("POST /ambil", a.ambil)
	mux.HandleFunc("GET /tiket/{id}", a.tiket)
	mux.HandleFunc("GET /tiket/{id}/qr", a.tiketQR)
	mux.HandleFunc("GET /tiket/{id}/qr.png", a.gambarQR)
	mux.HandleFunc("POST /tiket/{id}/batal", a.batalkanTiket)
	mux.HandleFunc("GET /api/tiket/{id}", a.apiTiket)
	mux.HandleFunc("GET /api/antrean", a.apiAntrean)

	statis, err := fs.Sub(berkasStatis, "web/static")
	if err != nil {
		log.Fatalf("gagal membuka folder statis: %v", err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(statis))))
}

func (a *Aplikasi) antrean(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/antrean" {
		http.NotFound(w, r)
		return
	}

	state := a.data.Snapshot()

	layanan := queue.RingkasanPerLayanan(state)

	// Urutkan tiket terbaru lebih dulu; tiket batal tidak ditampilkan.
	tiket := make([]queue.Tiket, 0, len(state.Tiket))
	for _, t := range state.Tiket {
		if t.Status != queue.StatusCancelled {
			tiket = append(tiket, t)
		}
	}
	sort.SliceStable(tiket, func(i, j int) bool {
		return tiket[i].DibuatPada > tiket[j].DibuatPada
	})

	data := DataAntrean{
		DataHalaman: DataHalaman{
			Judul: "Antrean Sederhana — Hutan Antrean",
			Hujan: true,
		},
		Layanan: layanan,
	}

	if len(tiket) > 0 {
		data.TiketTerakhir = &tiket[0]
		data.Riwayat = tiket[1:]
		if len(data.Riwayat) > 7 {
			data.Riwayat = data.Riwayat[:7]
		}
	}

	a.render(w, "antrean", data)
}

func (a *Aplikasi) ambil(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/petugas", http.StatusSeeOther)
		return
	}

	layananID := r.FormValue("layanan")
	loketID := r.FormValue("loket")

	var baru queue.Tiket
	var berhasil bool
	a.data.Update(func(s *queue.State) {
		var state queue.State
		state, baru, berhasil = queue.AmbilTiketBaru(*s, layananID, time.Now())
		*s = state
	})

	if berhasil {
		tujuan := "/tiket/" + url.PathEscape(baru.ID) + "/qr"
		if loketID != "" {
			tujuan += "?loket=" + url.QueryEscape(loketID)
		}
		http.Redirect(w, r, tujuan, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/petugas", http.StatusSeeOther)
}

func (a *Aplikasi) tiket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state := a.data.Snapshot()

	var tiket *queue.Tiket
	for i := range state.Tiket {
		if state.Tiket[i].ID == id {
			tiket = &state.Tiket[i]
			break
		}
	}
	if tiket == nil {
		a.render(w, "hilang", DataHalaman{
			Judul: "Tiket Tidak Ditemukan — Hutan Antrean",
			Hujan: false,
		})
		return
	}

	data := DataTiket{
		DataHalaman: DataHalaman{
			Judul: "Tiket " + tiket.Nomor + " — Hutan Antrean",
			Hujan: true,
		},
		Tiket:       *tiket,
		KodeLayanan: tiket.Kode,
		NamaLayanan: tiket.LayananNama,
		Posisi:      queue.PosisiAntrean(*tiket, state.Tiket),
		Estimasi:    queue.EstimasiTungguState(state, *tiket),
		StatusLabel: labelStatus(tiket.Status),
		Loket:       queue.NamaLoket(state, tiket.LoketID),
		BisaBatal:   tiket.Status == queue.StatusWaiting || tiket.Status == queue.StatusCalled,
	}

	a.render(w, "tiket", data)
}

func (a *Aplikasi) batalkanTiket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.data.Update(func(s *queue.State) {
		*s = queue.BatalkanTiket(*s, id)
	})
	http.Redirect(w, r, "/tiket/"+url.PathEscape(id), http.StatusSeeOther)
}

type tiketJSON struct {
	Nomor       string `json:"nomor"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
	Posisi      int    `json:"posisi"`
	Estimasi    int    `json:"estimasi"`
	Loket       string `json:"loket"`
	BisaBatal   bool   `json:"bisaBatal"`
}

func (a *Aplikasi) apiTiket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state := a.data.Snapshot()

	var tiket *queue.Tiket
	for i := range state.Tiket {
		if state.Tiket[i].ID == id {
			tiket = &state.Tiket[i]
			break
		}
	}
	if tiket == nil {
		http.NotFound(w, r)
		return
	}

	tulisJSON(w, tiketJSON{
		Nomor:       tiket.Nomor,
		Status:      string(tiket.Status),
		StatusLabel: labelStatus(tiket.Status),
		Posisi:      queue.PosisiAntrean(*tiket, state.Tiket),
		Estimasi:    queue.EstimasiTungguState(state, *tiket),
		Loket:       queue.NamaLoket(state, tiket.LoketID),
		BisaBatal:   tiket.Status == queue.StatusWaiting || tiket.Status == queue.StatusCalled,
	})
}

type ringkasanJSON struct {
	ID              string `json:"id"`
	Kode            string `json:"kode"`
	Nama            string `json:"nama"`
	Menunggu        int    `json:"menunggu"`
	SedangDipanggil string `json:"sedangDipanggil"`
	LoketAktif      int    `json:"loketAktif"`
	DurasiEfektif   int    `json:"durasiEfektif"`
	EstimasiBaru    int    `json:"estimasiBaru"`
}

func (a *Aplikasi) apiAntrean(w http.ResponseWriter, r *http.Request) {
	state := a.data.Snapshot()
	ringkasan := queue.RingkasanPerLayanan(state)

	hasil := make([]ringkasanJSON, 0, len(ringkasan))
	for _, l := range ringkasan {
		hasil = append(hasil, ringkasanJSON{
			ID:              l.ID,
			Kode:            l.Kode,
			Nama:            l.Nama,
			Menunggu:        l.Menunggu,
			SedangDipanggil: l.SedangDipanggil,
			LoketAktif:      l.LoketAktif,
			DurasiEfektif:   l.DurasiEfektif,
			EstimasiBaru:    l.EstimasiBaru,
		})
	}

	tulisJSON(w, hasil)
}

func tulisJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *Aplikasi) render(w http.ResponseWriter, halaman string, data any) {
	tmpl, ada := a.tmpl[halaman]
	if !ada {
		http.Error(w, "template tidak ditemukan", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func labelStatus(status queue.Status) string {
	switch status {
	case queue.StatusWaiting:
		return "Menunggu"
	case queue.StatusCalled:
		return "Dipanggil"
	case queue.StatusServing:
		return "Sedang Dilayani"
	case queue.StatusDone:
		return "Selesai"
	case queue.StatusSkipped:
		return "Dilewati"
	case queue.StatusCancelled:
		return "Dibatalkan"
	default:
		return string(status)
	}
}

func main() {
	// Tiap halaman diparse bersama layout agar blok "konten" terpisah.
	tmpl := make(map[string]*template.Template)
	for _, halaman := range []string{"antrean", "tiket", "petugas", "qr", "hilang"} {
		t, err := template.ParseFS(
			berkasTemplate,
			"web/templates/layout.html",
			"web/templates/"+halaman+".html",
		)
		if err != nil {
			log.Fatalf("gagal memuat template %s: %v", halaman, err)
		}
		tmpl[halaman] = t
	}

	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = "data/antrean.json"
	}
	app := &Aplikasi{tmpl: tmpl, data: store.NewBerkas(dataFile)}

	mux := http.NewServeMux()
	app.daftarRute(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server jalan di http://localhost:%s\n", port)
	fmt.Printf("Data: %s\n", dataFile)
	if base := os.Getenv("BASE_URL"); base != "" {
		fmt.Printf("QR memakai BASE_URL=%s\n", base)
	} else if ip := ipLokal(); ip != "" {
		fmt.Printf("Akses dari HP: http://%s:%s\n", ip, port)
	}
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
