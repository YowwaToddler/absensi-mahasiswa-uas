package controllers

import (
	"absensi-uas/config"
	"absensi-uas/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ==================== 1. AUTENTIKASI LOGIN ====================

func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Error":   c.Query("error"),
		"Success": c.Query("success"),
	})
}

func LoginProcess(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.Redirect(http.StatusFound, "/login?error=Email+tidak+terdaftar")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.Redirect(http.StatusFound, "/login?error=Password+salah")
		return
	}

	c.SetCookie("user_id", strconv.Itoa(int(user.ID)), 86400, "/", "", false, true)
	c.SetCookie("user_name", user.NamaUser, 86400, "/", "", false, false)

	c.Redirect(http.StatusFound, "/dashboard")
}

func RegisterProcess(c *gin.Context) {
	nama := c.PostForm("nama_users")
	nidn, _ := strconv.ParseInt(c.PostForm("nidn"), 10, 64)
	email := c.PostForm("email")
	password := c.PostForm("password")

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := models.User{
		NamaUser: nama,
		NIDN:     nidn,
		Email:    email,
		Password: string(hash),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.Redirect(http.StatusFound, "/login?error=Email+atau+NIDN+sudah+terdaftar")
		return
	}

	c.Redirect(http.StatusFound, "/login?success=Registrasi+berhasil!+Silakan+login.")
}

func Logout(c *gin.Context) {
	c.SetCookie("user_id", "", -1, "/", "", false, true)
	c.SetCookie("user_name", "", -1, "/", "", false, false)
	c.Redirect(http.StatusFound, "/login")
}

// ==================== 2. DASHBOARD ====================

func Dashboard(c *gin.Context) {
	userName, _ := c.Cookie("user_name")

	var totalMhs, totalUser, totalAbsensi int64
	config.DB.Model(&models.Mahasiswa{}).Count(&totalMhs)
	config.DB.Model(&models.User{}).Count(&totalUser)
	config.DB.Model(&models.Absensi{}).Count(&totalAbsensi)

	var hadir, izin, sakit, alfa int64
	config.DB.Model(&models.Absensi{}).Where("keterangan = ?", "Hadir").Count(&hadir)
	config.DB.Model(&models.Absensi{}).Where("keterangan = ?", "Izin").Count(&izin)
	config.DB.Model(&models.Absensi{}).Where("keterangan = ?", "Sakit").Count(&sakit)
	config.DB.Model(&models.Absensi{}).Where("keterangan = ?", "Alfa").Count(&alfa)

	var recentAbsensi []models.Absensi
	config.DB.Preload("Mahasiswa").Preload("User").Order("id desc").Limit(6).Find(&recentAbsensi)

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"UserName":      userName,
		"TotalMhs":      totalMhs,
		"TotalUser":     totalUser,
		"TotalAbsensi":  totalAbsensi,
		"Hadir":         hadir,
		"Izin":          izin,
		"Sakit":         sakit,
		"Alfa":          alfa,
		"RecentAbsensi": recentAbsensi,
	})
}

// ==================== 3. CRUD MAHASISWA ====================

func MahasiswaIndex(c *gin.Context) {
	userName, _ := c.Cookie("user_name")

	var mahasiswas []models.Mahasiswa
	config.DB.Order("tingkat asc, nomor_kelas asc, nim asc").Find(&mahasiswas)

	c.HTML(http.StatusOK, "mahasiswa.html", gin.H{
		"UserName":   userName,
		"Mahasiswas": mahasiswas,
		"Success":    c.Query("success"),
		"Error":      c.Query("error"),
	})
}

func MahasiswaCreate(c *gin.Context) {
	nim, _ := strconv.Atoi(c.PostForm("nim"))
	nama := c.PostForm("nama_mahasiswa")
	tingkat := c.PostForm("tingkat")
	nomorKelas := c.PostForm("nomor_kelas")

	mhs := models.Mahasiswa{
		NIM:           nim,
		NamaMahasiswa: nama,
		Tingkat:       tingkat,
		NomorKelas:    nomorKelas,
	}

	if err := config.DB.Create(&mhs).Error; err != nil {
		c.Redirect(http.StatusFound, "/mahasiswa?error=Gagal+menambah+data+(NIM+sudah+terdaftar)")
		return
	}
	c.Redirect(http.StatusFound, "/mahasiswa?success=Mahasiswa+berhasil+ditambahkan")
}

