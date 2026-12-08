# PRD PJJ Sekolah

Dec 4, 2026 · @Ambon

## 1. Ringkasan produk

PJJ Sekolah adalah LMS pembelajaran jarak jauh untuk satu sekolah (SD, SMP, SMA, atau SMK) dengan 500–2.000 siswa aktif. Prioritasnya: ringan di HP murah, sulit dicurangi, dan mudah dipakai siswa serta orang tua yang awam teknologi. Backend ditulis dalam Go, frontend dalam React, dan semuanya dijalankan dengan Docker di satu VPS Debian 13.

**Masalah yang diselesaikan**

- Guru perlu satu tempat untuk materi, presensi daring, tugas, kuis, dan rekap nilai.
- Siswa memakai HP Android kelas bawah dengan kuota terbatas dan sinyal yang tidak stabil.
- Kuis dan tugas daring rawan dicontek, dikerjakan joki, atau dimanipulasi lewat browser.
- Pengaturan sekolah berubah tiap semester, jadi tidak boleh bergantung pada developer.

**Target terukur**

| Area | Target |
| --- | --- |
| Bundle awal halaman siswa | ≤ 150 KB (gzip) |
| Halaman siswa siap dipakai di 4G lambat | ≤ 3 detik |
| Latensi API p95 (di luar upload) | ≤ 200 ms |
| Kuis serentak | 2.000 siswa tanpa error di VPS 4 vCPU / 8 GB |
| Jawaban kuis hilang saat sinyal putus | 0 (autosave + antrean lokal) |
| Kunci jawaban terkirim ke klien sebelum kuis dikumpulkan | 0 |
| Nilai yang di-hardcode | 0, semua dari pengaturan web |

**Prinsip produk**

1. Mobile-first: setiap layar dirancang untuk lebar 360 px terlebih dulu.
2. Server sebagai sumber kebenaran: waktu, skor, dan status ujian selalu ditentukan server.
3. Sederhana untuk awam: satu aksi utama per layar, bahasa Indonesia sehari-hari, tanpa istilah teknis.
4. Dapat dikonfigurasi: semua aturan sekolah diatur dari halaman Pengaturan.
5. Hemat kuota: gambar dikompres, aset di-cache, dan tidak ada library berat.

## 2. Pengguna dan peran

Aplikasi memakai empat peran. Wali kelas tidak berdiri sendiri: ia adalah guru dengan tambahan akses ke satu kelas. Orang tua tidak punya akun; mereka memantau anak lewat akun siswa.

| Peran | Kode (`role`) | Login | Siapa |
| --- | --- | --- | --- |
| Admin sekolah | `admin` | Username + password | Operator atau tim IT sekolah |
| Guru | `teacher` | NIP (atau NUPTK/kode guru bila tak punya NIP) + password | Pengampu mapel |
| Wali kelas | `teacher` + `homeroom_class_id` | Sama dengan guru | Guru yang ditugaskan memegang satu kelas |
| Siswa | `student` | NISN + password | Siswa; dipakai juga oleh orang tua untuk memantau |

**Matriks hak akses**

| Kemampuan | Admin | Guru | Wali kelas | Siswa |
| --- | --- | --- | --- | --- |
| Pengaturan sistem, backup, branding | Ya | — | — | — |
| Data master: kelas, mapel, guru, siswa, tahun ajaran | Ya | — | — | — |
| Pembagian mengajar & jadwal | Ya | Lihat | Lihat | Lihat |
| Materi, tugas, kuis, presensi di ruang belajar | Lihat semua | Ruang sendiri | Ruang sendiri | Ruang yang diikuti |
| Bank soal | Lihat semua | Mapel sendiri | Mapel sendiri | — |
| Menilai tugas & esai | — | Ruang sendiri | Ruang sendiri | — |
| Buka kunci ujian siswa | Ya | Kuis sendiri | Kuis sendiri | — |
| Rekap presensi & leger nilai | Semua kelas | Ruang sendiri | Kelas perwalian | Milik sendiri |
| Daftar siswa berisiko | Semua kelas | — | Kelas perwalian | — |
| Reset password siswa | Ya | — | Kelas perwalian | — |
| Cetak kartu login | Ya | — | Kelas perwalian | — |
| Pengumuman | Semua sasaran | Ruang sendiri | Kelas perwalian | Baca |
| Diskusi ruang belajar | Moderasi | Ruang sendiri | Ruang sendiri | Ruang yang diikuti |
| Audit log | Ya | — | — | — |

**Kebutuhan khusus pengguna awam**

- Beranda siswa punya kartu "Ringkasan untuk Orang Tua": kehadiran minggu ini, tugas yang belum dikumpulkan, dan nilai terbaru, ditulis dengan kalimat sederhana.
- Login pertama wajib ganti password, dengan panduan singkat bergambar.
- Pesan error ditulis dalam bahasa sehari-hari dan selalu disertai langkah berikutnya, misalnya "Sinyal terputus. Jawaban Anda aman dan akan dikirim otomatis."
- Jumlah perangkat yang boleh login bersamaan diatur per peran di pengaturan web. Kalau melebihi batas, sesi terlama otomatis keluar.

## 3. Ruang lingkup

Versi 1.0 mencakup seluruh fitur aplikasi referensi ditambah bank soal, PWA hemat kuota, dan perlindungan anti-kecurangan. Fitur yang tidak disebut di bawah tidak termasuk dalam rilis ini.

**Termasuk (v1.0)**

- Satu instalasi untuk satu sekolah. Jenjang SD/SMP/SMA/SMK dipilih di pengaturan.
- Peran admin, guru, wali kelas, dan siswa.
- Ruang belajar per mapel per kelas, berisi tab Materi, Tugas, Kuis, Presensi, Nilai, Diskusi, dan Anggota.
- Kuis pilihan ganda dan esai, dengan gambar/audio serta rumus KaTeX.
- Bank soal per mapel dan paket soal acak.
- Presensi daring dengan tombol "Saya hadir".
- Jadwal mingguan dengan tombol "Gabung kelas" ke Google Meet/Zoom.
- Notifikasi di aplikasi, web push (PWA), dan email lewat SMTP atau Brevo API.
- Impor data dari template Excel/CSV, ekspor ke .xlsx dan PDF.
- Audit log, daftar siswa berisiko, cetak kartu login, dan log aktivitas ujian.
- Branding yang bisa diganti total: nama aplikasi, logo, warna, kop, dan ikon PWA.
- Backup otomatis harian/mingguan ke disk lokal VPS, plus unduh dan pulihkan dari panel admin.
- Akses lewat IP VPS dengan sertifikat HTTPS untuk IP, siap dipindah ke domain.

**Tidak termasuk (v1.0)**

- Multi-sekolah/SaaS dan peran super admin.
- Akun orang tua, akun kepala sekolah, dan peran operator/TU.
- Login OTP WhatsApp, Google/belajar.id, dan kartu QR.
- Notifikasi WhatsApp.
- Soal PG kompleks, benar-salah, isian singkat, dan menjodohkan.
- Teks Arab (RTL).
- Remedial otomatis.
- Token ujian dan pembatasan IP jaringan sekolah.
- Cek kemiripan teks esai.
- Pengaman presensi: kode dari guru dan selfie.
- Scan antivirus (ClamAV).
- Backup ke S3 eksternal atau Google Drive.
- Server video atau live streaming sendiri.
- Aplikasi native Android/iOS dan Safe Exam Browser.
- Sinkronisasi Dapodik dan e-Rapor.
- Desain visual final. Desain dibahas di fase akhir, setelah API selesai.

