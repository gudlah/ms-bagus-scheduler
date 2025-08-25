package dto

type ReqStructAddSviDaftarKaryawan struct {
	Payload []PayloadReqStructAddSviDaftarKaryawan `json:"payload"`
}

type PayloadReqStructAddSviDaftarKaryawan struct {
	Nama                string `json:"nama"`
	Nip                 string `json:"nip"`
	Nik                 string `json:"nik"`
	TglLahir            string `json:"tglLahir"`
	AlamatKtp           string `json:"alamatKtp"`
	AlamatTempatTinggal string `json:"alamatTempatTinggal"`
	StatusPernikahan    string `json:"statusPernikahan"`
	Agama               string `json:"agama"`
	JenjangPendidikan   string `json:"jenjangPendidikan"`
	Jurusan             string `json:"jurusan"`
	Universitas         string `json:"universitas"`
	Role                string `json:"role"`
	StatusKaryawan      string `json:"statusKaryawan"`
}
