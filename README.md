# Sistem Antrean Online

Prototipe sistem antrean berbasis web yang dibuat dengan **Go** untuk latihan dan proyek PKL. Pengunjung mengambil nomor antrean, petugas memanggil dari panel loket, dan layar display menampilkan nomor yang sedang dipanggil.

> Status: **prototipe**. Data disimpan di memori dan dipersistensikan ke `data/antrean.json`, jadi tiket tetap ada setelah restart selama berkasnya tidak dihapus. Untuk deploy multi-instance, tetap perlu database bersama.

## Fitur

- Ambil nomor antrean per layanan, format `A-001`, `A-002`, dan seterusnya
- Halaman status tiket (posisi antrean dan estimasi tunggu)
- Panel petugas: panggil berikutnya, panggil ulang, lewati, mulai layani, selesai
- Layar display untuk TV dengan update otomatis
- Halaman admin untuk mengelola layanan dan loket
- Tampilan bertema "Hujan Malam di Hutan Hijau" dengan animasi hujan dan efek kaca (glassmorphism)

## Peran Pengguna

| Peran | Akses | Fungsi |
|---|---|---|
| Pengunjung | Tanpa login | Ambil nomor, lihat status, batalkan tiket |
| Petugas | Login | Memanggil dan memproses antrean di loketnya |
| Admin | Login | Mengelola layanan, loket, dan melihat laporan |
| Layar Display | Publik | Menampilkan nomor yang dipanggil |

## Teknologi

- Go (`net/http`, `html/template`)
- HTML, CSS, dan JavaScript
- Penyimpanan data in-memory dengan persistensi berkas JSON

## Cara Menjalankan

Pastikan [Go](https://go.dev/dl) sudah terpasang.

```bash
git clone <url-repo-kamu>
cd <nama-folder-repo>
go mod tidy
go run .
```

Buka **http://localhost:8080** di browser.

## Konfigurasi

- `PORT` — port server (default `8080`).
- `DATA_FILE` — lokasi berkas data (default `data/antrean.json`).
- `BASE_URL` — origin publik untuk QR, misalnya `https://antrean.example.com` (tanpa path).

## Struktur Proyek

```text
.
├── main.go          # Titik masuk aplikasi dan routing
├── queue/           # Logika antrean
├── store/           # Penyimpanan data
└── web/
    ├── static/      # CSS dan JavaScript
    └── templates/   # Template HTML
```

## Tema Tampilan

Warna utama bernuansa hijau gelap:

| Peran warna | Kode |
|---|---|
| Latar | `#022c22` → `#064e3b` |
| Aksen | `#059669`, `#6ee7b7` |
| Teks | `#ecfdf5` |

## Rencana Pengembangan

- [ ] Menyimpan data ke database
- [ ] Autentikasi sungguhan untuk admin dan petugas
- [ ] Notifikasi WhatsApp saat giliran hampir tiba
- [ ] Laporan harian dan ekspor ke PDF/Excel
- [ ] Deploy ke server

## Pembuat

Dibuat oleh **Nama Kamu** sebagai bagian dari PKL di PT Hexagon Karyatama Indonesia.