## 4. Kebutuhan fungsional

Kebutuhan dikelompokkan per modul backend. Setiap butir punya ID supaya bisa dirujuk di issue, test, dan commit.

### 4.1 Autentikasi dan sesi (`auth`)

- **FR-AUTH-01** Siswa login dengan NISN + password, guru dengan NIP/kode guru, admin dengan username.
- **FR-AUTH-02** Login pertama dan login setelah reset wajib mengganti password. Aturan password diambil dari pengaturan.
- **FR-AUTH-03** Batas perangkat aktif diatur per peran (0 = tanpa batas). Login baru mengeluarkan sesi terlama.
- **FR-AUTH-04** Rate limit login per akun dan per IP. Akun dikunci sementara setelah N kali gagal (N dan durasinya dari pengaturan).
- **FR-AUTH-05** Sesi memakai token opak dalam cookie HttpOnly, Secure, SameSite=Strict, dengan batas idle dan batas absolut dari pengaturan. Token dirotasi setelah login dan ganti password.
- **FR-AUTH-06** Pengguna bisa melihat dan mengakhiri sesi aktifnya. Admin bisa memaksa logout siapa saja.
- **FR-AUTH-07** Reset password lewat email (bila email diisi) atau oleh admin/wali kelas.

### 4.2 Data akademik (`academic`)

- **FR-ACA-01** CRUD tahun ajaran dan semester. Hanya satu semester yang aktif pada satu waktu.
- **FR-ACA-02** CRUD kelas. Pilihan tingkat mengikuti jenjang (SD 1–6, SMP 7–9, SMA/SMK 10–12), dan jurusan hanya muncul untuk SMA/SMK.
- **FR-ACA-03** CRUD mapel, guru, dan siswa, termasuk menonaktifkan akun dan memindahkan siswa antarkelas. Data guru dan siswa mencakup jenis kelamin (laki-laki/perempuan) yang wajib diisi saat akun dibuat, diedit, atau diimpor; akun lama tanpa data ini harus dilengkapi saat diedit. Nomor telepon opsional; bila diisi hanya angka tanpa spasi, tanda hubung, atau tanda +, diawali 0 atau 62, 10–15 digit.
- **FR-ACA-04** Impor guru dan siswa dari template .xlsx/.csv: pratinjau, validasi per baris, laporan baris error, lalu konfirmasi. Proses impor tidak boleh menyimpan data setengah jadi. Daftar guru dan siswa bisa diekspor ke .xlsx/.csv mengikuti filter aktif, dengan susunan kolom yang sama dengan template impor (termasuk jenis kelamin dan nomor telepon).
- **FR-ACA-05** Pembagian mengajar: mapel × kelas × guru menghasilkan satu ruang belajar. Penetapan wali kelas per kelas.
- **FR-ACA-06** Salin pembagian mengajar ke semester baru, dengan opsi naik kelas massal.

### 4.3 Ruang belajar dan materi (`classroom`, `material`)

- **FR-CLS-01** Ruang belajar punya tab Materi, Tugas, Kuis, Presensi, Nilai, Diskusi, dan Anggota.
- **FR-MAT-01** Materi disusun per pertemuan dan berisi teks kaya (dengan KaTeX), video YouTube ter-embed, dan lampiran PDF/Word/PowerPoint/Excel/gambar/audio.
- **FR-MAT-02** Pertemuan bisa disimpan sebagai draf atau dijadwalkan terbit pada tanggal dan jam tertentu.
- **FR-MAT-03** Siswa ditandai "sudah membuka materi". Data ini dipakai untuk pantauan keaktifan.
- **FR-MAT-04** Lampiran dibuka lewat URL bertanda tangan yang berumur pendek dan hanya untuk anggota ruang belajar.

### 4.4 Jadwal (`schedule`)

- **FR-SCH-01** Jadwal mingguan per ruang belajar: hari, jam mulai/selesai, dan link Meet/Zoom.
- **FR-SCH-02** Sistem menolak jadwal yang bentrok untuk guru yang sama atau kelas yang sama.
- **FR-SCH-03** Beranda siswa dan guru menampilkan jadwal hari ini dengan tombol "Gabung kelas" yang aktif mulai X menit sebelum jam mulai (X dari pengaturan).

### 4.5 Presensi daring (`attendance`)

- **FR-ATT-01** Guru membuka presensi per pertemuan dengan jam buka dan jam tutup.
- **FR-ATT-02** Selama sesi terbuka, siswa menekan "Saya hadir". Waktu yang dicatat adalah waktu server.
- **FR-ATT-03** Siswa yang belum presensi saat sesi ditutup otomatis tercatat alpa oleh job terjadwal.
- **FR-ATT-04** Guru bisa mengubah status menjadi hadir, izin, sakit, atau alpa, dengan catatan opsional. Setiap perubahan masuk audit log.

### 4.6 Tugas (`assignment`)

- **FR-ASG-01** Tugas punya instruksi, lampiran, tenggat, nilai maksimal, dan tipe pengumpulan (file, teks, atau keduanya).
- **FR-ASG-02** Jenis file, ukuran maksimal, dan jumlah file diatur per tugas, dengan batas atas dari pengaturan global.
- **FR-ASG-03** Pengumpulan setelah tenggat ditandai "terlambat" berdasarkan waktu server. Guru bisa menolak pengumpulan terlambat lewat opsi per tugas.
- **FR-ASG-04** Siswa bisa mengganti kiriman sampai tenggat. Riwayat versi kiriman tetap disimpan.
- **FR-ASG-05** Mode penilaian cepat: simpan nilai dan komentar, lalu otomatis pindah ke siswa berikutnya.
- **FR-ASG-06** File kiriman dengan hash SHA-256 yang sama antarsiswa ditandai "file identik" untuk diperiksa guru.

### 4.7 Bank soal dan kuis (`questionbank`, `quiz`)

- **FR-QB-01** Bank soal per mapel. Soal punya tipe (PG atau esai), tingkat kesulitan (mudah/sedang/sulit), tag kompetensi, bobot, serta gambar/audio di soal dan opsi.
- **FR-QB-02** Impor banyak soal sekaligus dari teks hasil salinan Word/Google Docs dengan format sederhana yang terdokumentasi, plus pratinjau sebelum disimpan.
- **FR-QB-03** Impor soal dari template .xlsx/.csv (satu baris satu soal) dengan pratinjau dan laporan masalah per baris; penyimpanan atomik. Ekspor soal satu mapel ke .xlsx/.csv mengikuti filter aktif, dalam format yang bisa diimpor ulang. Guru bisa mengekspor semua soal di mapel yang ia ajar. Media (gambar/audio) tidak ikut; kolom "Ada Media" menandai soal yang memakainya.
- **FR-QZ-01** Kuis dibuat dengan memilih soal manual atau dengan aturan paket, misalnya 10 mudah + 5 sedang + 5 sulit dari tag tertentu.
- **FR-QZ-02** Pengaturan per kuis: jendela buka/tutup, durasi, jumlah percobaan, acak soal, acak opsi, tampilkan nilai/pembahasan setelah selesai, dan profil anti-kecurangan.
- **FR-QZ-03** Urutan soal, urutan opsi, dan pilihan paket ditentukan dari seed per siswa per percobaan, lalu disimpan di server sehingga tetap sama saat halaman dimuat ulang.
- **FR-QZ-04** Setiap jawaban disimpan otomatis begitu dipilih. Saat offline, jawaban masuk antrean lokal dan dikirim ulang dengan idempotency key.
- **FR-QZ-05** Batas waktu dihitung dari `started_at` di server. Saat waktu habis, server mengumpulkan percobaan secara otomatis lewat job, meskipun HP siswa mati.
- **FR-QZ-06** PG dinilai otomatis di server. Esai masuk antrean koreksi guru dengan rubrik skor.
- **FR-QZ-07** Analisis butir soal: persentase benar, sebaran pilihan, dan indeks daya beda sederhana.
- **FR-QZ-08** Guru bisa membuka kunci percobaan siswa, menambah waktu, atau mereset percobaan. Semua tercatat.

