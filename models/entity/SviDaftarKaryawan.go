package entity

import "time"

type SviDaftarKaryawan struct {
	Id                  int       `gorm:"column:id;primaryKey;autoIncrement;not null" json:"id"`
	Nama                string    `gorm:"column:nama" json:"nama"`
	Nip                 string    `gorm:"column:nip;unique;not null" json:"nip"`
	Nik                 string    `gorm:"column:nik" json:"nik"`
	TglLahir            time.Time `gorm:"column:tgl_lahir;type:date" json:"tglLahir"`
	AlamatKtp           string    `gorm:"column:alamat_ktp" json:"alamatKtp"`
	AlamatTempatTinggal string    `gorm:"column:alamat_tempat_tinggal" json:"alamatTempatTinggal"`
	StatusPernikahan    string    `gorm:"column:status_pernikahan" json:"statusPernikahan"`
	Agama               string    `gorm:"column:agama" json:"agama"`
	JenjangPendidikan   string    `gorm:"column:jenjang_pendidikan" json:"jenjangPendidikan"`
	Jurusan             string    `gorm:"column:jurusan" json:"jurusan"`
	Universitas         string    `gorm:"column:universitas" json:"universitas"`
	Role                string    `gorm:"column:role" json:"role"`
	StatusKaryawan      string    `gorm:"column:status_karyawan" json:"statusKaryawan"`
	CreatedAt           time.Time `gorm:"column:created_at;type:timestamp" json:"createdAt"`
}

func (SviDaftarKaryawan) TableName() string {
	return "sim.SVI_Daftar_Karyawan"
}
