package main

import (
	"embed"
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
	Layanan       []queue.Layanan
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
	mux.HandleFunc("/ambil", a.ambil)
	mux.HandleFunc("GET /tiket/{id}", a.tiket)
	mux.HandleFunc("POST /tiket/{id}/batal", a.batalkanTiket)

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

	layanan := make([]queue.Layanan, 0, len(state.Layanan))
	for _, l := range state.Layanan {
		if l.Aktif {
			layanan = append(layanan, l)
		}
	}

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
		http.Redirect(w, r, "/antrean", http.StatusSeeOther)
		return
	}

	layananID := r.FormValue("layanan")

	var baru queue.Tiket
	var berhasil bool
	a.data.Update(func(s *queue.State) {
		var state queue.State
		state, baru, berhasil = queue.AmbilTiketBaru(*s, layananID, time.Now())
		*s = state
	})

	if berhasil {
		http.Redirect(w, r, "/tiket/"+url.PathEscape(baru.ID), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/antrean", http.StatusSeeOther)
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
		http.NotFound(w, r)
		return
	}

	var layanan queue.Layanan
	for _, l := range state.Layanan {
		if l.ID == tiket.LayananID {
			layanan = l
			break
		}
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
		Estimasi:    queue.EstimasiTunggu(*tiket, state.Tiket, layanan),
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
	for _, halaman := range []string{"antrean", "tiket"} {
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

	app := &Aplikasi{tmpl: tmpl, data: store.New()}

	mux := http.NewServeMux()
	app.daftarRute(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server jalan di http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