### 4.8 Penilaian (`grading`)

- **FR-GRD-01** Nilai akhir per ruang belajar = rata-rata tugas × bobot + rata-rata kuis × bobot + persentase hadir × bobot. Guru mengatur bobot per ruang, dengan default dari pengaturan.
- **FR-GRD-02** Skala 0–100. Label ambang (KKM/KKTP) dan nilainya diambil dari pengaturan, dan status tuntas/belum tuntas ditampilkan.
- **FR-GRD-03** Rekap nilai per ruang dan leger satu kelas, bisa diekspor ke .xlsx dan PDF berkop, dengan kolom jenis kelamin (L/P).
- **FR-GRD-04** Nilai bisa dikunci per semester. Setelah dikunci, perubahan hanya bisa dilakukan admin dan tercatat di audit.

### 4.9 Komunikasi (`announcement`, `discussion`, `notification`)

- **FR-COM-01** Pengumuman untuk semua, guru, siswa, atau kelas tertentu, dengan opsi disematkan dan masa tayang.
- **FR-COM-02** Diskusi tanya jawab per ruang belajar dalam bentuk thread satu tingkat. Guru bisa menyematkan atau menghapus pesan.
- **FR-COM-03** Notifikasi di aplikasi (lonceng + daftar) untuk materi baru, tugas baru, tenggat H-1, nilai keluar, pengumuman, dan presensi dibuka.
- **FR-COM-04** Web push (VAPID) untuk event yang sama. Pengguna memilih jenis notifikasi yang diterima.
- **FR-COM-05** Email untuk reset password dan ringkasan mingguan opsional, dikirim lewat penyedia yang dipilih di pengaturan (SMTP atau Brevo API).

### 4.10 Laporan dan pemantauan (`report`)

- **FR-RPT-01** Dashboard admin: kehadiran PJJ hari ini per kelas, ruang belajar yang belum mengunggah materi minggu ini, dan jumlah kuis aktif.
- **FR-RPT-02** Rekap presensi bulanan per kelas (.xlsx/PDF), dengan kolom jenis kelamin (L/P).
- **FR-RPT-03** Pantauan keaktifan siswa: login terakhir, materi dibuka, tugas dikumpulkan, dan kuis dikerjakan.
- **FR-RPT-04** Daftar siswa berisiko untuk wali kelas berdasarkan alpa beruntun, tugas yang menumpuk, atau nilai di bawah ambang. Ambang pemicunya diatur di pengaturan.
- **FR-RPT-05** Cetak kartu login per kelas (PDF): nama, NISN, password awal, dan alamat aplikasi.
- **FR-RPT-06** Log aktivitas ujian per siswa: linimasa mulai, setiap jawaban, pelanggaran, buka kunci, dan pengumpulan.

### 4.11 Sistem (`setting`, `backup`, `audit`)

- **FR-SYS-01** Halaman Pengaturan dibagi per grup (lihat bagian 6). Perubahan langsung berlaku tanpa restart dan masuk audit log.
- **FR-SYS-02** Backup terjadwal (harian/mingguan, jam, dan retensi dari pengaturan) berisi dump PostgreSQL + arsip objek storage, dikompres dan dienkripsi.
- **FR-SYS-03** Admin bisa melihat daftar backup, menjalankan backup manual, mengunduh file backup, dan memulihkan data. Pemulihan meminta konfirmasi ulang password.
- **FR-SYS-04** Audit log menyimpan aktor, aksi, entitas, nilai sebelum/sesudah, IP, dan user agent. Hanya bisa dibaca dan tidak bisa dihapus dari UI.
- **FR-SYS-05** Halaman status sistem: versi aplikasi, sisa disk, status backup terakhir, dan masa berlaku sertifikat.

## 5. Anti-kecurangan dan keamanan

Browser tidak bisa sepenuhnya dikunci. Karena itu, pertahanan utamanya ada di server: klien tidak pernah memegang kunci jawaban, jam resmi, atau nilai. Deteksi di sisi klien berfungsi sebagai lapisan kedua untuk mencatat dan memberi efek jera.

### 5.1 Ancaman dan kendali

| Ancaman | Kendali |
| --- | --- |
| Inspect element atau edit DOM untuk melihat kunci jawaban | Kunci jawaban tidak pernah dikirim ke klien. ID opsi dibuat acak per percobaan, sehingga opsi tidak bisa dipetakan antarsiswa. Pembahasan baru dikirim setelah kuis ditutup. |
| Mengubah jam atau zona waktu HP | Semua batas waktu dihitung server dari `started_at` dan `deadline_at`. Klien hanya menampilkan hitung mundur dari `server_now`. Zona waktu sekolah diambil dari pengaturan. |
| Memanipulasi request (kirim skor, menjawab setelah waktu habis) | Skor hanya dihitung server. Jawaban yang masuk setelah `deadline_at` + toleransi (dari pengaturan) ditolak. Setiap request diperiksa kepemilikan percobaannya. |
| Pindah tab atau aplikasi | Event `visibilitychange`, `blur`, dan `pagehide` dikirim ke server dan dihitung sebagai pelanggaran. |
| Keluar fullscreen | Fullscreen wajib di Android dan desktop (bisa diatur per kuis). Event `fullscreenchange` dicatat. Di iPhone, deteksi memakai event keluar halaman. |
| DevTools terbuka | Deteksi heuristik dicatat sebagai indikasi. Apakah indikasi ini ikut dihitung sebagai pelanggaran diatur di pengaturan, karena bisa salah deteksi. |
| Salin, tempel, klik kanan, seleksi teks | Diblokir di halaman ujian dan percobaannya dicatat. |
| Screenshot atau soal dibocorkan | Screenshot tidak bisa dicegah di web. Watermark nama + NISN + jam di layar soal membuat sumber bocoran bisa dilacak. |
| Joki atau berbagi akun | Batas perangkat per peran. Satu percobaan terikat pada satu sesi, jadi perangkat lain yang membuka percobaan yang sama ditolak dan dicatat. |
| Membuka kuis di beberapa tab | Hanya satu tab aktif (BroadcastChannel). Server tetap menerima satu sesi per percobaan. |
| Menyalin jawaban teman | Soal, opsi, dan paket diacak per siswa. File tugas identik otomatis ditandai. |
| Bot atau spam request | Rate limit per pengguna dan IP di Redis, idempotency key untuk jawaban, dan perlindungan CSRF. |
| File berbahaya atau jenis file palsu | Pipeline upload (5.3). |

