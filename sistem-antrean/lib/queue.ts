// Logika antrean murni (tanpa React/UI). Semua fungsi mengembalikan state baru.

export type Peran = "admin" | "petugas" | null;

export type StatusTiket =
  | "waiting"
  | "called"
  | "serving"
  | "done"
  | "skipped"
  | "cancelled";

export interface Layanan {
  id: string;
  kode: string;
  nama: string;
  aktif: boolean;
  /** Rata-rata durasi layanan dalam menit (angka mock untuk estimasi). */
  durasiRata: number;
}

export interface Loket {
  id: string;
  nama: string;
  aktif: boolean;
  /** Layanan yang bisa dilayani loket ini. */
  layananIds: string[];
}

export interface Tiket {
  id: string;
  nomor: string;
  kode: string;
  layananId: string;
  layananNama: string;
  /** Nomor urut mentah per layanan (dipakai untuk penomoran). */
  urutan: number;
  status: StatusTiket;
  dibuatPada: number;
  dipanggilPada?: number;
  mulaiLayanPada?: number;
  selesaiPada?: number;
  loketId?: string;
}

export interface QueueState {
  /** Kunci hari lokal (YYYY-MM-DD) untuk reset penomoran harian. */
  tanggal: string;
  layanan: Layanan[];
  loket: Loket[];
  tiket: Tiket[];
  peran: Peran;
  loketAktifId: string | null;
  suaraAktif: boolean;
}

export interface TampilanDisplay {
  sedang?: Tiket;
  berikutnya: Tiket[];
}

/** Tanggal lokal dalam format YYYY-MM-DD. */
export function tanggalHariIni(tanggal = new Date()): string {
  const tahun = tanggal.getFullYear();
  const bulan = String(tanggal.getMonth() + 1).padStart(2, "0");
  const hari = String(tanggal.getDate()).padStart(2, "0");
  return `${tahun}-${bulan}-${hari}`;
}

/** Format nomor antrean: <KODE>-<3 digit>, contoh A-012. */
export function formatNomor(kode: string, urutan: number): string {
  return `${kode}-${String(urutan).padStart(3, "0")}`;
}

/** Data contoh awal; dipakai saat pertama kali dibuka dan saat reset demo. */
export function seedState(): QueueState {
  const sekarang = Date.now();
  const menit = 60_000;

  const layanan: Layanan[] = [
    { id: "lyn-a", kode: "A", nama: "Pendaftaran", aktif: true, durasiRata: 5 },
    { id: "lyn-b", kode: "B", nama: "Poli Umum", aktif: true, durasiRata: 8 },
  ];

  const loket: Loket[] = [
    { id: "lkt-1", nama: "Loket 1", aktif: true, layananIds: ["lyn-a"] },
    { id: "lkt-2", nama: "Loket 2", aktif: true, layananIds: ["lyn-a", "lyn-b"] },
    { id: "lkt-3", nama: "Loket 3", aktif: true, layananIds: ["lyn-b"] },
  ];

  const tiket: Tiket[] = [
    {
      id: "tkt-a1",
      nomor: "A-001",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 1,
      status: "done",
      dibuatPada: sekarang - 45 * menit,
      dipanggilPada: sekarang - 42 * menit,
      mulaiLayanPada: sekarang - 40 * menit,
      selesaiPada: sekarang - 35 * menit,
      loketId: "lkt-1",
    },
    {
      id: "tkt-a2",
      nomor: "A-002",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 2,
      status: "done",
      dibuatPada: sekarang - 30 * menit,
      dipanggilPada: sekarang - 28 * menit,
      mulaiLayanPada: sekarang - 25 * menit,
      selesaiPada: sekarang - 20 * menit,
      loketId: "lkt-2",
    },
    {
      id: "tkt-a3",
      nomor: "A-003",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 3,
      status: "serving",
      dibuatPada: sekarang - 18 * menit,
      dipanggilPada: sekarang - 10 * menit,
      mulaiLayanPada: sekarang - 8 * menit,
      loketId: "lkt-1",
    },
    {
      id: "tkt-a4",
      nomor: "A-004",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 4,
      status: "called",
      dibuatPada: sekarang - 6 * menit,
      dipanggilPada: sekarang - 1 * menit,
      loketId: "lkt-2",
    },
    {
      id: "tkt-a5",
      nomor: "A-005",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 5,
      status: "waiting",
      dibuatPada: sekarang - 4 * menit,
    },
    {
      id: "tkt-a6",
      nomor: "A-006",
      kode: "A",
      layananId: "lyn-a",
      layananNama: "Pendaftaran",
      urutan: 6,
      status: "waiting",
      dibuatPada: sekarang - 2 * menit,
    },
    {
      id: "tkt-b1",
      nomor: "B-001",
      kode: "B",
      layananId: "lyn-b",
      layananNama: "Poli Umum",
      urutan: 1,
      status: "waiting",
      dibuatPada: sekarang - 7 * menit,
    },
    {
      id: "tkt-b2",
      nomor: "B-002",
      kode: "B",
      layananId: "lyn-b",
      layananNama: "Poli Umum",
      urutan: 2,
      status: "waiting",
      dibuatPada: sekarang - 3 * menit,
    },
  ];

  return {
    tanggal: tanggalHariIni(),
    layanan,
    loket,
    tiket,
    peran: null,
    loketAktifId: "lkt-1",
    suaraAktif: false,
  };
}

