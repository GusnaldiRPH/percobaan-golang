package main

import (
	"html/template"
	"net/http"
	"sort"

	"belajar-go/queue"
)

type BerandaData struct {
	Terakhir   string
	Sebelumnya []string
	Total      int
}

const halamanBeranda = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta name="description" content="Antrean digital bertema Hujan Malam di Hutan Hijau. Tenang, modern, dan mudah digunakan.">
  <title>Hutan Antrean — Tenang Seperti Hujan Malam</title>
  <style>
    :root {
      --bg: #022c22;
      --bg-2: #064e3b;
      --bg-3: #065f46;
      --aksen: #059669;
      --mint: #6ee7b7;
      --pucat: #a7f3d0;
      --teks: #ecfdf5;
      --bahaya: #dc2626;
    }
    * { box-sizing: border-box; }
    html { scroll-behavior: smooth; }
    body {
      margin: 0;
      min-height: 100vh;
      font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      color: var(--teks);
      background-color: var(--bg);
      background-image:
        radial-gradient(rgba(167, 243, 208, 0.10) 1px, transparent 1.4px),
        radial-gradient(1100px 620px at 12% -10%, rgba(5, 150, 105, 0.28), transparent 60%),
        radial-gradient(900px 520px at 92% 6%, rgba(6, 95, 70, 0.55), transparent 65%),
        linear-gradient(160deg, #022c22 0%, #064e3b 55%, #022c22 100%);
      background-size: 26px 26px, 100% 100%, 100% 100%, 100% 100%;
      background-attachment: fixed;
      overflow-x: hidden;
    }
    a { color: inherit; }

    #hujan {
      position: fixed;
      inset: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
      z-index: 0;
    }
    .kunang {
      position: fixed;
      inset: 0;
      pointer-events: none;
      z-index: 0;
      overflow: hidden;
    }
    .kunang span {
      position: absolute;
      width: 4px;
      height: 4px;
      border-radius: 50%;
      background: var(--mint);
      box-shadow: 0 0 10px 2px rgba(110, 231, 183, 0.55);
      opacity: 0;
      animation: melayang 12s ease-in-out infinite alternate;
    }
    @keyframes melayang {
      0% { opacity: 0; transform: translate3d(0, 0, 0) scale(0.7); }
      35% { opacity: 0.9; }
      70% { opacity: 0.45; }
      100% { opacity: 0; transform: translate3d(18px, -42px, 0) scale(1.1); }
    }

    .bungkus {
      position: relative;
      z-index: 1;
      width: 100%;
      max-width: 1120px;
      margin: 0 auto;
      padding: 0 24px;
    }

    /* Navigasi */
    .nav {
      position: sticky;
      top: 16px;
      z-index: 30;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      margin-top: 16px;
      padding: 12px 18px;
      background: rgba(2, 44, 34, 0.55);
      border: 1px solid rgba(167, 243, 208, 0.22);
      border-radius: 999px;
      backdrop-filter: blur(14px);
      -webkit-backdrop-filter: blur(14px);
      box-shadow: 0 16px 40px rgba(0, 0, 0, 0.28);
    }
    .brand {
      display: inline-flex;
      align-items: center;
      gap: 10px;
      text-decoration: none;
      font-weight: 700;
      letter-spacing: 0.01em;
    }
    .brand .mark {
      display: grid;
      place-items: center;
      width: 30px;
      height: 30px;
      border-radius: 10px;
      background: linear-gradient(140deg, #059669, #065f46);
      box-shadow: 0 0 18px rgba(110, 231, 183, 0.35);
    }
    .brand .mark svg { width: 16px; height: 16px; }
    .nav-links {
      display: flex;
      align-items: center;
      gap: 22px;
      font-size: 14px;
    }
    .nav-links a {
      text-decoration: none;
      color: var(--pucat);
      transition: color 0.15s ease;
    }
    .nav-links a:hover { color: var(--teks); }
    .nav-cta {
      padding: 9px 16px;
      border-radius: 999px;
      font-weight: 600;
      color: #04231b !important;
      background: var(--mint);
      box-shadow: 0 0 22px rgba(110, 231, 183, 0.35);
      transition: transform 0.15s ease, box-shadow 0.15s ease;
    }
    .nav-cta:hover { transform: translateY(-2px); box-shadow: 0 8px 28px rgba(110, 231, 183, 0.45); }

    /* Hero */
    .hero {
      display: grid;
      grid-template-columns: 1.05fr 0.95fr;
      align-items: center;
      gap: 56px;
      padding: 74px 0 64px;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 7px 14px;
      font-size: 12.5px;
      letter-spacing: 0.12em;
      text-transform: uppercase;
      color: var(--pucat);
      background: rgba(167, 243, 208, 0.08);
      border: 1px solid rgba(167, 243, 208, 0.22);
      border-radius: 999px;
    }
    .badge i {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--mint);
      box-shadow: 0 0 10px var(--mint);
    }
    h1 {
      margin: 20px 0 0;
      font-size: clamp(38px, 5.6vw, 64px);
      line-height: 1.05;
      letter-spacing: -0.025em;
      font-weight: 800;
    }
    h1 .mint {
      color: var(--mint);
      text-shadow: 0 0 32px rgba(110, 231, 183, 0.45);
    }
    .lead {
      margin: 20px 0 0;
      max-width: 520px;
      font-size: 17px;
      line-height: 1.7;
      color: var(--pucat);
    }
    .hero-actions {
      display: flex;
      flex-wrap: wrap;
      gap: 12px;
      margin-top: 30px;
    }
    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 9px;
      padding: 13px 24px;
      font-size: 15.5px;
      font-weight: 650;
      text-decoration: none;
      border-radius: 12px;
      transition: transform 0.16s ease, filter 0.16s ease, box-shadow 0.16s ease;
    }
    .btn:hover { transform: translateY(-3px); }
    .btn.primary {
      color: #03231a;
      background: linear-gradient(135deg, var(--mint), #34d399 55%, #059669);
      box-shadow: 0 14px 34px rgba(5, 150, 105, 0.42), 0 0 24px rgba(110, 231, 183, 0.28);
    }
    .btn.primary:hover { filter: brightness(1.05); box-shadow: 0 18px 40px rgba(5, 150, 105, 0.55); }
    .btn.ghost {
      color: var(--teks);
      background: rgba(167, 243, 208, 0.07);
      border: 1px solid rgba(167, 243, 208, 0.3);
      backdrop-filter: blur(8px);
      -webkit-backdrop-filter: blur(8px);
    }
    .btn.ghost:hover { background: rgba(167, 243, 208, 0.13); }
    .meta {
      display: flex;
      flex-wrap: wrap;
      gap: 8px 18px;
      margin-top: 26px;
      font-size: 13px;
      color: rgba(167, 243, 208, 0.85);
    }
    .meta span { display: inline-flex; align-items: center; gap: 7px; }
    .meta span::before {
      content: "";
      width: 5px;
      height: 5px;
      border-radius: 50%;
      background: var(--mint);
    }

    /* Kartu kaca */
    .glass {
      background: rgba(2, 44, 34, 0.5);
      border: 1px solid rgba(167, 243, 208, 0.24);
      border-radius: 20px;
      backdrop-filter: blur(14px);
      -webkit-backdrop-filter: blur(14px);
      box-shadow: 0 24px 60px rgba(0, 0, 0, 0.38);
    }
    .hero-card {
      padding: 26px;
      text-align: center;
    }
    .card-top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      font-size: 12.5px;
      letter-spacing: 0.09em;
      text-transform: uppercase;
      color: var(--pucat);
    }
    .live {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      color: var(--mint);
    }
    .live i {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: var(--mint);
      box-shadow: 0 0 10px var(--mint);
      animation: denyut 1.8s ease-in-out infinite;
    }
    @keyframes denyut {
      0%, 100% { opacity: 1; transform: scale(1); }
      50% { opacity: 0.35; transform: scale(0.7); }
    }
    .big-number {
      margin: 14px 0 4px;
      font-size: clamp(76px, 9vw, 108px);
      line-height: 1;
      font-weight: 800;
      letter-spacing: -0.03em;
      color: var(--mint);
      text-shadow: 0 0 18px rgba(110, 231, 183, 0.55), 0 0 48px rgba(5, 150, 105, 0.5);
    }
    .card-sub {
      margin: 0 0 20px;
      font-size: 13.5px;
      color: rgba(167, 243, 208, 0.8);
    }
    .chips {
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      gap: 7px;
    }
    .chip {
      padding: 5px 13px;
      font-size: 13px;
      color: var(--pucat);
      background: rgba(167, 243, 208, 0.1);
      border: 1px solid rgba(167, 243, 208, 0.24);
      border-radius: 999px;
    }
    .card-foot {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-top: 22px;
      padding-top: 16px;
      border-top: 1px solid rgba(167, 243, 208, 0.14);
      font-size: 13px;
      color: rgba(167, 243, 208, 0.8);
    }
    .card-foot b { color: var(--teks); font-weight: 650; }

    /* Bagian umum */
    section { scroll-margin-top: 110px; }
    .judul-bagian {
      max-width: 620px;
      margin: 0 auto 40px;
      text-align: center;
    }
    .judul-bagian .eyebrow {
      font-size: 12.5px;
      letter-spacing: 0.16em;
      text-transform: uppercase;
      color: var(--mint);
    }
    .judul-bagian h2 {
      margin: 10px 0 12px;
      font-size: clamp(28px, 3.6vw, 40px);
      letter-spacing: -0.02em;
      font-weight: 750;
    }
    .judul-bagian p {
      margin: 0;
      font-size: 15.5px;
      line-height: 1.7;
      color: var(--pucat);
    }

    /* Fitur */
    .fitur { padding: 56px 0; }
    .grid-fitur {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 18px;
    }
    .fitur-kartu {
      padding: 26px 24px;
      transition: transform 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease;
    }
    .fitur-kartu:hover {
      transform: translateY(-5px);
      border-color: rgba(110, 231, 183, 0.5);
      box-shadow: 0 28px 60px rgba(0, 0, 0, 0.45), 0 0 26px rgba(5, 150, 105, 0.22);
    }
    .ikon {
      display: grid;
      place-items: center;
      width: 44px;
      height: 44px;
      margin-bottom: 16px;
      border-radius: 13px;
      color: var(--mint);
      background: rgba(5, 150, 105, 0.18);
      border: 1px solid rgba(110, 231, 183, 0.28);
      box-shadow: inset 0 0 18px rgba(110, 231, 183, 0.12);
    }
    .ikon svg { width: 21px; height: 21px; }
    .fitur-kartu h3 { margin: 0 0 8px; font-size: 17px; }
    .fitur-kartu p { margin: 0; font-size: 14px; line-height: 1.65; color: var(--pucat); }

    /* Cara kerja */
    .cara { padding: 56px 0; }
    .grid-cara {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 18px;
    }
    .langkah {
      position: relative;
      padding: 28px 24px;
    }
    .langkah .angka {
      font-size: 30px;
      font-weight: 800;
      color: var(--mint);
      text-shadow: 0 0 18px rgba(110, 231, 183, 0.5);
    }
    .langkah h3 { margin: 10px 0 8px; font-size: 17px; }
    .langkah p { margin: 0; font-size: 14px; line-height: 1.65; color: var(--pucat); }
    .langkah::after {
      content: "";
      position: absolute;
      top: 40px;
      right: -9px;
      width: 18px;
      height: 1px;
      background: rgba(167, 243, 208, 0.3);
    }
    .langkah:last-child::after { display: none; }

    /* CTA */
    .cta { padding: 56px 0 72px; }
    .cta-kartu {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 28px;
      padding: 40px 44px;
      background:
        radial-gradient(600px 220px at 100% 0%, rgba(5, 150, 105, 0.35), transparent 70%),
        rgba(2, 44, 34, 0.55);
    }
    .cta-kartu h2 {
      margin: 0 0 8px;
      font-size: clamp(24px, 3vw, 34px);
      letter-spacing: -0.02em;
    }
    .cta-kartu p { margin: 0; font-size: 15px; color: var(--pucat); }

    footer {
      position: relative;
      z-index: 1;
      padding: 26px 0 38px;
      border-top: 1px solid rgba(167, 243, 208, 0.12);
      font-size: 13px;
      color: rgba(167, 243, 208, 0.7);
    }
    .footer-dalam {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      flex-wrap: wrap;
    }
    .footer-dalam a { color: var(--pucat); text-decoration: none; }
    .footer-dalam a:hover { color: var(--teks); }

    @media (max-width: 900px) {
      .hero { grid-template-columns: 1fr; gap: 40px; padding-top: 52px; }
      .hero-card { max-width: 440px; margin: 0 auto; }
      .grid-fitur, .grid-cara { grid-template-columns: 1fr; }
      .langkah::after { display: none; }
      .cta-kartu { flex-direction: column; align-items: flex-start; padding: 32px 28px; }
    }
    @media (max-width: 640px) {
      .bungkus { padding: 0 16px; }
      .nav-links a:not(.nav-cta) { display: none; }
      .nav { padding: 10px 12px 10px 16px; }
      .hero { padding: 44px 0 40px; }
      .meta { gap: 6px 14px; }
      .footer-dalam { flex-direction: column; align-items: flex-start; }
    }
    @media (prefers-reduced-motion: reduce) {
      html { scroll-behavior: auto; }
      .kunang span, .live i { animation: none; }
      .kunang span { opacity: 0.4; }
      .btn:hover, .fitur-kartu:hover, .nav-cta:hover { transform: none; }
    }
  </style>