### 5.2 Kebijakan pelanggaran ujian

1. Setiap pelanggaran memunculkan peringatan yang jelas, misalnya "Anda keluar dari halaman ujian (1 dari 3)", dan tercatat di log aktivitas.
2. Saat pelanggaran mencapai N (default dari pengaturan, bisa diubah per kuis), percobaan terkunci. Siswa melihat layar "Hubungi guru Anda".
3. Selama terkunci, waktu tetap berjalan di server (default ini bisa diubah di pengaturan).
4. Guru membuka kunci dari halaman pemantauan kuis, dengan opsi menambah waktu. Pembukaan kunci tercatat beserta alasannya.
5. Setelah ujian, guru melihat jumlah pelanggaran per siswa dan linimasanya.

### 5.3 Pipeline upload

1. Ukuran file dibatasi saat streaming. Upload dihentikan begitu melewati batas, sebelum seluruh file terbaca.
2. Tipe file dideteksi dari magic byte. File hanya diterima bila tipe terdeteksi dan ekstensinya sama-sama ada di daftar yang diizinkan (dari pengaturan).
3. Dokumen Office bermakro ditolak: ekstensi `.docm`, `.xlsm`, `.pptm`, dan file OOXML yang berisi `vbaProject.bin`. Format lama `.doc`, `.xls`, dan `.ppt` tidak diizinkan secara default.
4. Gambar di-decode lalu di-encode ulang ke WebP. EXIF dan GPS dibuang, dan dimensinya dibatasi sesuai pengaturan.
5. Nama objek di storage memakai UUID. Nama asli file disimpan terpisah setelah dibersihkan.
6. Semua file disimpan di bucket privat. Unduhan memakai URL presigned berumur pendek dengan `Content-Disposition: attachment` dan `X-Content-Type-Options: nosniff`.

### 5.4 Keamanan umum

- Password di-hash dengan Argon2id. Parameter hash dan aturan password berasal dari pengaturan.
- HTTPS wajib. Header keamanan dipasang: CSP ketat tanpa `unsafe-inline`, `frame-ancestors 'none'`, `Referrer-Policy`, dan `Permissions-Policy`.
- Query database selalu terparameter. Otorisasi memakai middleware RBAC ditambah cek kepemilikan di setiap service.
- Rahasia di pengaturan (password SMTP, API key Brevo, kunci S3) dienkripsi AES-256-GCM dengan master key dari environment. Nilainya tidak pernah dikembalikan utuh ke UI.
- Data pribadi siswa (anak) diperlakukan sesuai UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi: data dikumpulkan seminimal mungkin, akses dibatasi peran, retensi log diatur di pengaturan, dan ekspor data per siswa tersedia bila diminta.

## 6. Katalog pengaturan web

Semua aturan sekolah disimpan di tabel `settings` dengan key bertipe. Pengaturan di-cache di Redis dan langsung berlaku tanpa restart. Environment hanya berisi nilai bootstrap yang dibutuhkan sebelum aplikasi bisa membaca database.

**Environment (bootstrap saja):** `APP_PUBLIC_HOST` (IP atau domain), `DATABASE_URL`, `REDIS_URL`, `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`, `APP_MASTER_KEY`, `BACKUP_DIR`.

**Storage:** nilai `S3_*` di environment mengarah ke Garage lokal dan menjadi default. Di pengaturan web, `storage.driver` bisa diganti ke `external` dengan mengisi `storage.external.endpoint`, `.region`, `.bucket`, `.access_key`, dan `.secret_key` (terenkripsi). Tombol "Uji koneksi" harus berhasil sebelum perubahan disimpan. Tersedia juga job migrasi objek dari Garage ke storage eksternal.

**Pengaturan web** (default di bawah adalah usulan)

| Grup | Key | Default | Keterangan |
| --- | --- | --- | --- |
| Branding | `branding.app_name` | PJJ Sekolah | Nama aplikasi, bisa diganti total |
| Branding | `branding.logo`, `branding.pwa_icon`, `branding.primary_color` | Bawaan | Ikon PWA dibuat otomatis dari logo |
| Identitas | `school.name`, `school.npsn`, `school.address`, `school.letterhead` | Kosong | Dipakai sebagai kop PDF |
| Identitas | `school.principal_name`, `school.principal_nip` | Kosong | Tanda tangan di laporan |
| Akademik | `academic.level` | `smp` | `sd`, `smp`, `sma`, atau `smk` |
| Akademik | `academic.timezone` | Asia/Jakarta | WIB/WITA/WIT |
| Penilaian | `grading.threshold_label` | KKTP | Bisa diganti KKM |
| Penilaian | `grading.threshold_value` | 75 | Ambang tuntas |
| Penilaian | `grading.default_weights` | Tugas 40, kuis 40, hadir 20 | Default untuk ruang belajar baru |
| Akun | `auth.max_devices.student` / `.teacher` / `.admin` | 1 / 3 / 2 | 0 = tanpa batas |
| Akun | `auth.password_min_length` | 8 |  |
| Akun | `auth.lockout_attempts`, `auth.lockout_minutes` | 5, 15 |  |
| Akun | `auth.session_idle_minutes`, `auth.session_absolute_days` | 120, 30 |  |
| Jadwal | `schedule.join_lead_minutes` | 10 | Kapan tombol Gabung kelas aktif |
| Presensi | `attendance.default_open_minutes` | 60 | Durasi default sesi presensi |
| Ujian | `exam.violation_limit` | 3 | Jumlah pelanggaran sebelum terkunci |
| Ujian | `exam.count_devtools` | false | Apakah indikasi DevTools dihitung pelanggaran |
| Ujian | `exam.timer_runs_when_locked` | true |  |
| Ujian | `exam.submit_grace_seconds` | 30 | Toleransi jaringan |
| Ujian | `exam.require_fullscreen`, `exam.watermark`, `exam.block_copy` | true, true, true | Bisa diubah per kuis |
| Upload | `upload.allowed_types` | pdf, docx, xlsx, pptx, jpg, png, webp, mp3, m4a | Daftar yang diizinkan |
| Upload | `upload.max_mb.document` / `.image` / `.audio` | 10 / 5 / 10 |  |
| Upload | `upload.image_max_px`, `upload.image_quality` | 1600, 80 | Dipakai saat kompres ulang |
| Email | `mail.provider` | `smtp` | `smtp` atau `brevo` |
| Email | `mail.smtp.*`, `mail.brevo.api_key`, `mail.from` | Kosong | Rahasia disimpan terenkripsi |
| Notifikasi | `notify.push.enabled`, `notify.events` | true, semua | Kunci VAPID dibuat otomatis |
| Pemantauan | `risk.absent_streak`, `risk.pending_assignments` | 3, 3 | Pemicu daftar siswa berisiko |
| Backup | `backup.enabled`, `backup.frequency` | true, `daily` | `daily` atau `weekly` |
| Backup | `backup.weekday`, `backup.time` | Minggu, 01:00 | `weekday` hanya untuk mingguan |
| Backup | `backup.retention_count`, `backup.include_files` | 7, true |  |
| Retensi | `retention.audit_days`, `retention.exam_log_days`, `retention.notification_days` | 730, 365, 90 |  |
| Sistem | `system.maintenance_mode`, `system.maintenance_message` | false | Admin tetap bisa masuk |
| Sistem | `system.canonical_origin` | Kosong | Diisi saat pindah ke domain; IP lama dialihkan |
| Akun | `auth.argon2_memory_kib`, `auth.argon2_iterations`, `auth.argon2_parallelism` | 19456, 2, 1 | Parameter hash Argon2id (bagian 5.4) |
| Akun | `auth.reset_token_minutes` | 30 | Masa berlaku tautan reset password lewat email |
| Upload | `upload.max_files_per_submission` | 10 | Batas atas jumlah file per pengumpulan tugas |
| Notifikasi | `notify.weekly_digest` | false | Ringkasan mingguan lewat email (FR-COM-05) |
| Notifikasi | `notify.vapid.public_key`, `notify.vapid.private_key` | Dibuat otomatis | Hanya baca; kunci privat terenkripsi |
| Backup | `backup.download_reminder_days` | 7 | Notifikasi admin bila backup belum diunduh |
| Storage | `storage.driver`, `storage.external.*` | `garage` | Lihat paragraf Storage di atas |
| Batas laju | `ratelimit.login_per_ip_per_minute`, `ratelimit.answers_per_minute`, `ratelimit.uploads_per_minute`, `ratelimit.exam_events_per_minute` | 120, 120, 20, 60 | Rate limit Redis (bagian 5.1); 0 = tanpa batas |