/** Nomor urut berikutnya untuk sebuah layanan (naik per layanan). */
export function urutanBerikutnya(tiket: Tiket[], layananId: string): number {
  let maks = 0;
  for (const t of tiket) {
    if (t.layananId === layananId && t.urutan > maks) maks = t.urutan;
  }
  return maks + 1;
}

/** Jumlah antrean yang masih menunggu di depan tiket tertentu. */
export function jumlahDiDepan(tiket: Tiket, semua: Tiket[]): number {
  return semua.filter(
    (t) =>
      t.layananId === tiket.layananId &&
      t.status === "waiting" &&
      t.urutan < tiket.urutan,
  ).length;
}

/** Estimasi tunggu = jumlah antrean di depan x rata-rata durasi layanan. */
export function estimasiTunggu(
  tiket: Tiket,
  semua: Tiket[],
  layanan: Layanan,
): number {
  return jumlahDiDepan(tiket, semua) * layanan.durasiRata;
}

/** Posisi tiket di antrean (1 = paling depan). 0 bila tidak menunggu. */
export function posisiAntrean(tiket: Tiket, semua: Tiket[]): number {
  if (tiket.status !== "waiting") return 0;
  return semua.filter(
    (t) =>
      t.layananId === tiket.layananId &&
      t.status === "waiting" &&
      t.urutan <= tiket.urutan,
  ).length;
}

/** Ambil tiket baru untuk layanan tertentu. */
export function ambilTiket(
  state: QueueState,
  layananId: string,
  sekarang = Date.now(),
): QueueState {
  const layanan = state.layanan.find((l) => l.id === layananId && l.aktif);
  if (!layanan) return state;

  const urutan = urutanBerikutnya(state.tiket, layananId);
  const tiket: Tiket = {
    id: `tkt-${sekarang}-${Math.random().toString(36).slice(2, 7)}`,
    nomor: formatNomor(layanan.kode, urutan),
    kode: layanan.kode,
    layananId,
    layananNama: layanan.nama,
    urutan,
    status: "waiting",
    dibuatPada: sekarang,
  };

  return { ...state, tiket: [...state.tiket, tiket] };
}

/** Pengunjung membatalkan tiketnya sendiri (selama belum selesai). */
export function batalkanTiket(state: QueueState, tiketId: string): QueueState {
  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === tiketId && (t.status === "waiting" || t.status === "called")
        ? { ...t, status: "cancelled" }
        : t,
    ),
  };
}

/** Tiket yang sedang aktif (dipanggil/dilayani) di sebuah loket. */
export function tiketAktifLoket(
  state: QueueState,
  loketId: string,
): Tiket | undefined {
  const milikLoket = state.tiket.filter(
    (t) =>
      t.loketId === loketId &&
      (t.status === "serving" || t.status === "called"),
  );
  // Pilih yang paling baru dipanggil.
  milikLoket.sort((a, b) => (b.dipanggilPada ?? 0) - (a.dipanggilPada ?? 0));
  return milikLoket[0];
}

