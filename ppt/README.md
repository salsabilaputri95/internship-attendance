# 📊 LinkedIn Carousel & Presentation Deck
## Sistem Manajemen & Monitoring Presensi Magang — BPS Kabupaten Jeneponto

Direktori ini berisi paket materi presentasi profesional beresolusi tinggi (**16:9 — 1920 × 1080 px**) yang dirancang khusus untuk dipublikasikan sebagai **Carousel LinkedIn** maupun presentasi portofolio rekayasa perangkat lunak (*Software Engineering Portfolio*).

---

## 📁 Daftar File dalam Direktori `ppt/`

### 1. File Presentasi Editable (`.pptx`)
- **`Presensi_Magang_BPS_Jeneponto_LinkedIn.pptx`**  
  File Microsoft PowerPoint (*Widescreen 16:9*) dengan elemen teks, kartu, *badge* status, dan *screenshot* antarmuka asli yang **dapat diedit sepenuhnya** (*fully editable native shapes & text boxes*).

### 2. Slide Gambar Resolusi Tinggi (`1920 × 1080 px` — Siap Upload Carousel LinkedIn)
- **`slide_01.png`** — **Cover / Hero Showcase**: Pengenalan Sistem Manajemen & Monitoring Presensi Magang BPS Kabupaten Jeneponto beserta pratinjau antarmuka asli.
- **`slide_02.png`** — **Masalah & Dampak Nyata (Dedicated Impact Slide)**: Perbandingan kendala presensi magang konvensional vs dampak nyata setelah implementasi selama 2+ bulan di BPS Kabupaten Jeneponto.
- **`slide_03.png`** — **Konsep Solusi & Alur Validasi 3 Lapis**: *Identitas (JWT & RBAC)* $\rightarrow$ *Lokasi (Browser GPS & Formula Haversine di Backend)* $\rightarrow$ *Waktu & Bukti Presensi (07:30 WITA)*.
- **`slide_04.png`** — **Pengalaman Peserta Magang (Mobile-First UX)**: Tampilan asli *Dashboard Peserta Magang*, Radar GPS Lokasi Kantor, Jam Digital WITA *live*, Absen Masuk/Pulang Cepat, dan Pengajuan Izin/Sakit Mandiri.
- **`slide_05.png`** — **Panel Pengawasan Pembimbing / Mentor**: Tampilan asli *Dashboard Monitoring Mentor* dengan 6 kartu statistik *real-time*, filter tanggal/status, dan pelacakan jarak GPS tiap peserta.
- **`slide_06.png`** — **Transparansi, Koreksi Presensi & Audit Log**: Tampilan asli *Modal Inspeksi & Koreksi Presensi* dengan kewajiban alasan tertulis (*mandatory reason*) yang tercatat permanen ke tabel `attendance_corrections` (JSONB) serta pengaturan radius Geofencing.
- **`slide_07.png`** — **Dashboard Super Admin & Ekspor Laporan CSV**: Tampilan asli *Super Admin Dashboard* (Tingkat Kehadiran 93.0%, 398+ rekor presensi, manajemen CRUD terpusat, dan ekspor laporan CSV berstandar UTF-8 BOM siap buka di Microsoft Excel).
- **`slide_08.png`** — **Arsitektur Sistem & Keamanan Backend-First**: Diagram arsitektur teknis (*Next.js 16 App Router* + *Go Chi v5 Clean Architecture* + *PostgreSQL 16* + *Separate Media Storage* + *Docker Compose*).
- **`slide_09.png`** — **Hasil Implementasi & Metrik Produksi Nyata**: Statistik faktual penggunaan sistem selama 2+ bulan operasional di BPS Kabupaten Jeneponto (398+ presensi tercatat, 36 koreksi teraudit, 11 pengguna aktif).
- **`slide_10.png`** — **Penutup & Ringkasan Rekayasa**: Prinsip utama *engineering* yang diterapkan (*Backend as Source of Truth*, *Auditability*, *Clean Architecture*) dan profil pengembang (**Thinkerstone / Salsabila Putri**).

### 3. Direktori `screenshots/`
Berisi tangkapan layar asli antarmuka aplikasi (*frontend*) beresolusi tinggi:
- `screen_intern_dashboard.png` (Dashboard Peserta Magang)
- `screen_mentor_dashboard.png` (Dashboard Monitoring Mentor)
- `screen_superadmin.png` (Dashboard Super Admin)
- `screen_login.png` (Halaman Autentikasi Login)
- `screen_audit_modal.png` (Modal Inspeksi & Audit Koreksi Presensi)

---

## 📝 Pilihan Caption LinkedIn Siap Pakai

