/** @type {import('next').NextConfig} */
const nextConfig = {
  // Proyek ini berada di subfolder repo Go; kunci root Turbopack ke sini
  // agar tidak salah mendeteksi package-lock di folder induk.
  turbopack: {
    root: import.meta.dirname,
  },
};

export default nextConfig;
