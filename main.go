package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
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
	tmpl *template.Template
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
	Layanan  []queue.Layanan
	Terakhir string
	Riwayat  []string
}

func (a *Aplikasi) daftarRute(mux *http.ServeMux) {
	mux.HandleFunc("/", a.beranda)
	mux.HandleFunc("/antrean", a.antrean)
	mux.HandleFunc("/ambil", a.ambil)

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
		data.Terakhir = tiket[0].Nomor
		for i := 1; i < len(tiket) && len(data.Riwayat) < 7; i++ {
			data.Riwayat = append(data.Riwayat, tiket[i].Nomor)
		}
	}

	a.render(w, "layout", data)
}

func (a *Aplikasi) ambil(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/antrean", http.StatusSeeOther)
		return
	}

	layananID := r.FormValue("layanan")
	a.data.Update(func(s *queue.State) {
		*s = queue.AmbilTiket(*s, layananID, time.Now())
	})

	http.Redirect(w, r, "/antrean", http.StatusSeeOther)
}

func (a *Aplikasi) render(w http.ResponseWriter, nama string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.tmpl.ExecuteTemplate(w, nama, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	tmpl, err := template.ParseFS(berkasTemplate, "web/templates/*.html")
	if err != nil {
		log.Fatalf("gagal memuat template: %v", err)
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