## 7. Arsitektur dan tech stack

Arsitekturnya modular monolith: satu binary Go dengan tiga perintah, `api`, `worker`, dan `migrate`. Semua komponen berjalan sebagai container Docker di satu VPS. Pilihan ini paling ringan untuk 2.000 siswa, dan modulnya tetap bisa dipecah jadi service terpisah kalau suatu saat dibutuhkan.

**Versi** (stabil terbaru per 4 Desember 2026; patch dipin saat scaffolding)

| Komponen | Versi | Peran |
| --- | --- | --- |
| Debian | 13 (trixie) | OS VPS |
| Docker Engine + Compose plugin | Stabil terbaru dari repo resmi Docker | Runtime container |
| Go | 1.27.x | Backend API dan worker |
| PostgreSQL | 19.x | Database utama |
| Redis | 8.12.x | Cache, sesi, rate limit, pub/sub |
| React | 19.3.x + TypeScript + Vite | Frontend SPA / PWA |
| Caddy | 2.11.x | Reverse proxy, HTTPS otomatis (sertifikat IP), file statis |
| Garage | v2.6.x | Object storage S3 lokal |
| Node.js | LTS aktif, hanya di tahap build | Build frontend |

**Library backend (Go)**

- HTTP: `net/http` standar (routing pola method + path) dengan middleware sendiri yang tipis.
- Database: `pgx` v5 dan `sqlc` untuk query bertipe. Migrasi memakai `goose`, file SQL di-embed ke binary.
- Job dan jadwal: River (antrean berbasis PostgreSQL, bisa enqueue dalam transaksi yang sama). Dipakai untuk auto-kumpul kuis, auto-alpa, notifikasi, backup, proses gambar, dan ekspor.
- Redis: `go-redis` v9.
- Storage: AWS SDK for Go v2 (S3), kompatibel dengan Garage maupun penyedia eksternal.
- Lainnya: `log/slog`, `golang.org/x/crypto/argon2`, `gabriel-vasile/mimetype`, `govips` (libvips) untuk gambar, `excelize` untuk .xlsx, dan `klauspost/compress` untuk zstd. PDF (kop surat, tabel, tanda tangan, kartu login) dan web push (RFC 8291 + VAPID) ditulis sendiri di `platform/pdf` dan `platform/push` memakai pustaka standar Go, agar tidak menambah dependensi.

**Library frontend**

- React Router (data mode) dan TanStack Query.
- Tailwind CSS v4 dengan token desain di `src/app/styles.css`. Warna utama mengikuti `branding.primary_color` (bawaan `#12403c`, hijau tinta) dengan aksen kuning saffron `#f4b740` dan latar krem. Warna teks di atas warna utama dan warna judul dihitung otomatis supaya kontras tetap WCAG AA meskipun sekolah memilih warna terang.
- Font Plus Jakarta Sans (OFL) di-host sendiri: satu file variable subset latin (±27 KB), di-cache service worker. Tidak ada font eksternal.
- Tata letak: semua peran memakai sidebar di layar lebar; di HP semua peran memakai bottom nav (maksimal empat menu ditambah Akun, menu lain ada di halaman Akun). Halaman mengerjakan kuis berjalan dalam mode fokus tanpa menu navigasi.
- Beranda siswa berisi jadwal hari ini, notifikasi terbaru, dan pengumuman. Daftar tugas dan kuis tidak dirangkum di beranda karena butuh satu request per ruang belajar; siswa diarahkan lewat notifikasi dan tab ruang belajar.
- Halaman kuis siswa memakai `my_attempt_count` dan `my_best_score`. Tombol mulai selalu memanggil `POST /quizzes/{id}/attempts`, yang melanjutkan percobaan terbuka atau menolak bila kesempatan habis.
- `vite-plugin-pwa` (Workbox) untuk cache aset dan materi.
- IndexedDB untuk antrean jawaban offline.
- KaTeX dimuat hanya di halaman yang butuh.
- Editor teks kaya (Tiptap) hanya dimuat di rute guru, sehingga bundle siswa tetap kecil.

**Pola penting**

- Sesi memakai token opak acak (256 bit) dalam cookie HttpOnly. Token disimpan dalam bentuk hash di PostgreSQL dan di-cache di Redis, sehingga bisa dicabut seketika dan batas perangkat bisa ditegakkan. JWT tidak dipakai.
- Realtime memakai Server-Sent Events, lebih ringan daripada WebSocket. Dipakai untuk pemantauan kuis oleh guru, notifikasi, dan sinkronisasi jam server.
- Pengaturan dibaca dari Redis. Saat diubah, cache di-invalidate lewat pub/sub sehingga semua instance langsung memakai nilai baru.
- Frontend dan API ada di satu origin (`/` untuk SPA, `/api/v1` untuk API), jadi CORS tidak diperlukan dan cookie tetap ketat.

&#91;embedded content: arsitektur deploy · 6 container di satu VPS\]

Semua container selain Caddy hanya bisa diakses dari jaringan internal Docker. API dan worker memakai PostgreSQL, Redis, dan Garage yang sama.

## 8. Struktur folder dan standar kode

Backend, frontend, dan konfigurasi deploy disimpan dalam satu repo (monorepo). Setiap modul bisnis berada di foldernya sendiri dengan susunan file yang sama, jadi siapa pun yang membuka satu modul akan langsung paham modul lain.