/** Panggil tiket berikutnya untuk layanan yang dilayani loket. */
export function panggilBerikutnya(
  state: QueueState,
  loketId: string,
  sekarang = Date.now(),
): QueueState {
  const loket = state.loket.find((l) => l.id === loketId && l.aktif);
  if (!loket) return state;

  // Jangan panggil baru jika loket masih punya tiket aktif.
  if (tiketAktifLoket(state, loketId)) return state;

  const berikut = [...state.tiket]
    .filter(
      (t) =>
        t.status === "waiting" && loket.layananIds.includes(t.layananId),
    )
    .sort(
      (a, b) => a.urutan - b.urutan || a.dibuatPada - b.dibuatPada,
    )[0];

  if (!berikut) return state;

  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === berikut.id
        ? { ...t, status: "called", loketId, dipanggilPada: sekarang }
        : t,
    ),
  };
}

/** Panggil ulang tiket aktif di loket (memperbarui waktu panggil). */
export function panggilUlang(
  state: QueueState,
  loketId: string,
  sekarang = Date.now(),
): QueueState {
  const aktif = tiketAktifLoket(state, loketId);
  if (!aktif) return state;

  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === aktif.id ? { ...t, dipanggilPada: sekarang } : t,
    ),
  };
}

/** Lewati tiket aktif di loket. */
export function lewatiTiket(state: QueueState, loketId: string): QueueState {
  const aktif = tiketAktifLoket(state, loketId);
  if (!aktif) return state;

  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === aktif.id ? { ...t, status: "skipped" } : t,
    ),
  };
}

/** Mulai melayani tiket yang sudah dipanggil. */
export function mulaiLayani(
  state: QueueState,
  loketId: string,
  sekarang = Date.now(),
): QueueState {
  const aktif = tiketAktifLoket(state, loketId);
  if (!aktif || aktif.status !== "called") return state;

  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === aktif.id
        ? { ...t, status: "serving", mulaiLayanPada: sekarang }
        : t,
    ),
  };
}

/** Selesaikan tiket yang sedang dilayani. */
export function selesaikanTiket(
  state: QueueState,
  loketId: string,
  sekarang = Date.now(),
): QueueState {
  const aktif = tiketAktifLoket(state, loketId);
  if (!aktif || aktif.status !== "serving") return state;

  return {
    ...state,
    tiket: state.tiket.map((t) =>
      t.id === aktif.id
        ? { ...t, status: "done", selesaiPada: sekarang }
        : t,
    ),
  };
}

/** Nomor yang ditampilkan di layar display beserta 5 antrean berikutnya. */
export function tiketTampilDisplay(state: QueueState): TampilanDisplay {
  const dipanggil = state.tiket
    .filter((t) => t.status === "called" || t.status === "serving")
    .sort((a, b) => (b.dipanggilPada ?? 0) - (a.dipanggilPada ?? 0));

  const berikutnya = state.tiket
    .filter((t) => t.status === "waiting")
    .sort(
      (a, b) =>
        a.dibuatPada - b.dibuatPada || a.urutan - b.urutan,
    )
    .slice(0, 5);

  return { sedang: dipanggil[0], berikutnya };
}

/** Nama loket berdasarkan id (fallback kosong). */
export function namaLoket(state: QueueState, loketId?: string): string {
  if (!loketId) return "";
  return state.loket.find((l) => l.id === loketId)?.nama ?? "";
}

/**
 * Reset penomoran saat berganti hari: kosongkan tiket dan simpan tanggal baru.
 * Dipanggil saat memuat data dari localStorage.
 */
export function normalisasiHari(
  state: QueueState,
  sekarang = new Date(),
): QueueState {
  const hari = tanggalHariIni(sekarang);
  if (state.tanggal === hari) return state;
  return { ...state, tanggal: hari, tiket: [] };
}
