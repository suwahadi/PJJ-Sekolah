# Panduan Operasional PJJ Sekolah

Panduan ini untuk petugas IT sekolah yang memasang dan merawat PJJ Sekolah di satu VPS. Semua perintah dijalankan sebagai `root` dari folder repositori, misalnya `/opt/pjj-sekolah`.

## 1. Kebutuhan server

| Kebutuhan | Rekomendasi |
| --- | --- |
| Sistem operasi | Debian 13 (trixie), instalasi bersih |
| CPU dan RAM | 4 vCPU, 8 GB RAM |
| Disk | SSD/NVMe 100 GB |
| Jaringan | IPv4 publik statis, port 22, 80, dan 443 terbuka |
| Lokasi | Data center di Indonesia agar akses siswa cepat |

IPv6 tidak wajib. Semua layanan internal berjalan di IPv4.

## 2. Instalasi pertama

```sh
git clone <alamat-repositori> /opt/pjj-sekolah
/opt/pjj-sekolah/deploy/scripts/install.sh
```

Installer akan menanyakan IP publik atau domain server, lalu:

1. Memasang Docker, firewall (hanya port 22, 80, 443), pembaruan keamanan otomatis, dan swap 2 GB.
2. Mematikan login SSH dengan password bila sudah ada SSH key, agar server tidak terkunci.
3. Membuat `deploy/.env` berisi rahasia acak. File ini hanya bisa dibaca `root`.
4. Membangun image, menyiapkan penyimpanan file (Garage), menjalankan migrasi database, dan menyalakan semua layanan.
5. Membuat akun `admin` dan menampilkan password awalnya. Password ini wajib diganti saat login pertama.
6. Menampilkan `APP_MASTER_KEY` satu kali.

> **Simpan `APP_MASTER_KEY` di luar server** (password manager atau kertas di brankas). Tanpa kunci ini, file backup dan rahasia di pengaturan tidak bisa dibuka, termasuk saat pindah server.

Setelah selesai, buka `https://<IP-atau-domain>` dan masuk sebagai `admin`. Lanjutkan pengaturan sekolah, tahun ajaran, kelas, dan akun melalui menu admin.

## 3. Perawatan rutin

| Kapan | Apa yang dilakukan |
| --- | --- |
| Setiap minggu | Buka **Backup & Sistem**, unduh backup terbaru, simpan di luar server (laptop sekolah dan penyimpanan cadangan). |
| Setiap minggu | Periksa kartu status: sisa disk, masa berlaku sertifikat, dan status backup terakhir. |
| Setiap bulan | Lihat **Log Audit** untuk perubahan nilai, presensi, akun, dan pengaturan yang tidak wajar. |
| Sebelum semester baru | Jalankan update aplikasi (bagian 4) di luar jam sekolah. |

Beranda admin menampilkan peringatan bila backup gagal, backup belum diunduh melebihi batas hari di pengaturan, folder backup bermasalah, atau sertifikat hampir habis.

Backup hanya tersimpan di disk server yang sama. Bila server rusak, satu-satunya salinan yang selamat adalah backup yang sudah Anda unduh.

File di server bersifat bertahap: setiap arsip hanya berisi database dan daftar file, sedangkan isi file disimpan sekali di `BACKUP_HOST_DIR/objects`. Jangan menyalin arsip `.pjjbak` langsung dari folder itu untuk salinan luar server. Selalu unduh lewat panel, karena hasil unduhan adalah arsip lengkap berisi database dan semua file.

## 4. Update aplikasi

```sh
/opt/pjj-sekolah/deploy/scripts/update.sh
```

Jalankan di luar jam sekolah, karena build image memakai banyak CPU. Script ini:

1. **Menolak berjalan** bila masih ada siswa yang sedang mengerjakan ujian. Tunggu ujian selesai, atau minta guru menuntaskannya, lalu jalankan lagi.
2. Mengambil kode terbaru (`git pull`), membangun image baru, dan menjalankan migrasi database.
3. Menyalakan versi baru dan menunggu semua layanan sehat (maksimal 3 menit).
4. **Kembali otomatis** ke versi sebelumnya bila versi baru gagal sehat. Pesan `Health check failed; rolling back to <versi>` berarti situs tetap berjalan dengan versi lama. Laporkan kejadian ini ke pengembang beserta log (bagian 7).

Tiga image terakhir disimpan untuk rollback. Versi yang sedang aktif tercatat di `APP_IMAGE_TAG` dalam `deploy/.env` dan terlihat di kartu status admin.

Untuk update besar, aktifkan mode pemeliharaan dari pengaturan sebelum menjalankan `update.sh`, lalu matikan setelah selesai.

## 5. Memulihkan backup

Pemulihan **mengganti seluruh data** dengan isi backup. Data yang dibuat setelah backup itu akan hilang.

### Dari panel admin

Buka **Backup & Sistem**, pilih backup, klik **Pulihkan**, lalu masukkan password admin. Pemulihan ditolak bila ada ujian yang sedang berlangsung.

### Dari server

Dipakai bila panel tidak bisa dibuka. File backup harus berada di folder `BACKUP_HOST_DIR` (default `/var/backups/pjj`).