func MahasiswaUpdate(c *gin.Context) {
	id := c.Param("id")
	nim, _ := strconv.Atoi(c.PostForm("nim"))
	nama := c.PostForm("nama_mahasiswa")
	tingkat := c.PostForm("tingkat")
	nomorKelas := c.PostForm("nomor_kelas")

	config.DB.Model(&models.Mahasiswa{}).Where("id = ?", id).Updates(models.Mahasiswa{
		NIM:           nim,
		NamaMahasiswa: nama,
		Tingkat:       tingkat,
		NomorKelas:    nomorKelas,
	})

	c.Redirect(http.StatusFound, "/mahasiswa?success=Data+mahasiswa+berhasil+diperbarui")
}

func MahasiswaDelete(c *gin.Context) {
	id := c.Param("id")
	config.DB.Where("mahasiswa_id = ?", id).Delete(&models.Absensi{})
	config.DB.Delete(&models.Mahasiswa{}, id)

	c.Redirect(http.StatusFound, "/mahasiswa?success=Mahasiswa+berhasil+dihapus")
}

// ==================== 4. INPUT DAN REKAP ABSENSI ====================

func AbsensiPage(c *gin.Context) {
	userName, _ := c.Cookie("user_name")
	tingkat := c.DefaultQuery("tingkat", "25")
	nomorKelas := c.DefaultQuery("nomor_kelas", "01")
	tanggal := c.DefaultQuery("tanggal", time.Now().Format("2006-01-02"))

	var mahasiswas []models.Mahasiswa
	config.DB.Where("tingkat = ? AND nomor_kelas = ?", tingkat, nomorKelas).
		Order("nim asc").Find(&mahasiswas)

	var rekapList []models.Absensi
	config.DB.Preload("Mahasiswa").Preload("User").
		Joins("JOIN mahasiswa ON mahasiswa.id = absensi.mahasiswa_id").
		Where("DATE(absensi.tanggal) = ? AND mahasiswa.tingkat = ? AND mahasiswa.nomor_kelas = ?", tanggal, tingkat, nomorKelas).
		Find(&rekapList)

	c.HTML(http.StatusOK, "absensi.html", gin.H{
		"UserName":   userName,
		"Tingkat":    tingkat,
		"NomorKelas": nomorKelas,
		"Tanggal":    tanggal,
		"Mahasiswas": mahasiswas,
		"RekapList":  rekapList,
		"Success":    c.Query("success"),
	})
}

func AbsensiSubmit(c *gin.Context) {
	userIDStr, _ := c.Cookie("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	tingkat := c.PostForm("tingkat")
	nomorKelas := c.PostForm("nomor_kelas")
	tanggalStr := c.PostForm("tanggal")
	mahasiswaIDs := c.PostFormArray("mahasiswa_id[]")
	now := time.Now()
	parsedDate, err := time.ParseInLocation("2006-01-02", tanggalStr, now.Location())
	var waktuAbsen time.Time
	if err == nil {
		waktuAbsen = time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(),
			now.Hour(), now.Minute(), now.Second(), 0, now.Location())
	} else {
		waktuAbsen = now
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		for _, mhsIDStr := range mahasiswaIDs {
			mhsID, _ := strconv.Atoi(mhsIDStr)
			ket := c.PostForm("keterangan_" + mhsIDStr)
			if ket == "" {
				ket = "Hadir"
			}

			tx.Where("mahasiswa_id = ? AND DATE(tanggal) = ?", mhsID, tanggalStr).Delete(&models.Absensi{})

			absen := models.Absensi{
				UserID:      uint(userID),
				MahasiswaID: uint(mhsID),
				Tanggal:     waktuAbsen,
				Keterangan:  ket,
			}
			if err := tx.Create(&absen).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.Redirect(http.StatusFound, "/absensi?error=Gagal+menyimpan+absensi")
		return
	}

	c.Redirect(http.StatusFound, "/absensi?tingkat="+tingkat+"&nomor_kelas="+nomorKelas+"&tanggal="+tanggalStr+"&success=Absensi+berhasil+disimpan")
}