"use client";

import RainBackground from "@/components/RainBackground";
import { Button } from "@/components/ui/Button";
import { GlassCard } from "@/components/ui/GlassCard";
import { useStore } from "@/lib/store";

export default function Home() {
  const { state, siap } = useStore();

  const statistik = [
    { label: "Layanan", nilai: state.layanan.length },
    { label: "Loket", nilai: state.loket.length },
    { label: "Tiket demo", nilai: state.tiket.length },
  ];

  return (
    <main className="relative z-10 flex min-h-screen items-center justify-center px-4 py-12">
      <RainBackground />

      <GlassCard className="w-full max-w-xl p-8 text-center sm:p-10">
        <span className="inline-flex items-center gap-2 rounded-full border border-mint-pucat/25 bg-mint-pucat/10 px-4 py-1.5 text-[11px] uppercase tracking-[0.16em] text-mint-pucat">
          <i className="h-1.5 w-1.5 rounded-full bg-mint shadow-[0_0_10px_#6ee7b7]" />
          Tahap 1 · Fondasi
        </span>

        <h1 className="mt-5 text-3xl font-extrabold tracking-tight sm:text-4xl">
          Sistem Antrean <span className="text-mint">Online</span>
        </h1>

        <p className="mx-auto mt-3 max-w-md leading-relaxed text-mint-pucat">
          Tema hutan malam, komponen dasar, dan store data demo sudah siap.
          Halaman pengunjung dibuat pada tahap berikutnya.
        </p>

        <dl className="mt-7 grid grid-cols-3 gap-3">
          {statistik.map((item) => (
            <div
              key={item.label}
              className="rounded-2xl border border-mint-pucat/20 bg-hutan-950/40 px-3 py-4"
            >
              <dd className="nomor-glow text-2xl">{siap ? item.nilai : "—"}</dd>
              <dt className="mt-1 text-[11px] uppercase tracking-[0.12em] text-mint-pucat/80">
                {item.label}
              </dt>
            </div>
          ))}
        </dl>

        <div className="mt-7 flex justify-center">
          <Button variant="ghost" disabled>
            Halaman pengunjung menyusul di Tahap 2
          </Button>
        </div>

        <p className="mt-5 text-xs text-mint-pucat/60">
          Jalankan <code className="text-mint-pucat">npm run dev</code> lalu buka
          http://localhost:3000
        </p>
      </GlassCard>
    </main>
  );
}
