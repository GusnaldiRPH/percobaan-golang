package queue

import (
	"fmt"
	"sort"
	"time"
)

// Peran pengguna yang disimulasikan.
type Peran string

const (
	PeranAdmin   Peran = "admin"
	PeranPetugas Peran = "petugas"
)

// Status tiket sesuai alur antrean.
type Status string

const (
	StatusWaiting   Status = "waiting"
	StatusCalled    Status = "called"
	StatusServing   Status = "serving"
	StatusDone      Status = "done"
	StatusSkipped   Status = "skipped"
	StatusCancelled Status = "cancelled"
)

// Layanan yang tersedia pada sistem.
type Layanan struct {
	ID         string `json:"id"`
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	Aktif      bool   `json:"aktif"`
	DurasiRata int    `json:"durasiRata"` // rata-rata durasi layanan (menit, mock)
}

// Loket yang melayani satu atau beberapa layanan.
type Loket struct {
	ID         string   `json:"id"`
	Nama       string   `json:"nama"`
	Aktif      bool     `json:"aktif"`
	LayananIDs []string `json:"layananIds"`
}

// Satu tiket antrean.
type Tiket struct {
	ID             string `json:"id"`
	Nomor          string `json:"nomor"`
	Kode           string `json:"kode"`
	LayananID      string `json:"layananId"`
	LayananNama    string `json:"layananNama"`
	Urutan         int    `json:"urutan"` // nomor urut mentah per layanan
	Status         Status `json:"status"`
	DibuatPada     int64  `json:"dibuatPada"`
	DipanggilPada  int64  `json:"dipanggilPada,omitempty"`
	MulaiLayanPada int64  `json:"mulaiLayanPada,omitempty"`
	SelesaiPada    int64  `json:"selesaiPada,omitempty"`
	LoketID        string `json:"loketId,omitempty"`
}

// State adalah seluruh data aplikasi (mock, disimpan di memori server).
type State struct {
	Tanggal      string    `json:"tanggal"` // YYYY-MM-DD untuk reset penomoran harian
	Layanan      []Layanan `json:"layanan"`
	Loket        []Loket   `json:"loket"`
	Tiket        []Tiket   `json:"tiket"`
	Peran        Peran     `json:"peran"`
	LoketAktifID string    `json:"loketAktifId"`
	SuaraAktif   bool      `json:"suaraAktif"`
}

// TampilanDisplay adalah data yang dibutuhkan layar display.
type TampilanDisplay struct {
	Sedang     *Tiket
	Berikutnya []Tiket
}

// RingkasanLayanan adalah data ringkas satu layanan untuk halaman pengunjung.
type RingkasanLayanan struct {
	Layanan
	Menunggu        int
	SedangDipanggil string
	LoketAktif      int
	DurasiEfektif   int
	EstimasiBaru    int
}

// TanggalHariIni mengembalikan tanggal lokal dalam format YYYY-MM-DD.
func TanggalHariIni(t time.Time) string {
	return t.Format("2006-01-02")
}

// FormatNomor menghasilkan nomor antrean <KODE>-<3 digit>, contoh A-012.
func FormatNomor(kode string, urutan int) string {
	return fmt.Sprintf("%s-%03d", kode, urutan)
}

