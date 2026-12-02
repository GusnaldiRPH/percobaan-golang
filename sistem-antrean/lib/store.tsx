"use client";

import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import * as Q from "./queue";
import type { Peran, QueueState } from "./queue";

const KUNCI_PENYIMPANAN = "antrean-demo-v1";
const NAMA_KANAL = "antrean-demo-sync";

interface StoreKonteks {
  state: QueueState;
  /** false sampai data localStorage selesai dimuat (hindari flicker). */
  siap: boolean;
  ambil: (layananId: string) => void;
  batalkan: (tiketId: string) => void;
  panggilBerikutnya: (loketId: string) => void;
  panggilUlang: (loketId: string) => void;
  lewati: (loketId: string) => void;
  mulaiLayani: (loketId: string) => void;
  selesaikan: (loketId: string) => void;
  masuk: (peran: Peran) => void;
  keluar: () => void;
  setLoketAktif: (loketId: string) => void;
  setSuaraAktif: (aktif: boolean) => void;
  resetDemo: () => void;
}

const Konteks = createContext<StoreKonteks | null>(null);

/** Muat state dari localStorage, lengkapi dengan seed, dan tangani ganti hari. */
function muatAwal(): { state: QueueState; teks: string } {
  const seed = Q.seedState();
  try {
    const mentah = window.localStorage.getItem(KUNCI_PENYIMPANAN);
    if (!mentah) {
      const teks = JSON.stringify(seed);
      window.localStorage.setItem(KUNCI_PENYIMPANAN, teks);
      return { state: seed, teks };
    }

    const data = JSON.parse(mentah) as Partial<QueueState>;
    const gabungan: QueueState = {
      ...seed,
      ...data,
      peran: data.peran ?? null,
      loketAktifId: data.loketAktifId ?? seed.loketAktifId,
    };
    const state = Q.normalisasiHari(gabungan);
    const teks = JSON.stringify(state);
    window.localStorage.setItem(KUNCI_PENYIMPANAN, teks);
    return { state, teks };
  } catch {
    const teks = JSON.stringify(seed);
    return { state: seed, teks };
  }
}

export function StoreProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<QueueState>(() => Q.seedState());
  const [siap, setSiap] = useState(false);

  const terakhirRef = useRef("");
  const kanalRef = useRef<BroadcastChannel | null>(null);

  // Muat sekali saat mount.
  useEffect(() => {
    const { state: awal, teks } = muatAwal();
    terakhirRef.current = teks;
    setState(awal);
    setSiap(true);
  }, []);

  // Siaran antar-tab (BroadcastChannel).
  useEffect(() => {
    if (typeof BroadcastChannel === "undefined") return;

    const kanal = new BroadcastChannel(NAMA_KANAL);
    kanalRef.current = kanal;
    kanal.onmessage = (peristiwa: MessageEvent<string>) => {
      try {
        const data = JSON.parse(peristiwa.data) as QueueState;
        const normal = Q.normalisasiHari(data);
        terakhirRef.current = JSON.stringify(normal);
        setState(normal);
      } catch {
        // Abaikan pesan yang tidak valid.
      }
    };

    return () => {
      kanal.close();
      kanalRef.current = null;
    };
  }, []);

  // Cadangan sinkronisasi lewat event storage.
  useEffect(() => {
    const saatPenyimpanan = (peristiwa: StorageEvent) => {
      if (peristiwa.key !== KUNCI_PENYIMPANAN || !peristiwa.newValue) return;
      try {
        const data = JSON.parse(peristiwa.newValue) as QueueState;
        const normal = Q.normalisasiHari(data);
        terakhirRef.current = JSON.stringify(normal);
        setState(normal);
      } catch {
        // Abaikan data rusak.
      }
    };

    window.addEventListener("storage", saatPenyimpanan);
    return () => window.removeEventListener("storage", saatPenyimpanan);
  }, []);

  // Simpan & siarkan perubahan. Lewati bila state berasal dari tab lain agar
  // tidak terjadi pantulan siaran berulang.
  useEffect(() => {
    if (!siap) return;

    const teks = JSON.stringify(state);
    if (teks === terakhirRef.current) return;

    terakhirRef.current = teks;
    try {
      window.localStorage.setItem(KUNCI_PENYIMPANAN, teks);
    } catch {
      // Penyimpanan bisa penuh/diblokir; prototipe tetap berjalan.
    }
    kanalRef.current?.postMessage(teks);
  }, [state, siap]);

  const nilai = useMemo<StoreKonteks>(
    () => ({
      state,
      siap,
      ambil: (layananId) => setState((s) => Q.ambilTiket(s, layananId)),
      batalkan: (tiketId) => setState((s) => Q.batalkanTiket(s, tiketId)),
      panggilBerikutnya: (loketId) =>
        setState((s) => Q.panggilBerikutnya(s, loketId)),
      panggilUlang: (loketId) =>
        setState((s) => Q.panggilUlang(s, loketId)),
      lewati: (loketId) => setState((s) => Q.lewatiTiket(s, loketId)),
      mulaiLayani: (loketId) => setState((s) => Q.mulaiLayani(s, loketId)),
      selesaikan: (loketId) => setState((s) => Q.selesaikanTiket(s, loketId)),
      masuk: (peran) => setState((s) => ({ ...s, peran })),
      keluar: () => setState((s) => ({ ...s, peran: null })),
      setLoketAktif: (loketId) =>
        setState((s) => ({ ...s, loketAktifId: loketId })),
      setSuaraAktif: (aktif) =>
        setState((s) => ({ ...s, suaraAktif: aktif })),
      resetDemo: () =>
        setState((s) => ({
          ...Q.seedState(),
          // Peran & preferensi suara bukan data demo, jadi dipertahankan.
          peran: s.peran,
          suaraAktif: s.suaraAktif,
        })),
    }),
    [state, siap],
  );

  return <Konteks.Provider value={nilai}>{children}</Konteks.Provider>;
}

export function useStore(): StoreKonteks {
  const nilai = useContext(Konteks);
  if (!nilai) {
    throw new Error("useStore harus dipakai di dalam StoreProvider.");
  }
  return nilai;
}