Anda dapat memilih salah satu dari **3 gaya caption** di bawah ini sesuai fokus audiens yang ingin Anda jangkau di LinkedIn:

---

### 🔥 Opsi 1: Gaya Storytelling & Problem-Solving (Sangat Direkomendasikan untuk Engagement Tinggi)

> **Bagaimana cara memastikan presensi peserta magang benar-benar akurat dari lokasi kantor, mudah dipantau pembimbing secara real-time, dan memiliki jejak audit yang transparan?**
>
> Selama menjalani program magang di **BPS Kabupaten Jeneponto**, saya mengamati bahwa pengelolaan kehadiran manual sering kali menghadapi tiga tantangan klasik:
> 1️⃣ Sulit memverifikasi apakah peserta benar-benar berada di area kantor saat melakukan presensi.
> 2️⃣ Pembimbing membutuhkan waktu ekstra untuk merekap status harian (Hadir, Terlambat, Izin, Sakit, Alpha).
> 3️⃣ Koreksi data kehadiran (misalnya karena apel pagi atau tugas lapangan) sering tidak memiliki catatan histori (*audit trail*) yang jelas.
>
> Berangkat dari masalah tersebut, saya merancang dan mengembangkan **Sistem Manajemen & Monitoring Presensi Magang BPS Kabupaten Jeneponto** — sebuah platform web *full-stack* yang kini telah berjalan aktif di lingkungan produksi selama lebih dari 2 bulan.
>
> 💡 **Apa saja yang diselesaikan oleh sistem ini?**
> ✅ **Validasi Geofencing Presisi di Sisi Server (Haversine Formula)**: Jarak koordinat GPS peserta dihitung dan divalidasi langsung oleh backend Go terhadap titik koordinat Kantor BPS Kabupaten Jeneponto (radius 100–150 meter). Frontend hanya fasilitator UX; keputusan validasi sepenuhnya berada di backend.
> ✅ **Deteksi Ketepatan Waktu Otomatis (07:30 WITA)**: Sistem secara otomatis mengklasifikasikan status *Hadir* (≤ 07:30 WITA) atau *Terlambat* (> 07:30 WITA) disertai pengajuan Izin & Sakit mandiri.
> ✅ **Real-Time Mentor & Super Admin Dashboard**: Pembimbing dapat memantau kehadiran harian, melihat jarak meter GPS saat masuk/pulang, dan mengunduh laporan CSV (UTF-8 BOM) yang langsung rapi saat dibuka di Microsoft Excel.
> ✅ **100% Auditability**: Setiap koreksi presensi oleh mentor wajib menyertakan alasan tertulis dan otomatis menyimpan *snapshot* data lama vs data baru (`JSONB`) di tabel `attendance_corrections`.
>
> 📊 **Dampak Nyata Selama 2+ Bulan Operasional:**
> • **398+** transaksi presensi tercatat dengan koordinat GPS & timestamp WITA presisi
> • **36** koreksi kehadiran tercatat lengkap di *audit log*
> • **11** akun terintegrasi (**9** peserta magang aktif & **2** mentor/admin) dengan tingkat kehadiran mencapai **93.0%**
>
> 🛠️ **Tech Stack:**
> • **Backend**: Go (Golang) + Chi v5 Router (Clean / Layered Architecture), JWT Auth, RBAC, In-Memory IP Rate Limiter
> • **Frontend**: Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS v4, Browser Geolocation API
> • **Database & Infrastruktur**: PostgreSQL 16, Local/Object Storage Adapter, Docker & Docker Compose di Ubuntu Server
>
> Geser slide di bawah ini untuk melihat tampilan antarmuka asli, alur kerja validasi, hingga arsitektur sistemnya! 👉
>
> Sangat terbuka untuk diskusi, masukan, maupun kolaborasi seputar *Full-Stack Engineering*, *Backend Go*, dan transformasi digital instansi.
>
> #SoftwareEngineering #Golang #NextJS #PostgreSQL #Docker #FullStackDeveloper #BPSJeneponto #WebDevelopment #SystemArchitecture #Geofencing #Portfolio

---

### ⚙️ Opsi 2: Gaya Teknis & Software Architecture (Cocok untuk Recruiter IT / Tech Lead)