// SeedState membuat data contoh awal (2 layanan, 3 loket, 8 tiket).
func SeedState() State {
	sekarang := time.Now()
	menit := func(n int) int64 {
		return sekarang.Add(-time.Duration(n) * time.Minute).UnixMilli()
	}

	layanan := []Layanan{
		{ID: "lyn-a", Kode: "A", Nama: "Pendaftaran", Aktif: true, DurasiRata: 5},
		{ID: "lyn-b", Kode: "B", Nama: "Poli Umum", Aktif: true, DurasiRata: 8},
	}

	loket := []Loket{
		{ID: "lkt-1", Nama: "Loket 1", Aktif: true, LayananIDs: []string{"lyn-a"}},
		{ID: "lkt-2", Nama: "Loket 2", Aktif: true, LayananIDs: []string{"lyn-a", "lyn-b"}},
		{ID: "lkt-3", Nama: "Loket 3", Aktif: true, LayananIDs: []string{"lyn-b"}},
	}

	tiket := []Tiket{
		{
			ID: "tkt-a1", Nomor: "A-001", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 1, Status: StatusDone,
			DibuatPada: menit(45), DipanggilPada: menit(42), MulaiLayanPada: menit(40), SelesaiPada: menit(35),
			LoketID: "lkt-1",
		},
		{
			ID: "tkt-a2", Nomor: "A-002", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 2, Status: StatusDone,
			DibuatPada: menit(30), DipanggilPada: menit(28), MulaiLayanPada: menit(25), SelesaiPada: menit(20),
			LoketID: "lkt-2",
		},
		{
			ID: "tkt-a3", Nomor: "A-003", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 3, Status: StatusServing,
			DibuatPada: menit(18), DipanggilPada: menit(10), MulaiLayanPada: menit(8),
			LoketID: "lkt-1",
		},
		{
			ID: "tkt-a4", Nomor: "A-004", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 4, Status: StatusCalled,
			DibuatPada: menit(6), DipanggilPada: menit(1),
			LoketID: "lkt-2",
		},
		{
			ID: "tkt-a5", Nomor: "A-005", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 5, Status: StatusWaiting, DibuatPada: menit(4),
		},
		{
			ID: "tkt-a6", Nomor: "A-006", Kode: "A", LayananID: "lyn-a", LayananNama: "Pendaftaran",
			Urutan: 6, Status: StatusWaiting, DibuatPada: menit(2),
		},
		{
			ID: "tkt-b1", Nomor: "B-001", Kode: "B", LayananID: "lyn-b", LayananNama: "Poli Umum",
			Urutan: 1, Status: StatusWaiting, DibuatPada: menit(7),
		},
		{
			ID: "tkt-b2", Nomor: "B-002", Kode: "B", LayananID: "lyn-b", LayananNama: "Poli Umum",
			Urutan: 2, Status: StatusWaiting, DibuatPada: menit(3),
		},
	}

	return State{
		Tanggal:      TanggalHariIni(sekarang),
		Layanan:      layanan,
		Loket:        loket,
		Tiket:        tiket,
		Peran:        "",
		LoketAktifID: "lkt-1",
		SuaraAktif:   false,
	}
}

// UrutanBerikutnya menghitung nomor urut berikutnya per layanan.
func UrutanBerikutnya(tiket []Tiket, layananID string) int {
	maks := 0
	for _, t := range tiket {
		if t.LayananID == layananID && t.Urutan > maks {
			maks = t.Urutan
		}
	}
	return maks + 1
}

// JumlahDiDepan menghitung antrean menunggu dengan urutan lebih kecil.
func JumlahDiDepan(tiket Tiket, semua []Tiket) int {
	jumlah := 0
	for _, t := range semua {
		if t.LayananID == tiket.LayananID && t.Status == StatusWaiting && t.Urutan < tiket.Urutan {
			jumlah++
		}
	}
	return jumlah
}

// EstimasiTunggu = jumlah antrean di depan x rata-rata durasi layanan (menit).
func EstimasiTunggu(tiket Tiket, semua []Tiket, layanan Layanan) int {
	return JumlahDiDepan(tiket, semua) * layanan.DurasiRata
}

// PosisiAntrean mengembalikan posisi tiket (1 = paling depan). 0 jika tidak menunggu.
func PosisiAntrean(tiket Tiket, semua []Tiket) int {
	if tiket.Status != StatusWaiting {
		return 0
	}
	jumlah := 0
	for _, t := range semua {
		if t.LayananID == tiket.LayananID && t.Status == StatusWaiting && t.Urutan <= tiket.Urutan {
			jumlah++
		}
	}
	return jumlah
}