```
pjj-sekolah/
├── backend/
│   ├── cmd/pjj/main.go
│   ├── internal/
│   │   ├── app/
│   │   ├── platform/
│   │   │   ├── config/
│   │   │   ├── database/
│   │   │   ├── cache/
│   │   │   ├── storage/
│   │   │   ├── jobs/
│   │   │   ├── mailer/
│   │   │   ├── push/
│   │   │   ├── httpx/
│   │   │   ├── i18n/
│   │   │   ├── crypto/
│   │   │   └── clock/
│   │   └── modules/
│   │       ├── auth/
│   │       │   ├── handler.go
│   │       │   ├── service.go
│   │       │   ├── repository.go
│   │       │   ├── model.go
│   │       │   ├── dto.go
│   │       │   ├── routes.go
│   │       │   └── service_test.go
│   │       ├── user/  academic/  classroom/  material/  schedule/
│   │       ├── attendance/  assignment/  questionbank/  quiz/  grading/
│   │       ├── announcement/  discussion/  notification/  report/
│   │       └── upload/  setting/  backup/  audit/
│   ├── db/
│   │   ├── migrations/
│   │   ├── queries/
│   │   └── seed/
│   ├── sqlc.yaml
│   ├── go.mod
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   ├── features/
│   │   │   └── quiz/  api/  components/  hooks/  pages/  guard/
│   │   ├── shared/  ui/  lib/  api/  hooks/
│   │   ├── locales/id.json
│   │   └── main.tsx
│   ├── public/
│   ├── vite.config.ts
│   └── Dockerfile
├── deploy/
│   ├── compose.yaml
│   ├── .env.example
│   ├── caddy/Caddyfile
│   ├── garage/garage.toml
│   └── scripts/  install.sh  update.sh  restore.sh
├── docs/
│   ├── openapi.yaml
│   ├── import-templates/
│   └── question-import-format.md
├── AGENTS.md
├── CLAUDE.md
├── Makefile
└── README.md
```

**Aturan bahasa**

- Bahasa Inggris dipakai untuk kode, nama paket, tabel, kolom, field JSON (snake\_case), path URL (kebab-case), slug, nama job, nama branch, dan pesan commit.
- Bahasa Indonesia hanya untuk teks yang dilihat pengguna: `frontend/src/locales/id.json` dan katalog pesan backend di `platform/i18n`. Backend selalu mengembalikan kode error berbahasa Inggris bersama pesan berbahasa Indonesia.

**Aturan kode bersih**

- Tidak ada komentar, tag `TODO`/`FIXME`/`NOTE`, kode yang dikomentari, atau catatan developer di mana pun dalam repo. Kejelasan dicapai lewat penamaan dan fungsi kecil. Pengecualian yang diusulkan ada di bagian 14.
- Lapisan dalam modul: `handler` (HTTP saja) → `service` (aturan bisnis) → `repository` (SQL saja). Antarmodul hanya boleh memanggil interface service, tidak boleh mengakses repository modul lain.
- Tidak ada angka atau teks ajaib. Aturan diambil dari service `setting`, konstanta teknis dari `platform/config`.
- Waktu selalu diambil lewat interface `clock` dan disimpan sebagai `timestamptz` UTC. Konversi ke zona sekolah hanya dilakukan di lapisan presentasi.
- Error domain bertipe dipetakan ke kode HTTP di satu tempat (`platform/httpx`).
- Format dan lint: `gofmt`, `golangci-lint`, TypeScript `strict`, ESLint, dan Prettier. CI lokal (`make check`) wajib lulus sebelum commit.
- Test: unit test untuk setiap service, integration test repository dengan PostgreSQL di Docker, dan test end-to-end untuk alur kuis.

**Aturan git**

- Pesan commit memakai Conventional Commits dalam bahasa Inggris, misalnya `feat(quiz): auto submit on deadline`.
- Tidak ada atribusi AI dalam bentuk apa pun: tidak ada trailer `Co-Authored-By`, tidak ada "Generated with", tidak ada tautan sesi.
- Branch: `main` (stabil), `feat/*`, dan `fix/*`. Rilis ditandai dengan tag semver.

## 9. Model data inti

Skema PostgreSQL memakai primary key UUIDv7 dari fungsi bawaan `uuidv7()`, kolom waktu `timestamptz` (UTC), dan foreign key `ON DELETE RESTRICT`. Soft delete (`deleted_at`) hanya dipakai untuk data master. Nama tabel dalam bahasa Inggris, bentuk jamak, snake\_case.

| Modul | Tabel | Isi penting |
| --- | --- | --- |
| user, auth | `users` | role, username, nisn, nip, full\_name, email, password\_hash, must\_change\_password, is\_active |
| auth | `sessions` | user\_id, token\_hash, device\_label, ip, user\_agent, last\_seen\_at, expires\_at, revoked\_at |
| academic | `academic_years`, `semesters` | Satu semester `is_active` |
| academic | `majors`, `classes` | grade\_level, major\_id, academic\_year\_id, homeroom\_teacher\_id |
| academic | `class_enrollments` | class\_id, student\_id, academic\_year\_id |
| academic | `subjects` | code, name |
| classroom | `classrooms` | semester\_id, class\_id, subject\_id, teacher\_id, grade\_weights (jsonb) |
| schedule | `schedules` | classroom\_id, weekday, start\_time, end\_time, meeting\_url |
| material | `meetings`, `meeting_attachments`, `material_views` | number, title, content, publish\_at, status; siapa membuka dan kapan |
| attendance | `attendance_sessions`, `attendance_records` | opens\_at, closes\_at; student\_id, status, recorded\_at, source, note |
| assignment | `assignments`, `submissions`, `submission_files` | due\_at, max\_score, rules; version, is\_late, score, feedback; sha256 |
| upload | `files` | object\_key, original\_name, mime, size, sha256, owner\_id, purpose |
| questionbank | `questions`, `question_options`, `question_tags` | subject\_id, type, difficulty, body, media, weight; is\_correct |
| quiz | `quizzes`, `quiz_questions` | window, duration, max\_attempts, shuffle flags, package\_rules (jsonb), anti\_cheat (jsonb) |
| quiz | `quiz_attempts` | seed, session\_id, started\_at, deadline\_at, submitted\_at, status, violation\_count, score |
| quiz | `attempt_items` | position, question\_id, option\_map (ID opak → opsi asli) |
| quiz | `attempt_answers` | question\_id, option\_id atau essay\_text, answered\_at, score, idempotency\_key |
| quiz | `exam_events` | attempt\_id, type, server\_time, client\_meta (jsonb) |
| grading | `final_grades` | classroom\_id, student\_id, assignment\_avg, quiz\_avg, attendance\_pct, final\_score, locked\_at |
| announcement | `announcements`, `announcement_targets` | audience, pinned, visible\_from, visible\_until |
| discussion | `discussion_threads`, `discussion_posts` | classroom\_id, pinned, author\_id |
| notification | `notifications`, `push_subscriptions` | type, payload, read\_at; endpoint, p256dh, auth |
| setting | `settings` | key, value (jsonb), is\_secret, updated\_by |
| audit | `audit_logs` | actor\_id, action, entity, before, after, ip, user\_agent; dipartisi per bulan |
| backup | `backups` | kind, status, size, checksum, path, started\_at, finished\_at |

Tabel antrean job dikelola oleh migrasi River di schema PostgreSQL terpisah (`river`), sehingga backup dan pemulihan schema `public` tidak menyentuh antrean job.

**Indeks dan batasan kunci**

- `UNIQUE (quiz_id, student_id, attempt_no)` dan `UNIQUE (attempt_id, question_id)` untuk jawaban, ditambah `UNIQUE (idempotency_key)`.
- `UNIQUE (session_id, student_id)` pada presensi supaya tidak ada presensi ganda.
- Indeks parsial untuk percobaan berstatus `in_progress` dengan `deadline_at`, dipakai job auto-kumpul.
- Indeks `submission_files (sha256)` untuk deteksi file identik per tugas.

