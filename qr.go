package main

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	qrcode "github.com/skip2/go-qrcode"

	"belajar-go/queue"
)

// DataQR adalah data untuk halaman yang menampilkan QR tiket.
type DataQR struct {
	DataHalaman
	Tiket       queue.Tiket
	KodeLayanan string
	NamaLayanan string
	StatusLabel string
	URLTiket    string
	LoketID     string
}

// alamatDasar menentukan URL publik yang dipakai di dalam QR.
// Prioritaskan BASE_URL; jika tidak ada, pakai host request dan ganti
// localhost dengan IP LAN agar bisa dipindai dari HP.
func alamatDasar(r *http.Request) string {
	if base := strings.TrimSpace(os.Getenv("BASE_URL")); base != "" {
		if !strings.Contains(base, "://") {
			base = "http://" + base
		}
		if u, err := url.Parse(base); err == nil && u.Scheme != "" && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}

	skema := "http"
	if r.TLS != nil {
		skema = "https"
	}

	host := r.Host
	if hostLokal(host) {
		if ip := ipLokal(); ip != "" {
			_, port, err := net.SplitHostPort(host)
			if err == nil && port != "" {
				host = net.JoinHostPort(ip, port)
			} else {
				host = ip
			}
		}
	}

	return skema + "://" + host
}

func hostLokal(host string) bool {
	nama, _, err := net.SplitHostPort(host)
	if err != nil {
		nama = host
	}
	nama = strings.Trim(nama, "[]")
	return nama == "localhost" || nama == "127.0.0.1" || nama == "::1" || nama == "0.0.0.0" || nama == "::"
}

// ipLokal mencari alamat IPv4 privat yang aktif untuk diakses dari jaringan lokal.
func ipLokal() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}

	var kandidat []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || !ip.IsPrivate() {
				continue
			}
			kandidat = append(kandidat, ip.String())
		}
	}

	for _, awalan := range []string{"192.168.", "10.", "172."} {
		for _, ip := range kandidat {
			if strings.HasPrefix(ip, awalan) {
				return ip
			}
		}
	}
	if len(kandidat) > 0 {
		return kandidat[0]
	}
	return ""
}

func cariTiket(tiket []queue.Tiket, id string) *queue.Tiket {
	for i := range tiket {
		if tiket[i].ID == id {
			return &tiket[i]
		}
	}
	return nil
}

func (a *Aplikasi) tiketQR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state := a.data.Snapshot()
	tiket := cariTiket(state.Tiket, id)
	if tiket == nil {
		a.render(w, "hilang", DataHalaman{
			Judul: "Tiket Tidak Ditemukan — Hutan Antrean",
			Hujan: false,
		})
		return
	}

	urlTiket := alamatDasar(r) + "/tiket/" + url.PathEscape(id)
	data := DataQR{
		DataHalaman: DataHalaman{
			Judul: "QR " + tiket.Nomor + " — Hutan Antrean",
			Hujan: false,
		},
		Tiket:       *tiket,
		KodeLayanan: tiket.Kode,
		NamaLayanan: tiket.LayananNama,
		StatusLabel: labelStatus(tiket.Status),
		URLTiket:    urlTiket,
		LoketID:     r.URL.Query().Get("loket"),
	}

	a.render(w, "qr", data)
}

func (a *Aplikasi) gambarQR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	// QR hanya berisi URL, jadi tidak perlu mencari tiket di store.
	// Ini membuat gambar tetap tampil walau data tiket sudah tidak ada.
	urlTiket := alamatDasar(r) + "/tiket/" + url.PathEscape(id)
	png, err := qrcode.Encode(urlTiket, qrcode.Medium, 320)
	if err != nil {
		http.Error(w, "gagal membuat QR: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(png)))
	w.Header().Set("Content-Disposition", `inline; filename="tiket.png"`)
	_, _ = w.Write(png)
}