// JumlahLoketAktif menghitung loket aktif yang melayani sebuah layanan.
func JumlahLoketAktif(s State, layananID string) int {
	jumlah := 0
	for _, l := range s.Loket {
		if l.Aktif && mengandung(l.LayananIDs, layananID) {
			jumlah++
		}
	}
	if jumlah == 0 {
		return 1
	}
	return jumlah
}

// DurasiRataEfektif menghitung rata-rata durasi layanan dari tiket yang sudah selesai.
// Bila belum ada data, pakai durasi rata-rata bawaan layanan.
func DurasiRataEfektif(s State, layanan Layanan) int {
	total := int64(0)
	jumlah := 0
	for _, t := range s.Tiket {
		if t.LayananID != layanan.ID || t.Status != StatusDone {
			continue
		}
		if t.MulaiLayanPada > 0 && t.SelesaiPada > t.MulaiLayanPada {
			total += t.SelesaiPada - t.MulaiLayanPada
			jumlah++
		}
	}
	if jumlah == 0 {
		if layanan.DurasiRata > 0 {
			return layanan.DurasiRata
		}
		return 1
	}
	menit := int((total + int64(jumlah)*60000 - 1) / (int64(jumlah) * 60000))
	if menit < 1 {
		return 1
	}
	return menit
}

// EstimasiTungguState memperkirakan menit tunggu dengan memperhitungkan jumlah loket aktif.
func EstimasiTungguState(s State, tiket Tiket) int {
	if tiket.Status != StatusWaiting {
		return 0
	}
	var layanan Layanan
	for _, l := range s.Layanan {
		if l.ID == tiket.LayananID {
			layanan = l
			break
		}
	}
	posisi := JumlahDiDepan(tiket, s.Tiket) + 1
	loket := JumlahLoketAktif(s, tiket.LayananID)
	gelombang := (posisi + loket - 1) / loket
	return gelombang * DurasiRataEfektif(s, layanan)
}

// RingkasanPerLayanan menyiapkan data kartu layanan untuk pengunjung.
func RingkasanPerLayanan(s State) []RingkasanLayanan {
	hasil := make([]RingkasanLayanan, 0, len(s.Layanan))
	for _, l := range s.Layanan {
		if !l.Aktif {
			continue
		}

		menunggu := 0
		dipanggil := ""
		dipanggilPada := int64(0)
		for _, t := range s.Tiket {
			if t.LayananID != l.ID {
				continue
			}
			if t.Status == StatusWaiting {
				menunggu++
			}
			if (t.Status == StatusCalled || t.Status == StatusServing) && t.DipanggilPada >= dipanggilPada {
				dipanggil = t.Nomor
				dipanggilPada = t.DipanggilPada
			}
		}

		loket := JumlahLoketAktif(s, l.ID)
		durasi := DurasiRataEfektif(s, l)
		gelombang := (menunggu + 1 + loket - 1) / loket

		hasil = append(hasil, RingkasanLayanan{
			Layanan:         l,
			Menunggu:        menunggu,
			SedangDipanggil: dipanggil,
			LoketAktif:      loket,
			DurasiEfektif:   durasi,
			EstimasiBaru:    gelombang * durasi,
		})
	}

	sort.SliceStable(hasil, func(i, j int) bool {
		return hasil[i].Kode < hasil[j].Kode
	})
	return hasil
}

// AmbilTiket membuat tiket baru untuk layanan tertentu.
func AmbilTiket(s State, layananID string, sekarang time.Time) State {
	s, _, _ = AmbilTiketBaru(s, layananID, sekarang)
	return s
}

// AmbilTiketBaru seperti AmbilTiket, tetapi juga mengembalikan tiket baru.
func AmbilTiketBaru(s State, layananID string, sekarang time.Time) (State, Tiket, bool) {
	var layanan *Layanan
	for i := range s.Layanan {
		if s.Layanan[i].ID == layananID && s.Layanan[i].Aktif {
			layanan = &s.Layanan[i]
			break
		}
	}
	if layanan == nil {
		return s, Tiket{}, false
	}

	urutan := UrutanBerikutnya(s.Tiket, layananID)
	baru := Tiket{
		ID:          fmt.Sprintf("tkt-%s-%d-%d", layananID, urutan, sekarang.UnixNano()),
		Nomor:       FormatNomor(layanan.Kode, urutan),
		Kode:        layanan.Kode,
		LayananID:   layananID,
		LayananNama: layanan.Nama,
		Urutan:      urutan,
		Status:      StatusWaiting,
		DibuatPada:  sekarang.UnixMilli(),
	}

	s.Tiket = append(salinTiket(s.Tiket), baru)
	return s, baru, true
}