</head>
<body>
  <canvas id="hujan"></canvas>
  <div class="kunang" id="kunang" aria-hidden="true"></div>

  <div class="bungkus">
    <header class="nav">
      <a class="brand" href="/">
        <span class="mark">
          <svg viewBox="0 0 24 24" fill="none" stroke="#6ee7b7" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2C12 2 5 10.5 5 15a7 7 0 0 0 14 0c0-4.5-7-13-7-13z"/>
          </svg>
        </span>
        <span>Hutan Antrean</span>
      </a>
      <nav class="nav-links">
        <a href="#fitur">Fitur</a>
        <a href="#cara">Cara Kerja</a>
        <a href="/petugas">Area Petugas</a>
        <a class="nav-cta" href="/antrean">Buka Antrean</a>
      </nav>
    </header>

    <main>
      <section class="hero">
        <div class="hero-copy">
          <span class="badge"><i></i>Antrean digital · tenang &amp; modern</span>
          <h1>Antrean yang tenang,<br><span class="mint">seperti hujan malam.</span></h1>
          <p class="lead">Petugas membuatkan nomor antrean untukmu, lalu kamu cukup memindai QR untuk membuka halaman antrean pribadi. Pantau posisi dan estimasi tanpa berdesakan.</p>
          <div class="hero-actions">
            <a class="btn primary" href="/antrean">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
              Buka Antrean
            </a>
            <a class="btn ghost" href="#cara">Lihat Cara Kerja</a>
          </div>
          <div class="meta">
            <span>Tanpa daftar</span>
            <span>Cukup pindai QR</span>
            <span>Gratis</span>
          </div>
        </div>

        <div class="hero-card glass" aria-label="Pratinjau nomor antrean">
          <div class="card-top">
            <span>Nomor terakhir</span>
            <span class="live"><i></i>Live</span>
          </div>
          <div class="big-number">{{if .Terakhir}}{{.Terakhir}}{{else}}A-000{{end}}</div>
          <p class="card-sub">{{if .Terakhir}}Sedang dipanggil. Mohon bersiap. {{else}}Belum ada antrean hari ini.{{end}}</p>
          {{if .Sebelumnya}}
            <div class="chips">
              {{range .Sebelumnya}}<span class="chip">{{.}}</span>{{end}}
            </div>
          {{else}}
            <div class="chips">
              <span class="chip">A-000</span>
            </div>
          {{end}}
          <div class="card-foot">
            <span>Total hari ini</span>
            <span><b>{{.Total}}</b> nomor</span>
          </div>
        </div>
      </section>

      <section class="fitur" id="fitur">
        <div class="judul-bagian">
          <div class="eyebrow">Kenapa Hutan Antrean</div>
          <h2>Sederhana, cepat, dan menenangkan</h2>
          <p>Semua yang kamu butuhkan untuk mengelola antrean kecil, dibungkus dalam antarmuka kaca bernuansa hutan malam.</p>
        </div>
        <div class="grid-fitur">
          <article class="fitur-kartu glass">
            <div class="ikon">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4.09 12.69a1 1 0 0 0 .77 1.64H11l-1 7.67 8.91-10.69a1 1 0 0 0-.77-1.64H12z"/></svg>
            </div>
            <h3>Nomor dari petugas</h3>
            <p>Petugas membuat nomor dalam sekali tekan. Nomor langsung muncul beserta QR untuk dipindai pengunjung.</p>
          </article>
          <article class="fitur-kartu glass">
            <div class="ikon">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/><path d="M12 7v5l3 2"/></svg>
            </div>
            <h3>Status real-time</h3>
            <p>Posisi dan estimasi tunggu diperbarui otomatis, jadi kamu tahu kapan harus bersiap.</p>
          </article>
          <article class="fitur-kartu glass">
            <div class="ikon">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><path d="M14 14h3v3h-3z"/><path d="M20 14v3"/><path d="M14 20h3"/><path d="M20 20h1"/></svg>
            </div>
            <h3>QR per tiket</h3>
            <p>Setiap nomor punya QR sendiri. Pindai sekali, halaman tiket langsung terbuka di HP.</p>
          </article>
        </div>
      </section>

      <section class="cara" id="cara">
        <div class="judul-bagian">
          <div class="eyebrow">Cara Kerja</div>
          <h2>Tiga langkah, cukup pindai</h2>
          <p>Alurnya sederhana: petugas membuat nomor, kamu pindai QR, lalu pantau status.</p>
        </div>
        <div class="grid-cara">
          <article class="langkah glass">
            <div class="angka">01</div>
            <h3>Petugas membuat nomor</h3>
            <p>Pilih layanan yang dibutuhkan, lalu petugas membuatkan nomor antrean untukmu.</p>
          </article>
          <article class="langkah glass">
            <div class="angka">02</div>
            <h3>Pindai QR</h3>
            <p>Arahkan kamera HP ke QR yang ditunjukkan petugas. Halaman tiketmu langsung terbuka.</p>
          </article>
          <article class="langkah glass">
            <div class="angka">03</div>
            <h3>Pantau dengan tenang</h3>
            <p>Posisi dan estimasi diperbarui otomatis. Duduk santai dan tunggu giliran dipanggil.</p>
          </article>
        </div>
      </section>

      <section class="cta">
        <div class="cta-kartu glass">
          <div>
            <h2>Siap antre dengan tenang?</h2>
            <p>Minta nomor ke petugas, pindai QR, lalu pantau statusmu dari HP.</p>
          </div>
          <a class="btn primary" href="/antrean">
            Buka Halaman Antrean
            <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
          </a>
        </div>
      </section>
    </main>
  </div>

  <footer>
    <div class="bungkus footer-dalam">
      <span>&copy; 2026 Hutan Antrean · Hujan Malam di Hutan Hijau</span>
      <span><a href="/antrean">Halaman Antrean</a> &nbsp;·&nbsp; <a href="/petugas">Area Petugas</a> &nbsp;·&nbsp; <a href="#fitur">Fitur</a> &nbsp;·&nbsp; <a href="#cara">Cara Kerja</a></span>
    </div>
  </footer>

  <script>
    (function () {
      var kurangi = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

      var canvas = document.getElementById('hujan');
      var ctx = canvas.getContext('2d');
      var W = 0, H = 0, drops = [];

      function tetesBaru(acak) {
        return {
          x: Math.random() * W,
          y: acak ? Math.random() * H : -40,
          panjang: 10 + Math.random() * 26,
          kecepatan: 2.5 + Math.random() * 5.5,
          alpha: 0.08 + Math.random() * 0.3
        };
      }

      function ukuran() {
        W = canvas.width = window.innerWidth;
        H = canvas.height = window.innerHeight;
        var jumlah = Math.min(150, Math.floor(W * 0.075) + 34);
        drops = [];
        for (var i = 0; i < jumlah; i++) drops.push(tetesBaru(true));
      }

      function gambar() {
        ctx.clearRect(0, 0, W, H);
        ctx.lineWidth = 1.2;
        ctx.lineCap = 'round';
        for (var i = 0; i < drops.length; i++) {
          var d = drops[i];
          ctx.strokeStyle = 'rgba(167, 243, 208, ' + d.alpha + ')';
          ctx.beginPath();
          ctx.moveTo(d.x, d.y);
          ctx.lineTo(d.x - d.panjang * 0.16, d.y + d.panjang);
          ctx.stroke();

          d.y += d.kecepatan;
          d.x -= d.kecepatan * 0.16;
          if (d.y > H || d.x < -40) drops[i] = tetesBaru(false);
        }
        requestAnimationFrame(gambar);
      }

      window.addEventListener('resize', ukuran);
      ukuran();
      if (!kurangi) gambar();

      var kunang = document.getElementById('kunang');
      if (!kurangi) {
        for (var k = 0; k < 16; k++) {
          var s = document.createElement('span');
          s.style.left = (Math.random() * 100) + '%';
          s.style.top = (Math.random() * 100) + '%';
          s.style.animationDuration = (9 + Math.random() * 10) + 's';
          s.style.animationDelay = (-Math.random() * 14) + 's';
          s.style.opacity = (0.25 + Math.random() * 0.5).toFixed(2);
          kunang.appendChild(s);
        }
      }
    })();
  </script>
</body>
</html>`

var tmplBeranda = template.Must(template.New("beranda").Parse(halamanBeranda))

func (a *Aplikasi) beranda(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	state := a.data.Snapshot()

	// Tampilkan tiket terbaru; tiket batal tidak dihitung.
	tiket := make([]queue.Tiket, 0, len(state.Tiket))
	for _, t := range state.Tiket {
		if t.Status != queue.StatusCancelled {
			tiket = append(tiket, t)
		}
	}
	sort.SliceStable(tiket, func(i, j int) bool {
		return tiket[i].DibuatPada > tiket[j].DibuatPada
	})

	data := BerandaData{Total: len(tiket)}
	if len(tiket) > 0 {
		data.Terakhir = tiket[0].Nomor
		for i := 1; i < len(tiket) && len(data.Sebelumnya) < 6; i++ {
			data.Sebelumnya = append(data.Sebelumnya, tiket[i].Nomor)
		}
	}

	if err := tmplBeranda.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
