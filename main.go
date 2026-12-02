package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
)

var (
	mu      sync.Mutex
	nomor   int
	riwayat []string
)

type Data struct {
	Terakhir string
	Riwayat  []string
}

const halaman = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Antrean Sederhana</title>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
      color: #ecfdf5;
      background-color: #022c22;
      background-image:
        radial-gradient(rgba(167, 243, 208, 0.12) 1px, transparent 1px),
        linear-gradient(135deg, #022c22 0%, #064e3b 55%, #065f46 100%);
      background-size: 26px 26px, 100% 100%;
    }
    #hujan {
      position: fixed;
      inset: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
      z-index: 0;
    }
    .kartu {
      position: relative;
      z-index: 1;
      width: 100%;
      max-width: 420px;
      margin: 24px 16px;
      padding: 28px 24px;
      text-align: center;
      background: rgba(2, 44, 34, 0.55);
      border: 1px solid rgba(167, 243, 208, 0.25);
      border-radius: 20px;
      backdrop-filter: blur(10px);
      -webkit-backdrop-filter: blur(10px);
      box-shadow: 0 20px 50px rgba(0, 0, 0, 0.35);
    }
    h1 { margin: 0 0 8px; font-size: 24px; }
    .sub { margin: 0; color: #a7f3d0; }
    .nomor {
      font-size: 72px;
      font-weight: 800;
      color: #6ee7b7;
      margin: 12px 0;
      text-shadow: 0 0 24px rgba(110, 231, 183, 0.55);
    }
    .aksi { display: flex; gap: 10px; justify-content: center; margin-top: 12px; }
    button {
      font-size: 16px;
      font-weight: 600;
      padding: 12px 22px;
      border: 0;
      border-radius: 10px;
      color: #fff;
      cursor: pointer;
      transition: transform 0.15s ease, filter 0.15s ease;
    }
    button:hover { transform: translateY(-2px); filter: brightness(1.1); }
    button:active { transform: translateY(0); }
    .ambil { background: #059669; }
    .reset { background: #dc2626; }
    h3 { margin: 24px 0 10px; font-size: 14px; color: #a7f3d0; letter-spacing: 0.08em; text-transform: uppercase; }
    ul { list-style: none; padding: 0; margin: 0; display: flex; flex-wrap: wrap; gap: 6px; justify-content: center; }
    li {
      padding: 4px 12px;
      font-size: 14px;
      background: rgba(167, 243, 208, 0.12);
      border: 1px solid rgba(167, 243, 208, 0.25);
      border-radius: 999px;
    }
    .tautan { margin: 20px 0 0; font-size: 13px; }
    .tautan a { color: #a7f3d0; text-decoration: none; transition: color 0.15s ease; }
    .tautan a:hover { color: #ecfdf5; }
  </style>
</head>
<body>
  <canvas id="hujan"></canvas>

  <main class="kartu">
    <h1>Antrean Sederhana</h1>
    {{if .Terakhir}}
      <p class="sub">Nomor antrean kamu</p>
      <div class="nomor">{{.Terakhir}}</div>
    {{else}}
      <p class="sub">Belum ada antrean.</p>
    {{end}}

    <div class="aksi">
      <form method="POST" action="/ambil">
        <button type="submit" class="ambil">Ambil Nomor</button>
      </form>
      <form method="POST" action="/reset" onsubmit="return confirm('Reset semua antrean?')">
        <button type="submit" class="reset">Reset</button>
      </form>
    </div>

    {{if .Riwayat}}
      <h3>Riwayat hari ini</h3>
      <ul>
        {{range .Riwayat}}<li>{{.}}</li>{{end}}
      </ul>
    {{end}}

    <p class="tautan"><a href="/beranda">Tentang aplikasi &rarr;</a></p>
  </main>

  <script>
    (function () {
      var canvas = document.getElementById('hujan');
      var ctx = canvas.getContext('2d');
      var W = 0, H = 0, drops = [];

      function tetesBaru(acak) {
        return {
          x: Math.random() * W,
          y: acak ? Math.random() * H : -30,
          panjang: 12 + Math.random() * 22,
          kecepatan: 4 + Math.random() * 6,
          alpha: 0.15 + Math.random() * 0.35
        };
      }

      function ukuran() {
        W = canvas.width = window.innerWidth;
        H = canvas.height = window.innerHeight;
        var jumlah = Math.min(130, Math.floor(W * 0.07) + 30);
        drops = [];
        for (var i = 0; i < jumlah; i++) drops.push(tetesBaru(true));
      }

      function gambar() {
        ctx.clearRect(0, 0, W, H);
        ctx.lineWidth = 1.3;
        ctx.lineCap = 'round';
        for (var i = 0; i < drops.length; i++) {
          var d = drops[i];
          ctx.strokeStyle = 'rgba(167, 243, 208, ' + d.alpha + ')';
          ctx.beginPath();
          ctx.moveTo(d.x, d.y);
          ctx.lineTo(d.x - d.panjang * 0.15, d.y + d.panjang);
          ctx.stroke();

          d.y += d.kecepatan;
          d.x -= d.kecepatan * 0.15;
          if (d.y > H || d.x < -30) drops[i] = tetesBaru(false);
        }
        requestAnimationFrame(gambar);
      }

      window.addEventListener('resize', ukuran);
      ukuran();
      if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        gambar();
      }
    })();
  </script>
</body>
</html>`

var tmpl = template.Must(template.New("index").Parse(halaman))

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	mu.Lock()
	data := Data{Riwayat: append([]string(nil), riwayat...)}
	if len(riwayat) > 0 {
		data.Terakhir = riwayat[len(riwayat)-1]
	}
	mu.Unlock()

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ambil(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	mu.Lock()
	nomor++
	riwayat = append(riwayat, fmt.Sprintf("A-%03d", nomor))
	mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func reset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	mu.Lock()
	nomor = 0
	riwayat = nil
	mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/ambil", ambil)
	http.HandleFunc("/reset", reset)
	http.HandleFunc("/beranda", beranda)

	fmt.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