// BatalkanTiket membatalkan tiket milik pengunjung (selama belum selesai).
func BatalkanTiket(s State, tiketID string) State {
	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == tiketID && (baru[i].Status == StatusWaiting || baru[i].Status == StatusCalled) {
			baru[i].Status = StatusCancelled
		}
	}
	s.Tiket = baru
	return s
}

// TiketAktifLoket mengambil tiket yang sedang aktif (dipanggil/dilayani) di loket.
func TiketAktifLoket(s State, loketID string) (Tiket, bool) {
	var hasil Tiket
	ada := false
	for _, t := range s.Tiket {
		if t.LoketID != loketID {
			continue
		}
		if t.Status != StatusServing && t.Status != StatusCalled {
			continue
		}
		if !ada || t.DipanggilPada > hasil.DipanggilPada {
			hasil = t
			ada = true
		}
	}
	return hasil, ada
}

// TiketMenungguLoket mengembalikan tiket menunggu untuk layanan yang dilayani
// loket, terurut sesuai urutan pemanggilan. Bila batas > 0, hasil dibatasi.
func TiketMenungguLoket(s State, loketID string, batas int) []Tiket {
	var loket *Loket
	for i := range s.Loket {
		if s.Loket[i].ID == loketID && s.Loket[i].Aktif {
			loket = &s.Loket[i]
			break
		}
	}
	if loket == nil {
		return nil
	}

	hasil := make([]Tiket, 0)
	for _, t := range s.Tiket {
		if t.Status != StatusWaiting || !mengandung(loket.LayananIDs, t.LayananID) {
			continue
		}
		hasil = append(hasil, t)
	}

	sort.SliceStable(hasil, func(i, j int) bool {
		if hasil[i].Urutan != hasil[j].Urutan {
			return hasil[i].Urutan < hasil[j].Urutan
		}
		return hasil[i].DibuatPada < hasil[j].DibuatPada
	})

	if batas > 0 && len(hasil) > batas {
		hasil = hasil[:batas]
	}
	return hasil
}

// PanggilBerikutnya memanggil tiket menunggu berikutnya untuk loket.
func PanggilBerikutnya(s State, loketID string, sekarang time.Time) State {
	var loket *Loket
	for i := range s.Loket {
		if s.Loket[i].ID == loketID && s.Loket[i].Aktif {
			loket = &s.Loket[i]
			break
		}
	}
	if loket == nil {
		return s
	}

	// Jangan panggil baru jika loket masih punya tiket aktif.
	if _, ada := TiketAktifLoket(s, loketID); ada {
		return s
	}

	kandidat := make([]Tiket, 0)
	for _, t := range s.Tiket {
		if t.Status == StatusWaiting && mengandung(loket.LayananIDs, t.LayananID) {
			kandidat = append(kandidat, t)
		}
	}
	if len(kandidat) == 0 {
		return s
	}

	sort.SliceStable(kandidat, func(i, j int) bool {
		if kandidat[i].Urutan != kandidat[j].Urutan {
			return kandidat[i].Urutan < kandidat[j].Urutan
		}
		return kandidat[i].DibuatPada < kandidat[j].DibuatPada
	})
	target := kandidat[0]

	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == target.ID {
			baru[i].Status = StatusCalled
			baru[i].LoketID = loketID
			baru[i].DipanggilPada = sekarang.UnixMilli()
		}
	}
	s.Tiket = baru
	return s
}

