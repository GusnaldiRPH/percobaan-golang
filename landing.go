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
  <meta name="theme-color" content="#07080a">
  <title>Hutan Antrean — Antrean Digital Presisi</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600&family=Space+Grotesk:wght@300;400;500;600;700&family=Syncopate:wght@400;700&display=swap" rel="stylesheet">
  <script src="https://cdn.tailwindcss.com"></script>
  <style>
    :root { color-scheme: dark; }
    html { background: #07080a; scroll-behavior: smooth; }
    body {
      margin: 0;
      background: #07080a;
      color: #ffffff;
      font-family: 'Space Grotesk', system-ui, -apple-system, sans-serif;
      -webkit-font-smoothing: antialiased;
      overflow-x: hidden;
    }
    .font-syncopate { font-family: 'Syncopate', sans-serif; }
    .font-inter { font-family: 'Inter', system-ui, sans-serif; }
    .bg-video {
      position: fixed;
      inset: 0;
      width: 100%;
      height: 100%;
      object-fit: cover;
      z-index: 0;
      opacity: 0.55;
    }
    .video-vignette {
      position: fixed;
      inset: 0;
      z-index: 1;
      pointer-events: none;
      background:
        radial-gradient(ellipse at 50% 42%, rgba(7, 8, 10, 0.42) 0%, rgba(7, 8, 10, 0.78) 52%, rgba(7, 8, 10, 0.97) 100%),
        linear-gradient(to bottom, rgba(7, 8, 10, 0.72) 0%, rgba(7, 8, 10, 0.24) 35%, rgba(7, 8, 10, 0.95) 100%);
    }
    .grid-overlay {
      position: fixed;
      inset: 0;
      z-index: 2;
      pointer-events: none;
      background-image:
        linear-gradient(to right, rgba(255, 255, 255, 0.04) 1px, transparent 1px),
        linear-gradient(to bottom, rgba(255, 255, 255, 0.04) 1px, transparent 1px);
      background-size: 60px 60px;
      -webkit-mask-image: radial-gradient(ellipse at 50% 40%, black 10%, transparent 78%);
      mask-image: radial-gradient(ellipse at 50% 40%, black 10%, transparent 78%);
    }
    .hero-title {
      font-family: 'Syncopate', sans-serif;
      font-weight: 700;
      font-size: clamp(1.75rem, 5.2vw, 4.25rem);
      line-height: 1.08;
      letter-spacing: 0.005em;
      text-transform: uppercase;
    }
    .title-muted { color: rgba(255, 255, 255, 0.4); }
    .text-chrome {
      background: linear-gradient(180deg, #ffffff 0%, #e6e9ed 35%, #9aa3ad 60%, #ffffff 100%);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
    }
    .glass {
      background: rgba(255, 255, 255, 0.035);
      border: 1px solid rgba(255, 255, 255, 0.1);
      -webkit-backdrop-filter: blur(20px);
      backdrop-filter: blur(20px);
      box-shadow: 0 30px 80px rgba(0, 0, 0, 0.45);
    }
    .corner { position: absolute; width: 22px; height: 22px; pointer-events: none; }
    .corner-tl { top: -1px; left: -1px; border-top: 1px solid rgba(255, 255, 255, 0.5); border-left: 1px solid rgba(255, 255, 255, 0.5); }
    .corner-tr { top: -1px; right: -1px; border-top: 1px solid rgba(255, 255, 255, 0.5); border-right: 1px solid rgba(255, 255, 255, 0.5); }
    .corner-bl { bottom: -1px; left: -1px; border-bottom: 1px solid rgba(255, 255, 255, 0.5); border-left: 1px solid rgba(255, 255, 255, 0.5); }
    .corner-br { bottom: -1px; right: -1px; border-bottom: 1px solid rgba(255, 255, 255, 0.5); border-right: 1px solid rgba(255, 255, 255, 0.5); }
    .nav-link {
      position: relative;
      font-size: 11px;
      letter-spacing: 0.22em;
      text-transform: uppercase;
      color: rgba(255, 255, 255, 0.5);
      transition: color 0.2s ease;
    }
    .nav-link::after {
      content: "";
      position: absolute;
      left: 0;
      bottom: -7px;
      width: 0;
      height: 1px;
      background: #ffffff;
      transition: width 0.25s ease;
    }
    .nav-link:hover { color: #ffffff; }
    .nav-link:hover::after { width: 100%; }
    .btn-tech {
      position: relative;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 0.75rem;
      overflow: hidden;
      isolation: isolate;
      padding: 1rem 1.6rem;
      border: 1px solid rgba(255, 255, 255, 0.28);
      font-family: 'Syncopate', sans-serif;
      font-size: 9px;
      letter-spacing: 0.22em;
      text-transform: uppercase;
      color: #ffffff;
      background: transparent;
      transition: color 0.35s ease, border-color 0.35s ease;
    }
    .btn-tech::before {
      content: "";
      position: absolute;
      inset: 0;
      z-index: -1;
      background: #ffffff;
      transform: translateY(101%);
      transition: transform 0.4s cubic-bezier(0.77, 0, 0.18, 1);
    }
    .btn-tech:hover { color: #07080a; border-color: #ffffff; }
    .btn-tech:hover::before { transform: translateY(0); }
    .btn-tech svg { transition: transform 0.3s ease; }
    .btn-tech:hover svg { transform: translateX(4px); }
    .play-ring { transition: border-color 0.3s ease, background-color 0.3s ease, transform 0.3s ease; }
    .play-trigger:hover .play-ring {
      border-color: rgba(255, 255, 255, 0.7);
      background: rgba(255, 255, 255, 0.08);
      transform: scale(1.05);
    }
    .live-dot { animation: live-pulse 1.8s ease-in-out infinite; }
    @keyframes live-pulse {
      0%, 100% { opacity: 1; transform: scale(1); }
      50% { opacity: 0.3; transform: scale(0.65); }
    }
    .progress-track { height: 3px; overflow: hidden; background: rgba(255, 255, 255, 0.1); }
    .progress-fill {
      height: 100%;
      transform-origin: left;
      background: linear-gradient(90deg, rgba(16, 185, 129, 0.3), #10b981);
      box-shadow: 0 0 14px rgba(16, 185, 129, 0.65);
      animation: progress-grow 1.4s cubic-bezier(0.2, 0.8, 0.2, 1) both;
    }
    @keyframes progress-grow {
      from { transform: scaleX(0); }
      to { transform: scaleX(1); }
    }
    .cta-glow {
      background:
        radial-gradient(900px 300px at 100% 0%, rgba(16, 185, 129, 0.18), transparent 65%),
        linear-gradient(135deg, rgba(255, 255, 255, 0.06), rgba(255, 255, 255, 0.012));
    }
    .section-title {
      font-family: 'Syncopate', sans-serif;
      font-weight: 700;
      font-size: clamp(1.35rem, 2.8vw, 2.15rem);
      line-height: 1.2;
      letter-spacing: 0.01em;
      text-transform: uppercase;
    }
    .modal-shell { box-shadow: 0 40px 120px rgba(0, 0, 0, 0.7); }
    .drawer-link {
      display: flex;
      align-items: center;
      justify-content: space-between;
      border-bottom: 1px solid rgba(255, 255, 255, 0.08);
      padding: 1.1rem 0;
      font-family: 'Syncopate', sans-serif;
      font-size: 12px;
      letter-spacing: 0.2em;
      text-transform: uppercase;
      color: rgba(255, 255, 255, 0.75);
    }
    .drawer-link:hover { color: #ffffff; }
    @media (prefers-reduced-motion: reduce) {
      html { scroll-behavior: auto; }
      .live-dot, .progress-fill { animation: none; }
      .btn-tech::before { transition: none; }
      .play-ring, .nav-link::after, .btn-tech svg { transition: none; }
    }
  </style>
</head>
<body>
  <video id="bg-video" class="bg-video" autoplay muted loop playsinline preload="metadata" aria-hidden="true">
    <source src="https://strvid.nyc3.cdn.digitaloceanspaces.com/motionsite/abstract-video.mp4" type="video/mp4">
  </video>
  <div class="video-vignette" aria-hidden="true"></div>
  <div class="grid-overlay" aria-hidden="true"></div>

  <div class="relative z-10">
    <header class="absolute inset-x-0 top-0 z-40">
      <div class="mx-auto flex h-24 max-w-[1400px] items-center justify-between px-6 lg:px-12">
        <a href="/" class="flex items-center gap-3 sm:gap-4" aria-label="Hutan Antrean — Beranda">
          <span class="grid h-10 w-10 place-items-center border border-white/25 bg-white/[0.02] sm:h-11 sm:w-11">
            <svg class="h-5 w-5 text-white/85" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M12 2 21 7v10l-9 5-9-5V7l9-5Z"/>
              <path d="m3 7 9 5 9-5"/>
              <path d="M12 12v10"/>
            </svg>
          </span>
          <span class="font-syncopate text-[10px] font-bold uppercase leading-tight tracking-[0.28em] text-white sm:text-[12px]">
            Hutan
            <span class="block text-[8px] tracking-[0.34em] text-white/40 sm:text-[9px]">Antrean</span>
          </span>
        </a>

        <nav class="hidden items-center gap-10 lg:flex" aria-label="Navigasi utama">
          <a class="nav-link" href="#fitur">Fitur</a>
          <a class="nav-link" href="#cara">Cara Kerja</a>
          <a class="nav-link" href="/petugas">Area Petugas</a>
        </nav>

        <div class="hidden lg:block">
          <a href="/antrean" class="btn-tech">
            Buka Antrean
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
          </a>
        </div>

        <button id="drawer-button" type="button" class="grid h-11 w-11 place-items-center border border-white/20 text-white/80 lg:hidden" aria-expanded="false" aria-controls="drawer" aria-label="Buka menu navigasi">
          <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true"><path d="M4 7h16"/><path d="M4 12h16"/><path d="M4 17h16"/></svg>
        </button>
      </div>
    </header>

    <div id="drawer" class="fixed inset-0 z-50 hidden lg:hidden">
      <div class="absolute inset-0 bg-black/70 backdrop-blur-sm" data-close-drawer></div>
      <aside class="absolute inset-y-0 right-0 flex w-[86%] max-w-sm flex-col border-l border-white/10 bg-[#07080a]/95 px-7 pb-8 pt-6">
        <div class="flex items-center justify-between">
          <span class="font-syncopate text-[11px] font-bold uppercase tracking-[0.28em] text-white">Menu</span>
          <button type="button" class="grid h-10 w-10 place-items-center border border-white/20 text-white/70" data-close-drawer aria-label="Tutup menu">
            <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="m6 6 12 12"/><path d="M18 6 6 18"/></svg>
          </button>
        </div>
        <nav class="mt-8 flex flex-col" aria-label="Navigasi seluler">
          <a class="drawer-link" href="#fitur" data-close-drawer>Fitur <span aria-hidden="true">↗</span></a>
          <a class="drawer-link" href="#cara" data-close-drawer>Cara Kerja <span aria-hidden="true">↗</span></a>
          <a class="drawer-link" href="/petugas" data-close-drawer>Area Petugas <span aria-hidden="true">↗</span></a>
          <a class="drawer-link" href="/antrean" data-close-drawer>Buka Antrean <span aria-hidden="true">↗</span></a>
        </nav>
        <a href="/antrean" class="btn-tech mt-auto" data-close-drawer>
          Buka Antrean
          <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
        </a>
        <p class="mt-4 text-[9px] uppercase tracking-[0.2em] text-white/30">Antrean digital · tenang &amp; modern</p>
      </aside>
    </div>

    <main>
      <section class="relative mx-auto flex min-h-[calc(100vh-112px)] max-w-[1400px] flex-col justify-center px-6 pb-12 pt-36 lg:px-12">
        <div class="grid items-center gap-14 lg:grid-cols-[1.1fr_0.9fr] xl:gap-20">
          <div class="max-w-3xl">
            <div class="flex items-center gap-4">
              <span class="h-px w-10 bg-white/30" aria-hidden="true"></span>
              <span class="font-syncopate text-[9px] uppercase tracking-[0.3em] text-white/55 sm:text-[10px]">Antrean Digital · Tenang &amp; Modern</span>
              <span class="relative flex h-1.5 w-1.5" aria-hidden="true">
                <span class="live-dot absolute inline-flex h-full w-full rounded-full bg-white"></span>
              </span>
            </div>

            <h1 class="hero-title mt-8">
              <span class="block text-white">Antrean</span>
              <span class="title-muted block">Tertata.</span>
              <span class="block text-white">Tanpa</span>
              <span class="title-muted block">Berdesakan.</span>
            </h1>

            <p class="font-inter mt-8 max-w-xl text-sm font-light leading-7 text-slate-300 sm:text-base sm:leading-8">
              Petugas membuatkan nomor antrean untukmu, lalu kamu cukup memindai QR untuk membuka halaman antrean pribadi. Pantau posisi dan estimasi tanpa berdesakan.
            </p>

            <div class="mt-10 flex flex-wrap items-center gap-6">
              <a href="/antrean" class="btn-tech">
                Buka Antrean
                <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
              </a>

              <button id="demo-open" type="button" class="play-trigger group flex items-center gap-3 text-left" aria-haspopup="dialog" aria-controls="demo-modal">
                <span class="play-ring grid h-12 w-12 place-items-center rounded-full border border-white/30 bg-white/[0.02]">
                  <svg class="ml-0.5 h-4 w-4 text-white/80" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M8 5v14l11-7z"/></svg>
                </span>
                <span class="font-syncopate text-[9px] uppercase tracking-[0.24em] text-white/55 transition group-hover:text-white">Lihat Cara Kerja</span>
              </button>
            </div>

            <div class="mt-10 flex flex-wrap gap-x-8 gap-y-3 text-[9px] uppercase tracking-[0.22em] text-white/40 sm:text-[10px]">
              <span class="flex items-center gap-2"><i class="h-1 w-1 bg-emerald-400" aria-hidden="true"></i>Tanpa daftar</span>
              <span class="flex items-center gap-2"><i class="h-1 w-1 bg-emerald-400" aria-hidden="true"></i>Cukup pindai QR</span>
              <span class="flex items-center gap-2"><i class="h-1 w-1 bg-emerald-400" aria-hidden="true"></i>Gratis</span>
            </div>
          </div>

          <div class="relative mx-auto w-full max-w-[440px] lg:ml-auto">
            <div class="mb-3 flex items-center justify-between text-[8px] uppercase tracking-[0.26em] text-white/30" aria-hidden="true">
              <span>Live Telemetry</span>
              <span>SYS.04 / QUEUE</span>
            </div>

            <div class="glass relative p-7 sm:p-8">
              <span class="corner corner-tl" aria-hidden="true"></span>
              <span class="corner corner-tr" aria-hidden="true"></span>
              <span class="corner corner-bl" aria-hidden="true"></span>
              <span class="corner corner-br" aria-hidden="true"></span>

              <div class="flex items-center justify-between gap-4">
                <div class="flex items-center gap-2.5">
                  <span class="relative flex h-2 w-2" aria-hidden="true">
                    <span class="live-dot absolute inline-flex h-full w-full rounded-full bg-emerald-400"></span>
                  </span>
                  <span class="font-syncopate text-[9px] uppercase tracking-[0.22em] text-emerald-400">Sistem Online</span>
                </div>
                <span class="border border-white/10 bg-white/[0.03] px-2 py-1 font-syncopate text-[8px] tracking-[0.16em] text-white/35">v4.8.2</span>
              </div>

              <div class="mt-7">
                <p class="text-[9px] uppercase tracking-[0.24em] text-white/40">Nomor terakhir</p>
                <div class="mt-2 font-syncopate text-[42px] font-bold leading-none tracking-tight text-white sm:text-5xl">{{if .Terakhir}}{{.Terakhir}}{{else}}A-000{{end}}</div>
                <p class="font-inter mt-3 text-xs leading-6 text-slate-400">{{if .Terakhir}}Sedang dipanggil. Mohon bersiap.{{else}}Belum ada antrean hari ini.{{end}}</p>
              </div>

              <div class="mt-7 space-y-5">
                <div>
                  <div class="flex items-baseline justify-between gap-4">
                    <span class="text-[9px] uppercase tracking-[0.2em] text-white/40">Tiket hari ini</span>
                    <span class="font-syncopate text-[11px] tracking-[0.12em] text-white">{{.Total}}</span>
                  </div>
                  <div class="progress-track mt-2.5"><div class="progress-fill" style="width:78%"></div></div>
                </div>
                <div>
                  <div class="flex items-baseline justify-between gap-4">
                    <span class="text-[9px] uppercase tracking-[0.2em] text-white/40">Efisiensi antrean</span>
                    <span class="font-syncopate text-[11px] tracking-[0.12em] text-white">99.8%</span>
                  </div>
                  <div class="progress-track mt-2.5"><div class="progress-fill" style="width:99.8%; animation-delay:120ms"></div></div>
                </div>
              </div>

              <div class="mt-6">
                <div class="flex items-center justify-between gap-4">
                  <span class="text-[9px] uppercase tracking-[0.2em] text-white/40">Riwayat terbaru</span>
                  <span class="text-[8px] uppercase tracking-[0.2em] text-white/25">Queue</span>
                </div>
                <div class="mt-3 flex flex-wrap gap-2">
                  {{if .Sebelumnya}}
                    {{range .Sebelumnya}}<span class="border border-white/10 bg-white/[0.03] px-3 py-1 font-syncopate text-[9px] tracking-[0.16em] text-white/45">{{.}}</span>{{end}}
                  {{else}}
                    <span class="border border-white/10 bg-white/[0.03] px-3 py-1 font-syncopate text-[9px] tracking-[0.16em] text-white/45">A-000</span>
                  {{end}}
                </div>
              </div>

              <div class="mt-7 flex items-center justify-between gap-4 border-t border-white/10 pt-5 text-[8px] uppercase tracking-[0.2em]">
                <span class="text-white/35">Latensi grid: <span class="text-white/60">2.4ms</span></span>
                <span class="flex items-center gap-2 text-emerald-400">
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" aria-hidden="true"></span>
                  Optimal
                </span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section id="metrik" class="relative border-t border-white/10 bg-[#07080a]/55 backdrop-blur-sm">
        <div class="mx-auto grid max-w-[1400px] grid-cols-1 px-6 sm:grid-cols-3 lg:px-12">
          <div class="flex items-center gap-4 border-b border-white/10 py-7 last:border-b-0 sm:border-b-0 sm:border-r sm:px-8 sm:first:pl-0 sm:last:border-r-0 sm:last:pr-0">
            <span class="grid h-10 w-10 shrink-0 place-items-center border border-white/10 bg-white/[0.03] text-emerald-400">
              <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z"/><path d="m9 12 2 2 4-4"/></svg>
            </span>
            <div>
              <div class="font-syncopate text-[22px] font-bold leading-none text-chrome"><span data-count data-target="3">3</span></div>
              <div class="mt-2 text-[9px] uppercase tracking-[0.2em] text-white/40">Langkah mudah</div>
            </div>
          </div>

          <div class="flex items-center gap-4 border-b border-white/10 py-7 last:border-b-0 sm:border-b-0 sm:border-r sm:px-8 sm:first:pl-0 sm:last:border-r-0 sm:last:pr-0">
            <span class="grid h-10 w-10 shrink-0 place-items-center border border-white/10 bg-white/[0.03] text-emerald-400">
              <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m20 6-11 11-5-5"/></svg>
            </span>
            <div>
              <div class="font-syncopate text-[22px] font-bold leading-none text-chrome"><span data-count data-target="1">1</span></div>
              <div class="mt-2 text-[9px] uppercase tracking-[0.2em] text-white/40">Pindai QR</div>
            </div>
          </div>

          <div class="flex items-center gap-4 border-b border-white/10 py-7 last:border-b-0 sm:border-b-0 sm:border-r sm:px-8 sm:first:pl-0 sm:last:border-r-0 sm:last:pr-0">
            <span class="grid h-10 w-10 shrink-0 place-items-center border border-white/10 bg-white/[0.03] text-emerald-400">
              <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><path d="M12 3a15 15 0 0 1 0 18"/><path d="M12 3a15 15 0 0 0 0 18"/></svg>
            </span>
            <div>
              <div class="font-syncopate text-[22px] font-bold leading-none text-chrome"><span data-count data-target="24" data-suffix="/7">24/7</span></div>
              <div class="mt-2 text-[9px] uppercase tracking-[0.2em] text-white/40">Selalu siap</div>
            </div>
          </div>
        </div>
      </section>

      <section id="fitur" class="relative scroll-mt-24 border-t border-white/10 bg-[#07080a]/90 py-24">
        <div class="mx-auto max-w-[1400px] px-6 lg:px-12">
          <div class="max-w-2xl">
            <div class="flex items-center gap-4">
              <span class="h-px w-8 bg-emerald-400/60" aria-hidden="true"></span>
              <span class="font-syncopate text-[9px] uppercase tracking-[0.28em] text-emerald-400">Kenapa Hutan Antrean</span>
            </div>
            <h2 class="section-title mt-5">Sederhana, Cepat,<br><span class="title-muted">Menenangkan.</span></h2>
            <p class="font-inter mt-5 max-w-xl text-sm leading-7 text-slate-400 sm:text-base sm:leading-8">Semua yang kamu butuhkan untuk mengelola antrean kecil, dibungkus dalam antarmuka presisi bernuansa hutan malam.</p>
          </div>

          <div class="mt-14 grid gap-5 md:grid-cols-3">
            <article class="group relative border border-white/10 bg-white/[0.02] p-7 transition duration-300 hover:border-emerald-400/40 hover:bg-white/[0.04]">
              <span class="font-syncopate text-[8px] uppercase tracking-[0.24em] text-white/25">01 / Nomor</span>
              <div class="mt-6 grid h-11 w-11 place-items-center border border-white/15 bg-white/[0.03] text-emerald-400">
                <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13 2 4.09 12.69a1 1 0 0 0 .77 1.64H11l-1 7.67 8.91-10.69a1 1 0 0 0-.77-1.64H12z"/></svg>
              </div>
              <h3 class="mt-6 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">Nomor dari petugas</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Petugas membuat nomor dalam sekali tekan. Nomor langsung muncul beserta QR untuk dipindai pengunjung.</p>
              <span class="absolute right-5 top-5 h-2.5 w-2.5 border-r border-t border-white/25 transition group-hover:border-emerald-400" aria-hidden="true"></span>
            </article>

            <article class="group relative border border-white/10 bg-white/[0.02] p-7 transition duration-300 hover:border-emerald-400/40 hover:bg-white/[0.04]">
              <span class="font-syncopate text-[8px] uppercase tracking-[0.24em] text-white/25">02 / Status</span>
              <div class="mt-6 grid h-11 w-11 place-items-center border border-white/15 bg-white/[0.03] text-emerald-400">
                <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/><path d="M12 7v5l3 2"/></svg>
              </div>
              <h3 class="mt-6 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">Status real-time</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Posisi dan estimasi tunggu diperbarui otomatis, jadi kamu tahu kapan harus bersiap.</p>
              <span class="absolute right-5 top-5 h-2.5 w-2.5 border-r border-t border-white/25 transition group-hover:border-emerald-400" aria-hidden="true"></span>
            </article>

            <article class="group relative border border-white/10 bg-white/[0.02] p-7 transition duration-300 hover:border-emerald-400/40 hover:bg-white/[0.04]">
              <span class="font-syncopate text-[8px] uppercase tracking-[0.24em] text-white/25">03 / QR</span>
              <div class="mt-6 grid h-11 w-11 place-items-center border border-white/15 bg-white/[0.03] text-emerald-400">
                <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><path d="M14 14h3v3h-3z"/><path d="M20 14v3"/><path d="M14 20h3"/><path d="M20 20h1"/></svg>
              </div>
              <h3 class="mt-6 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">QR per tiket</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Setiap nomor punya QR sendiri. Pindai sekali, halaman tiket langsung terbuka di HP.</p>
              <span class="absolute right-5 top-5 h-2.5 w-2.5 border-r border-t border-white/25 transition group-hover:border-emerald-400" aria-hidden="true"></span>
            </article>
          </div>
        </div>
      </section>

      <section id="cara" class="relative scroll-mt-24 border-t border-white/10 bg-[#07080a]/90 py-24">
        <div class="mx-auto max-w-[1400px] px-6 lg:px-12">
          <div class="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
            <div class="max-w-xl">
              <div class="flex items-center gap-4">
                <span class="h-px w-8 bg-emerald-400/60" aria-hidden="true"></span>
                <span class="font-syncopate text-[9px] uppercase tracking-[0.28em] text-emerald-400">Cara Kerja</span>
              </div>
              <h2 class="section-title mt-5">Tiga Langkah,<br><span class="title-muted">Cukup Pindai.</span></h2>
            </div>
            <p class="font-inter max-w-sm text-sm leading-7 text-slate-400 sm:text-right">Alurnya sederhana: petugas membuat nomor, kamu pindai QR, lalu pantau status.</p>
          </div>

          <div class="mt-14 grid gap-5 md:grid-cols-3">
            <article class="relative overflow-hidden border border-white/10 bg-white/[0.02] p-8">
              <span class="font-syncopate text-3xl font-bold text-white/15">01</span>
              <h3 class="mt-7 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">Petugas membuat nomor</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Pilih layanan yang dibutuhkan, lalu petugas membuatkan nomor antrean untukmu.</p>
              <div class="mt-7 h-px w-full bg-gradient-to-r from-emerald-400/50 to-transparent"></div>
            </article>

            <article class="relative overflow-hidden border border-white/10 bg-white/[0.02] p-8">
              <span class="font-syncopate text-3xl font-bold text-white/15">02</span>
              <h3 class="mt-7 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">Pindai QR</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Arahkan kamera HP ke QR yang ditunjukkan petugas. Halaman tiketmu langsung terbuka.</p>
              <div class="mt-7 h-px w-full bg-gradient-to-r from-emerald-400/50 to-transparent"></div>
            </article>

            <article class="relative overflow-hidden border border-white/10 bg-white/[0.02] p-8">
              <span class="font-syncopate text-3xl font-bold text-white/15">03</span>
              <h3 class="mt-7 font-syncopate text-[12px] font-bold uppercase leading-5 tracking-[0.1em] text-white">Pantau dengan tenang</h3>
              <p class="font-inter mt-3 text-sm leading-7 text-slate-400">Posisi dan estimasi diperbarui otomatis. Duduk santai dan tunggu giliran dipanggil.</p>
              <div class="mt-7 h-px w-full bg-gradient-to-r from-emerald-400/50 to-transparent"></div>
            </article>
          </div>
        </div>
      </section>

      <section class="relative border-t border-white/10 bg-[#07080a]/90 py-24">
        <div class="mx-auto max-w-[1400px] px-6 lg:px-12">
          <div class="cta-glow relative overflow-hidden border border-white/10 p-8 sm:p-12 lg:p-14">
            <span class="corner corner-tl" aria-hidden="true"></span>
            <span class="corner corner-tr" aria-hidden="true"></span>
            <span class="corner corner-bl" aria-hidden="true"></span>
            <span class="corner corner-br" aria-hidden="true"></span>

            <div class="relative flex flex-col gap-8 lg:flex-row lg:items-center lg:justify-between">
              <div class="max-w-xl">
                <div class="flex items-center gap-4">
                  <span class="h-px w-8 bg-emerald-400/60" aria-hidden="true"></span>
                  <span class="font-syncopate text-[9px] uppercase tracking-[0.28em] text-emerald-400">Siap Dimulai</span>
                </div>
                <h2 class="section-title mt-5">Siap Antre<br><span class="text-chrome">Dengan Tenang?</span></h2>
                <p class="font-inter mt-5 text-sm leading-7 text-slate-400 sm:text-base">Minta nomor ke petugas, pindai QR, lalu pantau statusmu dari HP.</p>
              </div>
              <a href="/antrean" class="btn-tech shrink-0">
                Buka Halaman Antrean
                <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14"/><path d="m13 6 6 6-6 6"/></svg>
              </a>
            </div>
          </div>
        </div>
      </section>
    </main>

    <footer class="relative border-t border-white/10 bg-[#07080a] py-8">
      <div class="mx-auto flex max-w-[1400px] flex-col gap-5 px-6 text-[9px] uppercase tracking-[0.18em] text-white/30 sm:flex-row sm:items-center sm:justify-between lg:px-12">
        <span>&copy; 2026 Hutan Antrean · Hujan Malam di Hutan Hijau</span>
        <nav class="flex flex-wrap gap-x-6 gap-y-2" aria-label="Tautan footer">
          <a class="transition hover:text-white" href="/antrean">Halaman Antrean</a>
          <a class="transition hover:text-white" href="/petugas">Area Petugas</a>
          <a class="transition hover:text-white" href="#fitur">Fitur</a>
          <a class="transition hover:text-white" href="#cara">Cara Kerja</a>
        </nav>
      </div>
    </footer>
  </div>

  <div id="demo-modal" class="fixed inset-0 z-[60] hidden items-center justify-center p-4 sm:p-6" role="dialog" aria-modal="true" aria-labelledby="demo-title" aria-describedby="demo-desc">
    <div class="absolute inset-0 bg-black/80 backdrop-blur-md" data-demo-close></div>
    <div class="modal-shell relative w-full max-w-4xl border border-white/15 bg-[#07080a]">
      <span class="corner corner-tl" aria-hidden="true"></span>
      <span class="corner corner-tr" aria-hidden="true"></span>
      <span class="corner corner-bl" aria-hidden="true"></span>
      <span class="corner corner-br" aria-hidden="true"></span>

      <div class="flex items-center justify-between gap-4 border-b border-white/10 px-5 py-4">
        <div>
          <div class="font-syncopate text-[8px] uppercase tracking-[0.28em] text-emerald-400">System Demo</div>
          <h2 id="demo-title" class="mt-1 font-syncopate text-[11px] uppercase tracking-[0.16em] text-white">Hutan Antrean · Alur Antrean Digital</h2>
        </div>
        <button id="demo-close" type="button" class="grid h-10 w-10 shrink-0 place-items-center border border-white/20 text-white/70 transition hover:border-white/50 hover:text-white" aria-label="Tutup video demo">
          <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="m6 6 12 12"/><path d="M18 6 6 18"/></svg>
        </button>
      </div>

      <video id="demo-video" class="aspect-video w-full bg-black object-cover" controls muted loop playsinline preload="none">
        <source src="https://strvid.nyc3.cdn.digitaloceanspaces.com/motionsite/abstract-video.mp4" type="video/mp4">
        Browser Anda tidak mendukung pemutaran video.
      </video>

      <div id="demo-desc" class="border-t border-white/10 px-5 py-4 text-[9px] uppercase tracking-[0.18em] text-white/35 sm:text-[10px]">
        Petugas membuat nomor → pengunjung memindai QR → status diperbarui otomatis.
      </div>
    </div>
  </div>

  <script>
    (function () {
      var reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      var body = document.body;
      var drawer = document.getElementById('drawer');
      var drawerButton = document.getElementById('drawer-button');
      var modal = document.getElementById('demo-modal');
      var modalOpenButton = document.getElementById('demo-open');
      var modalCloseButton = document.getElementById('demo-close');
      var modalVideo = document.getElementById('demo-video');
      var bgVideo = document.getElementById('bg-video');

      if (bgVideo) {
        var bgPlay = bgVideo.play();
        if (bgPlay && bgPlay.catch) bgPlay.catch(function () {});
      }

      function syncScrollLock() {
        var drawerOpen = drawer && !drawer.classList.contains('hidden');
        var modalOpen = modal && !modal.classList.contains('hidden');
        body.style.overflow = (drawerOpen || modalOpen) ? 'hidden' : '';
      }

      function setDrawer(open) {
        if (!drawer || !drawerButton) return;
        drawer.classList.toggle('hidden', !open);
        drawerButton.setAttribute('aria-expanded', open ? 'true' : 'false');
        syncScrollLock();
        if (open) {
          var first = drawer.querySelector('button, a');
          if (first) first.focus();
        }
      }

      function setModal(open) {
        if (!modal) return;
        modal.classList.toggle('hidden', !open);
        modal.classList.toggle('flex', open);
        syncScrollLock();
        if (open) {
          if (modalVideo) {
            var modalPlay = modalVideo.play();
            if (modalPlay && modalPlay.catch) modalPlay.catch(function () {});
          }
          if (modalCloseButton) modalCloseButton.focus();
        } else if (modalVideo) {
          modalVideo.pause();
          try { modalVideo.currentTime = 0; } catch (err) {}
        }
      }

      if (drawerButton) {
        drawerButton.addEventListener('click', function () { setDrawer(true); });
      }
      if (drawer) {
        drawer.querySelectorAll('[data-close-drawer]').forEach(function (el) {
          el.addEventListener('click', function () { setDrawer(false); });
        });
      }

      if (modalOpenButton) {
        modalOpenButton.addEventListener('click', function () { setModal(true); });
      }
      if (modalCloseButton) {
        modalCloseButton.addEventListener('click', function () { setModal(false); });
      }
      if (modal) {
        modal.querySelectorAll('[data-demo-close]').forEach(function (el) {
          el.addEventListener('click', function () { setModal(false); });
        });
      }

      document.addEventListener('keydown', function (event) {
        if (event.key === 'Escape') {
          if (modal && !modal.classList.contains('hidden')) setModal(false);
          if (drawer && !drawer.classList.contains('hidden')) setDrawer(false);
        }
      });

      var counters = Array.prototype.slice.call(document.querySelectorAll('[data-count]'));
      var countersStarted = false;

      function renderCounter(el, value) {
        var decimals = parseInt(el.getAttribute('data-decimals') || '0', 10);
        var prefix = el.getAttribute('data-prefix') || '';
        var suffix = el.getAttribute('data-suffix') || '';
        el.textContent = prefix + value.toFixed(decimals) + suffix;
      }

      counters.forEach(function (el) { renderCounter(el, 0); });

      function startCounters() {
        if (countersStarted) return;
        countersStarted = true;
        counters.forEach(function (el) {
          var target = parseFloat(el.getAttribute('data-target') || '0');
          if (reduceMotion || isNaN(target)) {
            renderCounter(el, target || 0);
            return;
          }
          var duration = 1600;
          var startTime = null;
          function tick(now) {
            if (startTime === null) startTime = now;
            var progress = Math.min((now - startTime) / duration, 1);
            var eased = 1 - Math.pow(1 - progress, 3);
            renderCounter(el, target * eased);
            if (progress < 1) {
              window.requestAnimationFrame(tick);
            } else {
              renderCounter(el, target);
            }
          }
          window.requestAnimationFrame(tick);
        });
      }

      var metricBar = document.getElementById('metrik');
      if (metricBar && 'IntersectionObserver' in window) {
        var observer = new IntersectionObserver(function (entries) {
          entries.forEach(function (entry) {
            if (entry.isIntersecting) {
              startCounters();
              observer.disconnect();
            }
          });
        }, { threshold: 0.35 });
        observer.observe(metricBar);
      } else {
        startCounters();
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