## 10. Desain API

API berbentuk REST JSON di `/api/v1`. Kontraknya ditulis lebih dulu di `docs/openapi.yaml` (OpenAPI 3.1) sebelum endpoint diimplementasikan. Frontend memakai tipe yang di-generate dari kontrak tersebut.

**Konvensi**

- Respons sukses: `{"data": …, "meta": {…}}`. Respons error: `{"error": {"code": "quiz.attempt_locked", "message": "Ujian terkunci. Hubungi guru Anda.", "fields": {…}}}`.
- Path memakai kebab-case dan kata benda jamak. Field JSON memakai snake\_case. Waktu ditulis dalam ISO 8601 UTC.
- List memakai pagination kursor (`?cursor=&limit=`), dengan batas `limit` dari konfigurasi.
- Request yang mengubah data wajib membawa header `X-CSRF-Token`. Jawaban kuis dan pengumpulan tugas wajib membawa header `Idempotency-Key`.
- Semua respons membawa header `X-Server-Time`, dipakai klien untuk menghitung selisih jam tanpa mempercayai jam HP.

**Endpoint utama**

| Area | Endpoint | Catatan |
| --- | --- | --- |
| Publik | `GET /settings/public` | Branding dan jenjang, tanpa login |
| Auth | `POST /auth/login`, `POST /auth/logout`, `GET /auth/me` |  |
| Auth | `PUT /auth/password`, `GET /auth/sessions`, `DELETE /auth/sessions/{id}` |  |
| Admin | `GET /admin/settings`, `PATCH /admin/settings/{group}` | Nilai rahasia disamarkan |
| Admin | `/admin/academic-years`, `/admin/classes`, `/admin/subjects`, `/admin/teachers`, `/admin/students` | CRUD |
| Admin | `POST /admin/imports/{entity}`, `POST /admin/imports/{id}/commit` | Pratinjau, lalu simpan |
| Admin | `/admin/teaching-assignments`, `POST /admin/semesters/{id}/copy-assignments` |  |
| Ruang belajar | `GET /classrooms`, `GET /classrooms/{id}`, `/classrooms/{id}/meetings` | Daftar sesuai peran |
| Presensi | `POST /meetings/{id}/attendance-sessions`, `POST /attendance-sessions/{id}/check-in` | Check-in memakai waktu server |
| Presensi | `PATCH /attendance-records/{id}` | Ubah ke izin/sakit, masuk audit |
| Tugas | `/classrooms/{id}/assignments`, `POST /assignments/{id}/submissions` |  |
| Tugas | `PUT /submissions/{id}/grade`, `GET /assignments/{id}/duplicates` | Penilaian cepat; file identik |
| Upload | `POST /uploads`, `GET /files/{id}/download` | Unduhan = redirect ke URL presigned |
| Bank soal | `/subjects/{id}/questions`, `POST /subjects/{id}/questions/import`, `POST /subjects/{id}/questions/import-file`, `GET /subjects/{id}/questions/template`, `GET /subjects/{id}/questions/export` |  |
| Kuis (guru) | `/classrooms/{id}/quizzes`, `GET /quizzes/{id}/monitor` (SSE), `GET /quizzes/{id}/analysis` |  |
| Kuis (guru) | `POST /attempts/{id}/unlock`, `POST /attempts/{id}/extend`, `POST /attempts/{id}/reset` | Wajib alasan |
| Kuis (siswa) | `POST /quizzes/{id}/attempts`, `GET /attempts/{id}` | Soal tanpa kunci jawaban |
| Kuis (siswa) | `PUT /attempts/{id}/answers/{item_id}`, `POST /attempts/{id}/events`, `POST /attempts/{id}/submit` |  |
| Nilai | `GET /classrooms/{id}/grades`, `POST /classrooms/{id}/grades/lock`, `GET /classes/{id}/ledger?format=xlsx\|pdf` |  |
| Laporan | `/reports/attendance-monthly`, `/reports/activity`, `/reports/at-risk`, `/reports/login-cards` | Ekspor berat dikerjakan oleh worker |
| Komunikasi | `/announcements`, `/classrooms/{id}/threads`, `/threads/{id}/posts` |  |
| Notifikasi | `GET /notifications`, `POST /notifications/read`, `POST /push-subscriptions`, `GET /stream` (SSE) |  |
| Backup | `GET /admin/backups`, `POST /admin/backups`, `GET /admin/backups/{id}/download`, `POST /admin/backups/{id}/restore` | Restore wajib konfirmasi password |
| Sistem | `GET /admin/audit-logs`, `GET /admin/system/status`, `GET /healthz` |  |

## 11. Kebutuhan non-fungsional

Ukuran utamanya adalah HP Android 2–3 GB RAM di jaringan 4G yang lambat. Kalau aplikasi lancar di kondisi itu, aplikasi juga lancar di perangkat lain.

| Area | Kebutuhan |
| --- | --- |
| Performa | Bundle awal siswa ≤ 150 KB gzip. Rute guru dan admin dimuat terpisah (code split). API p95 ≤ 200 ms. Kuis siap dikerjakan ≤ 2 detik setelah tombol Mulai. |
| Kapasitas | 2.000 siswa memulai kuis dalam 60 detik dan menyimpan jawaban serentak, diuji dengan k6 sebelum rilis. |
| Hemat kuota | Gambar WebP dengan ukuran responsif. Aset di-cache service worker. Respons dikompres (zstd/gzip). Tidak ada font eksternal. |
| Offline | Materi yang pernah dibuka bisa dibaca ulang tanpa sinyal. Jawaban kuis diantre di IndexedDB dan dikirim otomatis begitu online. |
| Perangkat | Chrome Android dan Safari iOS dua versi mayor terakhir, serta Chrome desktop. Lebar layar minimal 320 px. |
| Aksesibilitas | Kontras WCAG 2.2 AA, target sentuh ≥ 44 px, ukuran teks dasar ≥ 16 px, dan semua aksi bisa dilakukan tanpa gestur rumit. |
| Keandalan | Target uptime 99,5% di jam sekolah. Job yang gagal di-retry dengan backoff. Shutdown yang rapi tidak memutus jawaban yang sedang dikirim. |
| Observabilitas | Log JSON terstruktur (slog) dengan request ID. Endpoint `/healthz` dan `/readyz`. Metrik dasar ditampilkan di halaman status admin. |
| Keamanan | Lihat bagian 5. Dependensi dipindai dengan `govulncheck` dan `npm audit` sebelum rilis. |
| Bahasa | Semua teks pengguna dalam bahasa Indonesia dari file locale. Tidak ada teks UI yang ditulis langsung di komponen. |

## 12. Infrastruktur, deploy, dan backup

Seluruh aplikasi berjalan di satu VPS Debian 13 dengan Docker Compose. Image dibangun langsung di VPS, aplikasi diakses lewat IP publik dengan HTTPS, dan backup disimpan di disk lokal.

**Spesifikasi VPS yang disarankan:** 4 vCPU, 8 GB RAM, SSD/NVMe 100 GB, IPv4 publik statis, dan swap 2 GB untuk membantu proses build.

