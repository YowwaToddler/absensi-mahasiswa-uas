---

<p align="center">
  <a href="https://gin-gonic.com" target="_blank">
    <img src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png" width="140" alt="Gin Logo">
  </a>
</p>

<h2 align="center">AttendFlow — Sistem Absensi Mahasiswa (UAS)</h2>

---

## 🚀 Tentang Project

**AttendFlow** adalah aplikasi web **Single-Prodi Attendance System** menggunakan **Go (Gin + GORM + bcrypt)** dan **MySQL (Laragon)** dengan antarmuka **Tailwind CSS**, **Alpine.js**, **SweetAlert2**, dan **Chart.js**.
Dikembangkan untuk memenuhi kebutuhan autentikasi dosen, manajemen data mahasiswa (CRUD + *live search*), serta input dan rekapitulasi absensi (`Hadir`, `Izin`, `Sakit`, `Alfa`) secara terstruktur.

---

## 🛠️ Cara Setup Project

1. **Clone Repository**

   ```bash
   git clone https://github.com/YowwaToddler/absensi-mahasiswa-uas.git
   cd absensi-mahasiswa-uas
   ```

2. **Jalankan Laragon & Buat Database**

   - Aktifkan layanan **MySQL** di **Laragon**.
   - Buka phpMyAdmin dan buat database **`db_absensi_uas`** (atau sesuaikan konfigurasi koneksi di `config/database.go`).

3. **Install / Sinkronkan Dependency Go**

   ```bash
   go mod tidy
   ```

4. **Migrasi & Seeder Otomatis**

   Saat aplikasi dijalankan pertama kali, GORM akan melakukan *auto-migrate* untuk tabel `users`, `mahasiswa`, dan `absensi` beserta data *seeder* awal:
   - **Email:** `widangmutaqqin@kampus.ac.id`
   - **Password:** `widang123`

5. **Jalankan Server**

   ```bash
   go run main.go
   ```

   Akses: [http://localhost:8080](http://localhost:8080)

---

## 🔄 Panduan Git (Wajib Developer Baca!)

### **1. Selalu Pull Sebelum Mulai**

```bash
git pull origin main
```

### **2. Format Commit Saat Push**

- **Feat:** untuk penambahan/fitur baru
- **Fix:** untuk perbaikan bug

**Contoh:**

```bash
# Fitur baru:
git add .
git commit -m "Feat: Tambah filter tanggal pada rekap absensi"
git push origin main

# Fix bug:
git add .
git commit -m "Fix: Perbaiki autentikasi login dan redirect form"
git push origin main
```

---

### **Workflow Ringkas**

1. `git pull origin main`
2. Lakukan perubahan & tes lokal (`go run main.go`)
3. `git add .`
4. Commit dengan pesan sesuai format di atas
5. `git push origin main`

---

## 📚 Referensi

- [Gin Web Framework Documentation](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Tailwind CSS Documentation](https://tailwindcss.com/docs)
- [Alpine.js Documentation](https://alpinejs.dev/start-here)

---

## ❤️ Kontribusi

Kontribusi sangat terbuka! Silakan *pull request*, saran, atau *issue*.
Pastikan selalu melakukan `git pull origin main` sebelum memulai perubahan dan menguji aplikasi secara lokal terlebih dahulu.

---

## ⚖️ Lisensi

[MIT License](https://opensource.org/licenses/MIT)

---

**Happy coding & selamat berkarya di AttendFlow! 🚀**