```sh
/opt/pjj-sekolah/deploy/scripts/restore.sh pjj-backup-20261205-122434-xxxx.pjjbak
```

Ketik `restore` untuk konfirmasi. Script menghentikan aplikasi, memulihkan database dan file, lalu menyalakan aplikasi kembali. Bila pemulihan gagal, aplikasi tetap dinyalakan kembali dengan data yang ada.

Setelah pemulihan, semua pengguna perlu login ulang.

## 6. Pindah ke server baru

1. Unduh backup terbaru dari server lama lewat panel (bukan salin dari folder backup).
2. Pasang server baru sesuai bagian 2.
3. Ganti `APP_MASTER_KEY` di `deploy/.env` server baru dengan kunci dari server lama, lalu jalankan `docker compose --project-directory deploy -f deploy/compose.yaml up -d`.
4. Salin file backup ke `/var/backups/pjj/` di server baru, ubah pemiliknya dengan `chown 10001:10001 <file>`, lalu pulihkan dengan `restore.sh` (bagian 5).
5. Arahkan pengguna ke alamat baru. Mereka perlu login ulang dan memasang ulang aplikasi di HP.

## 7. Pemecahan masalah

Semua perintah di bawah dijalankan dari `/opt/pjj-sekolah`. Singkatan yang dipakai:

```sh
alias pjj-compose='docker compose --project-directory deploy -f deploy/compose.yaml'
```

| Gejala | Langkah |
| --- | --- |
| Situs tidak bisa dibuka | `pjj-compose ps` untuk melihat layanan yang mati, lalu `pjj-compose up -d`. |
| Ingin melihat log | `pjj-compose logs --tail=200 api worker caddy` |
| Update gagal dan sudah rollback | Kirim keluaran `update.sh` dan log `api` ke pengembang. Situs tetap memakai versi lama. |
| Peringatan sertifikat hampir habis | Pastikan port 80 dan 443 terbuka dari internet, lalu `pjj-compose restart caddy`. |
| Disk hampir penuh | Kurangi jumlah backup yang disimpan di pengaturan, lalu hapus image lama dengan `docker image prune`. |
| Backup gagal | Periksa folder `BACKUP_HOST_DIR` ada dan dimiliki UID `10001`, lalu jalankan **Backup sekarang** dari panel. |
| Lupa password admin | Coba **Lupa password** di halaman login bila akun admin punya email. Bila tidak, buat admin baru dengan `pjj-compose run --rm api admin create --username admin2 --name "Admin Cadangan"` dan masuk memakai password awal yang ditampilkan. |

Jangan pernah membagikan isi `deploy/.env` atau `APP_MASTER_KEY` lewat chat atau email.

## 8. Uji beban

Uji beban memastikan server sanggup melayani 2.000 siswa yang memulai kuis dalam 60 detik. Skenario k6 ada di `deploy/loadtest` dan dijalankan dengan `make loadtest` memakai image `grafana/k6:2.4.0`.

1. Jalankan uji di luar jam sekolah, terhadap server yang sudah selesai dipasang. Data uji (kelas, mapel `Uji Beban <RUN>`, guru, dan siswa dengan NISN mulai `NISN_BASE`) ikut tersimpan, jadi pakai server percobaan atau pulihkan backup sesudahnya.
2. Jalankan k6 dari komputer lain, bukan dari VPS. Bila k6 berbagi CPU dengan server, angka p99 ikut naik karena k6 sendiri kehabisan CPU.
3. Siapkan data sekali dengan admin yang masih memakai password awal atau sudah memakai `ADMIN_NEW_PASSWORD`:

   ```sh
   make loadtest SCENARIO=seed BASE_URL=https://pjj.sekolah.sch.id RUN=lt STUDENTS=2000 \
     ADMIN_USERNAME=admin ADMIN_PASSWORD='<password awal>' ADMIN_NEW_PASSWORD='<password baru>'
   ```

4. Jalankan tiap skenario dengan `BASE_URL`, `RUN`, dan `STUDENTS` yang sama:

   | Skenario | Perintah | Yang diuji |
   | --- | --- | --- |
   | Kuis | `make loadtest SCENARIO=quiz ...` | 2.000 siswa login dan memulai kuis dalam 60 detik, lalu menyimpan 20 jawaban dan mengumpulkan. |
   | Login | `make loadtest SCENARIO=login ...` | 2.000 login dalam 60 detik. |
   | Unggah tugas | `make loadtest SCENARIO=upload ...` | 2.000 file PDF 1 MB dalam 120 detik. |

5. Uji dinyatakan lulus bila k6 selesai tanpa pesan `thresholds ... have been crossed`. Batasnya: p95 simpan jawaban di bawah 500 ms, p95 mulai kuis paling lama 2 detik, dan kesalahan di bawah 1%.

Jalankan skenario kuis dan unggah sekali per `RUN`, karena setiap siswa hanya punya satu kesempatan mengerjakan kuis. Untuk mengulang, siapkan data baru dengan `RUN` dan `NISN_BASE` yang berbeda. Server dengan sertifikat internal membutuhkan `INSECURE_TLS=1`.
