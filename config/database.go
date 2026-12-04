package config

import (
	"absensi-uas/models"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	
	dsn := "root:@tcp(127.0.0.1:3306)/db_absensi_uas?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Connection Failed!!", err)
	}

	// AutoMigrate 
	database.AutoMigrate(
		&models.User{},
		&models.Mahasiswa{},
		&models.Absensi{},
	)

	DB = database
	fmt.Println("Terhubung ke MySQL Laragon (3 Tabel: users, mahasiswa, absensi)!")

	SeedData()
}

func SeedData() {
	var count int64
	DB.Model(&models.Mahasiswa{}).Count(&count)
	if count > 0 {
		return
	}

	fmt.Println("Mengisi data awal otomatis (Seeder)...")

	
	hash, _ := bcrypt.GenerateFromPassword([]byte("widang123"), bcrypt.DefaultCost)
	admin := models.User{
		NamaUser: "Widang Mutaqqin S.Kom,  M.Kom",
		NIDN:     112233,
		Email:    "widangmutaqqin@kampus.ac.id",
		Password: string(hash),
	}
	DB.Create(&admin)

	
	dataMhs := []models.Mahasiswa{
		{NamaMahasiswa: "Yuda Aldiansyah", NIM: 110022630010, Tingkat: "26", NomorKelas: "03"},
		{NamaMahasiswa: "Bianca Permata", NIM: 2501002, Tingkat: "25", NomorKelas: "01"},
	}
	DB.Create(&dataMhs)

	fmt.Println("✅ Seeder selesai! Login")
}