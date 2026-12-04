package models

import "time"

// 1. Tabel users 
type User struct {
	ID        uint      `gorm:"primaryKey"`
	NamaUser  string    `gorm:"column:nama_users;type:varchar(255);not null"`
	NIDN      int64     `gorm:"column:nidn;type:bigint;uniqueIndex;not null"`
	Email     string    `gorm:"column:email;type:varchar(255);uniqueIndex;not null"`
	Password  string    `gorm:"column:password;type:varchar(255);not null"`
	CreatedAt time.Time
}

// 2. Tabel mahasiswa
type Mahasiswa struct {
	ID            uint   `gorm:"primaryKey"`
	NamaMahasiswa string `gorm:"column:nama_mahasiswa;type:varchar(255);not null"`
	NIM           int    `gorm:"column:nim;type:int;uniqueIndex;not null"`
	Tingkat       string `gorm:"column:tingkat;type:enum('23','24','25','26');not null"`
	NomorKelas    string `gorm:"column:nomor_kelas;type:enum('01','02','03','04','05');not null"`
}

func (Mahasiswa) TableName() string {
	return "mahasiswa"
}

// 3. Tabel absensi 
type Absensi struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint      `gorm:"column:user_id;not null"`
	User        User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	MahasiswaID uint      `gorm:"column:mahasiswa_id;not null"`
	Mahasiswa   Mahasiswa `gorm:"foreignKey:MahasiswaID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Tanggal     time.Time `gorm:"column:tanggal;type:datetime;not null"`
	Keterangan  string    `gorm:"column:keterangan;type:enum('Hadir','Izin','Sakit','Alfa');not null"`
}

func (Absensi) TableName() string {
	return "absensi"
}