> **Membangun Sistem Presensi Berbasis Geofencing dengan Go (Chi v5), Next.js 16, dan PostgreSQL 16: Studi Kasus Produksi di BPS Kabupaten Jeneponto 🚀**
>
> Banyak aplikasi presensi web menyerahkan validasi lokasi hanya di sisi *client/browser* atau menyimpan foto bukti sebagai `BLOB/Base64` langsung di dalam tabel database relasional — dua praktik yang rentan dimanipulasi dan membebani performa database.
>
> Saat mengembangkan **Sistem Manajemen & Monitoring Presensi Magang** untuk **BPS Kabupaten Jeneponto**, saya menerapkan 4 prinsip arsitektur utama:
>
> 1️⃣ **Backend as the Single Source of Truth**
> Frontend Next.js mengambil koordinat lewat *Browser Geolocation API*, namun kalkulasi jarak **Formula Haversine** terhadap koordinat kantor (`-5.6783321, 119.7498101`) dan penentuan status jam kerja (`07:30 WITA`) dieksekusi secara ketat di backend **Go**.
>
> 2️⃣ **Clean / Layered Architecture di Go**
> Struktur kode backend dipisahkan secara tegas menjadi `Handler → Service → Repository → Model` menggunakan router **Chi v5**, dilengkapi *JWT Authentication*, *Role-Based Access Control* (`intern`, `mentor`, `admin`), serta *In-Memory Rate Limiter* per IP.
>
> 3️⃣ **Pemisahan Database Relasional & Media Storage**
> PostgreSQL 16 hanya menyimpan metadata presensi, indeks tanggal/pengguna, dan string URL media, sedangkan file fisik dikelola oleh *Storage Adapter* terpisah agar database tetap ringan dan mudah di-*backup*.
>
> 4️⃣ **Immutable Audit Log (`JSONB`)**
> Setiap perubahan status kehadiran oleh Mentor wajib menyertakan alasan (*reason*) dan direkam secara otomatis ke tabel `attendance_corrections` beserta nilai `old_value` dan `new_value` dalam format `JSONB`.
>
> 📈 **Status Produksi:**
> Sistem dideploy menggunakan **Docker Compose** di server Ubuntu dan telah melayani **398+ rekor presensi** serta **36 log audit koreksi** selama 2+ bulan operasional tanpa kehilangan data (*zero data loss*), termasuk saat proses migrasi infrastruktur server.
>
> Lihat detail tampilan UI, skema arsitektur, dan fitur-fiturnya pada slide berikut! 👇
>
> #Golang #NextJS #TypeScript #PostgreSQL #Docker #CleanArchitecture #BackendEngineering #FullStack #TechPortfolio #IndonesiaDeveloper

---

### ⚡ Opsi 3: Gaya Ringkas & Padat (Cocok untuk Pembaca Cepat)

> **Dari proses manual menjadi real-time & teraudit: Memperkenalkan Sistem Presensi Magang BPS Kabupaten Jeneponto 📍✨**
>
> Senang rasanya dapat berkontribusi membangun sistem yang benar-benar digunakan setiap hari selama 2+ bulan terakhir di **BPS Kabupaten Jeneponto**.
>
> 🎯 **Masalah yang Diselesaikan:**
> • Mengeliminasi presensi di luar lokasi kantor dengan **Geofencing GPS (Formula Haversine)** yang divalidasi langsung oleh backend Go.
> • Memangkas waktu rekapitulasi pembimbing lewat **Dashboard Monitoring Real-Time** dan fitur **Export CSV (Excel-ready)** sekali klik.
> • Menjamin transparansi koreksi absensi melalui sistem **Audit Log (`JSONB`)** dengan alasan wajib.
>
> 📊 **Hasil Nyata:**
> • **398+** data kehadiran tercatat akurat
> • **36** koreksi kehadiran teraudit
> • **93.0%** tingkat kehadiran sistem terpantau secara *live*
>
> 💻 **Dibangun dengan:** Go (Chi v5) • Next.js 16 • TypeScript • Tailwind CSS • PostgreSQL 16 • Docker Compose
>
> Geser slide untuk melihat tampilan aplikasi dari sisi Peserta Magang, Mentor, hingga Super Admin! 👉
>
> #WebDevelopment #Golang #NextJS #PostgreSQL #BPSJeneponto #InternshipProject #FullStackDeveloper

---

## 💡 Tips Publikasi Carousel di LinkedIn
1. **Cara Upload sebagai Carousel Geser (Swipeable PDF)**:
   - Buka file `Presensi_Magang_BPS_Jeneponto_LinkedIn.pptx` dan pilih **Save As PDF** (atau gabungkan `slide_01.png` s.d. `slide_10.png` menjadi 1 file PDF), lalu unggah menggunakan fitur **"Add a document"** di post LinkedIn.
2. **Cara Upload sebagai Galeri Gambar Resolusi Tinggi**:
   - Pilih fitur **"Add media"** di LinkedIn, lalu pilih `slide_01.png` sampai `slide_10.png` secara berurutan.