// PanggilUlang memanggil ulang tiket aktif (memperbarui waktu panggil).
func PanggilUlang(s State, loketID string, sekarang time.Time) State {
	aktif, ada := TiketAktifLoket(s, loketID)
	if !ada {
		return s
	}

	waktu := sekarang.UnixMilli()
	if waktu <= aktif.DipanggilPada {
		waktu = aktif.DipanggilPada + 1
	}

	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == aktif.ID {
			baru[i].DipanggilPada = waktu
		}
	}
	s.Tiket = baru
	return s
}

// LewatiTiket menandai tiket aktif di loket sebagai dilewati.
func LewatiTiket(s State, loketID string) State {
	aktif, ada := TiketAktifLoket(s, loketID)
	if !ada {
		return s
	}

	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == aktif.ID {
			baru[i].Status = StatusSkipped
		}
	}
	s.Tiket = baru
	return s
}

// MulaiLayani mengubah tiket terpanggil menjadi sedang dilayani.
func MulaiLayani(s State, loketID string, sekarang time.Time) State {
	aktif, ada := TiketAktifLoket(s, loketID)
	if !ada || aktif.Status != StatusCalled {
		return s
	}

	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == aktif.ID {
			baru[i].Status = StatusServing
			baru[i].MulaiLayanPada = sekarang.UnixMilli()
		}
	}
	s.Tiket = baru
	return s
}

// SelesaikanTiket menandai tiket yang dilayani sebagai selesai.
func SelesaikanTiket(s State, loketID string, sekarang time.Time) State {
	aktif, ada := TiketAktifLoket(s, loketID)
	if !ada || aktif.Status != StatusServing {
		return s
	}

	baru := salinTiket(s.Tiket)
	for i := range baru {
		if baru[i].ID == aktif.ID {
			baru[i].Status = StatusDone
			baru[i].SelesaiPada = sekarang.UnixMilli()
		}
	}
	s.Tiket = baru
	return s
}

// TiketTampilDisplay memilih nomor yang dipanggil dan 5 antrean berikutnya.
func TiketTampilDisplay(s State) TampilanDisplay {
	dipanggil := make([]Tiket, 0)
	menunggu := make([]Tiket, 0)
	for _, t := range s.Tiket {
		switch t.Status {
		case StatusCalled, StatusServing:
			dipanggil = append(dipanggil, t)
		case StatusWaiting:
			menunggu = append(menunggu, t)
		}
	}

	sort.SliceStable(dipanggil, func(i, j int) bool {
		return dipanggil[i].DipanggilPada > dipanggil[j].DipanggilPada
	})
	sort.SliceStable(menunggu, func(i, j int) bool {
		if menunggu[i].DibuatPada != menunggu[j].DibuatPada {
			return menunggu[i].DibuatPada < menunggu[j].DibuatPada
		}
		return menunggu[i].Urutan < menunggu[j].Urutan
	})
	if len(menunggu) > 5 {
		menunggu = menunggu[:5]
	}

	var sedang *Tiket
	if len(dipanggil) > 0 {
		t := dipanggil[0]
		sedang = &t
	}

	return TampilanDisplay{Sedang: sedang, Berikutnya: menunggu}
}

// NamaLoket mengembalikan nama loket berdasarkan id.
func NamaLoket(s State, loketID string) string {
	for _, l := range s.Loket {
		if l.ID == loketID {
			return l.Nama
		}
	}
	return ""
}

// NormalisasiHari mengosongkan tiket bila tanggal berganti (penomoran mulai 001).
func NormalisasiHari(s State, sekarang time.Time) State {
	hari := TanggalHariIni(sekarang)
	if s.Tanggal == hari {
		return s
	}
	s.Tanggal = hari
	s.Tiket = nil
	return s
}

func salinTiket(src []Tiket) []Tiket {
	hasil := make([]Tiket, len(src))
	copy(hasil, src)
	return hasil
}

func mengandung(daftar []string, nilai string) bool {
	for _, item := range daftar {
		if item == nilai {
			return true
		}
	}
	return false
}
