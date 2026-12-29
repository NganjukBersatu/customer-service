# Web Customer Service

Tampilan aplikasi: panel CS, halaman Bantuan klien, dan halaman status.
Dibuat dengan Vue 3, TypeScript, dan Vite.

## Menjalankan

Server backend harus sudah jalan di port 8080 (lihat README utama).

```
pnpm install
pnpm dev
```

Buka http://localhost:5180

## Cek sebelum commit

```
pnpm build
```

## Isi folder `src`

| Folder | Isi |
|---|---|
| `pages`, `views` | Halaman |
| `components` | Bagian tampilan yang dipakai ulang |
| `domains` | Logika dan panggilan server per fitur |
| `router` | Daftar alamat halaman |
| `lib` | Fungsi umum |
| `assets` | CSS |