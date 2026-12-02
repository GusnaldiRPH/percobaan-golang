"use client";

import { useEffect, useRef } from "react";

interface Tetes {
  x: number;
  y: number;
  panjang: number;
  kecepatan: number;
  alpha: number;
}

/**
 * Animasi hujan ringan di latar. Hanya aktif bila pengguna tidak meminta
 * pengurangan gerak. Kanvas berada di belakang konten (z-0).
 */
export default function RainBackground() {
  const kanvasRef = useRef<HTMLCanvasElement | null>(null);

  useEffect(() => {
    const kurangiGerak = window.matchMedia(
      "(prefers-reduced-motion: reduce)",
    ).matches;
    const kanvas = kanvasRef.current;
    if (!kanvas || kurangiGerak) return;

    const ctx = kanvas.getContext("2d");
    if (!ctx) return;

    let lebar = 0;
    let tinggi = 0;
    let daftarTetes: Tetes[] = [];
    let raf = 0;

    const buatTetes = (acak: boolean): Tetes => ({
      x: Math.random() * lebar,
      y: acak ? Math.random() * tinggi : -40,
      panjang: 10 + Math.random() * 26,
      kecepatan: 2.5 + Math.random() * 5.5,
      alpha: 0.08 + Math.random() * 0.3,
    });

    const ukuran = () => {
      lebar = kanvas.width = window.innerWidth;
      tinggi = kanvas.height = window.innerHeight;
      const jumlah = Math.min(150, Math.floor(lebar * 0.075) + 34);
      daftarTetes = [];
      for (let i = 0; i < jumlah; i++) daftarTetes.push(buatTetes(true));
    };

    const gambar = () => {
      ctx.clearRect(0, 0, lebar, tinggi);
      ctx.lineWidth = 1.2;
      ctx.lineCap = "round";

      for (let i = 0; i < daftarTetes.length; i++) {
        const d = daftarTetes[i];
        ctx.strokeStyle = `rgba(167, 243, 208, ${d.alpha})`;
        ctx.beginPath();
        ctx.moveTo(d.x, d.y);
        ctx.lineTo(d.x - d.panjang * 0.16, d.y + d.panjang);
        ctx.stroke();

        d.y += d.kecepatan;
        d.x -= d.kecepatan * 0.16;
        if (d.y > tinggi || d.x < -40) daftarTetes[i] = buatTetes(false);
      }

      raf = window.requestAnimationFrame(gambar);
    };

    window.addEventListener("resize", ukuran);
    ukuran();
    gambar();

    return () => {
      window.cancelAnimationFrame(raf);
      window.removeEventListener("resize", ukuran);
    };
  }, []);

  return (
    <canvas
      ref={kanvasRef}
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0 h-full w-full"
    />
  );
}