| Container | Port publik | Batas memori | Catatan |
| --- | --- | --- | --- |
| `caddy` | 80, 443/tcp, 443/udp | 256 MB | HTTPS, HTTP/3, file statis SPA, proxy `/api` |
| `api` | — | 1 GB | `pjj api` |
| `worker` | — | 1 GB | `pjj worker`: job, jadwal, backup |
| `postgres` | — | 2 GB | Volume `pg_data`, parameter memori disesuaikan |
| `redis` | — | 512 MB | AOF aktif, `maxmemory-policy noeviction` untuk sesi |
| `garage` | — | 512 MB | Volume `garage_data`, `garage_meta` |

**HTTPS tanpa domain.** Caddy meminta sertifikat untuk IP VPS ke Let's Encrypt dengan profil `shortlived` (berlaku sekitar 6 hari) dan memperpanjangnya otomatis. Port 80 dan 443 harus terbuka untuk validasi. Masa berlaku sertifikat ditampilkan di halaman status admin.

**Pindah ke domain nanti**

1. Arahkan DNS domain ke IP VPS.
2. Ubah `APP_PUBLIC_HOST` ke domain, lalu jalankan `update.sh`. Caddy menerbitkan sertifikat domain secara otomatis.
3. Isi `system.canonical_origin` di pengaturan. Akses lewat IP akan dialihkan ke domain.
4. Pengguna login ulang. Banner meminta mereka memasang ulang PWA dan mengaktifkan notifikasi lagi.

**Alur deploy (build di VPS)**

1. `install.sh` (sekali saja): menyiapkan Docker dari repo resmi, firewall (hanya 22, 80, 443), SSH key-only, `unattended-upgrades`, swap, rotasi log Docker, pembuatan `.env` dengan rahasia acak, inisialisasi bucket Garage, dan akun admin pertama.
2. `update.sh`: `git pull` → `docker compose build` → tag image dengan SHA commit → `pjj migrate up` → `docker compose up -d` → cek `/readyz`.
3. Kalau cek gagal, `update.sh` otomatis kembali ke image SHA sebelumnya. Tiga image terakhir disimpan untuk rollback.
4. Mode pemeliharaan bisa diaktifkan dari pengaturan sebelum update besar.

**Backup lokal**

- Worker menjalankan backup sesuai jadwal di pengaturan (harian atau mingguan).
- Isi backup: `pg_dump -Fc`, ditambah arsip seluruh objek Garage (opsional, sesuai `backup.include_files`) dan manifest berisi versi aplikasi serta checksum SHA-256.
- Backup dikompres dengan zstd lalu dienkripsi dengan kunci turunan `APP_MASTER_KEY`, kemudian disimpan di `BACKUP_DIR` dengan retensi N file terakhir.
- Admin bisa mengunduh file backup dari panel. Unduhan berjalan sebagai stream, jadi tidak membebani memori.
- `restore.sh` dan tombol Pulihkan di panel memverifikasi checksum dan versi skema sebelum menimpa data.
- Pemulihan berjalan di worker dalam satu transaksi: schema `public` dihapus lalu dibuat ulang dari dump (`pg_restore` ke `psql`). Bila dump rusak di tengah jalan, transaksi dibatalkan dan data lama tetap utuh. Setelah itu migrasi yang lebih baru dijalankan, riwayat backup di disk dipertahankan, dan cache Redis dikosongkan.
- Selama pemulihan dari panel, sistem masuk mode pemeliharaan. Pemulihan ditolak bila ada siswa yang sedang mengerjakan ujian.
- `APP_MASTER_KEY` wajib dicatat di luar VPS. Tanpa kunci itu, backup tidak bisa dibuka.

## 13. Tahapan pengembangan

Pengembangan berjalan dalam tujuh fase. Fase 0–4 membangun seluruh API backend, dan desain UI baru dibahas setelah API dibekukan. Setiap fase baru selesai kalau kontrak OpenAPI, test, dan migrasinya sudah lengkap.

&#91;embedded content: tahapan pengembangan · 7 fase, 6 gerbang\]

Durasi tiap fase belum ditentukan dan bisa disusun setelah jumlah developer diketahui.

## 14. Risiko dan keputusan terbuka

Risiko terbesar adalah backup yang hanya tersimpan di VPS yang sama dengan datanya. Risiko lain bisa dikendalikan lewat desain, atau cukup diketahui sejak awal.

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Backup hanya di disk lokal | Data dan backup hilang bersamaan bila VPS rusak, disk gagal, atau terkena ransomware | Unduh backup rutin dari panel admin. Notifikasi admin bila backup belum diunduh lebih dari 7 hari. Struktur kode siap untuk tujuan backup eksternal kapan pun dibutuhkan. |
| Inspect element tidak bisa diblokir total | Siswa mahir bisa mengakali deteksi di sisi klien | Kunci jawaban, waktu, dan skor tetap di server. Deteksi klien hanya untuk mencatat dan memberi efek jera. |
| Deteksi DevTools salah mendeteksi | Siswa jujur terkunci | Secara default tidak dihitung sebagai pelanggaran (`exam.count_devtools = false`). Guru bisa membuka kunci. |
| iPhone tidak mendukung fullscreen untuk halaman web | Aturan fullscreen tidak berlaku di iPhone | Deteksi keluar halaman tetap aktif di iPhone. |
| Web push di iPhone hanya berjalan bila PWA dipasang ke layar utama | Siswa iPhone tidak menerima push | Panduan "Tambahkan ke Layar Utama" ditampilkan di iPhone. Notifikasi di aplikasi tetap tersedia. |
| Sertifikat IP hanya berlaku sekitar 6 hari | Situs tidak bisa diakses bila perpanjangan gagal | Caddy memperpanjang otomatis. Peringatan muncul di halaman status bila sisa masa berlaku kurang dari 3 hari. |
| IP VPS berubah atau pindah ke domain | Sesi, PWA, dan langganan push hilang | Prosedur migrasi di bagian 12. Pindah ke domain sebelum semester berjalan. |
| Build di VPS memakan CPU dan RAM | Aplikasi melambat saat update | Larangan update saat ada kuis aktif (dicek `update.sh`), swap 2 GB, dan update dijadwalkan di luar jam sekolah. |
| PostgreSQL 19 baru dirilis 19 Nov 2026 | Beberapa tool pihak ketiga mungkin belum mendukung | Hanya memakai fitur inti. Patch 19.x diikuti setiap rilis. |
| `APP_MASTER_KEY` hilang | Backup dan rahasia di pengaturan tidak bisa dibuka | `install.sh` menampilkan kunci sekali dan meminta konfirmasi bahwa kunci sudah dicatat di luar VPS. |

**Keputusan yang perlu Anda konfirmasi**

- [ ] Aturan "tanpa komentar" diusulkan punya dua pengecualian teknis yang wajib ada agar tool berjalan: (1) directive compiler Go seperti `//go:embed` dan `//go:build`, dan (2) header `Code generated … DO NOT EDIT.` di file hasil generate `sqlc`/OpenAPI. Setuju?
- [ ] Usulan default di bagian 6, terutama: batas 1 perangkat untuk siswa, 3 pelanggaran sebelum ujian terkunci, dan bobot nilai 40/40/20.
- [ ] Penyedia VPS dan region. Disarankan data center di Indonesia supaya latensi rendah bagi siswa.
