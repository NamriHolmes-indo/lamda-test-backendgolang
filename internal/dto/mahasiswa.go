package dto

import (
	"time"

	"lamda-backend/internal/model"
	"lamda-backend/umume"
)

type MahasiswaRequest struct {
	Nama      string `json:"nama"`
	Umur      int32  `json:"umur"`
	Nim       string `json:"nim"`
	TglLahir  string `json:"tgl_lahir"` // YYYY-MM-DD
	Alamat    string `json:"alamat"`
	IDJurusan int32  `json:"id_jurusan"`
}

func (r *MahasiswaRequest) Validate() []umume.FieldError {
	var errs []umume.FieldError
	if r.Nama == "" {
		errs = append(errs, umume.FieldError{Field: "nama", Message: "wajib diisi"})
	}
	if r.Nim == "" || len(r.Nim) > 20 {
		errs = append(errs, umume.FieldError{Field: "nim", Message: "wajib diisi, maks 20 karakter"})
	}
	if r.Umur <= 0 || r.Umur > 100 {
		errs = append(errs, umume.FieldError{Field: "umur", Message: "wajib 1-100"})
	}
	if _, err := time.Parse(time.DateOnly, r.TglLahir); err != nil {
		errs = append(errs, umume.FieldError{Field: "tgl_lahir", Message: "format YYYY-MM-DD"})
	}
	if r.IDJurusan <= 0 {
		errs = append(errs, umume.FieldError{Field: "id_jurusan", Message: "wajib diisi"})
	}
	return errs
}

func (r *MahasiswaRequest) ToModel() (model.Mahasiswa, error) {
	tgl, err := time.Parse(time.DateOnly, r.TglLahir)
	if err != nil {
		return model.Mahasiswa{}, err
	}
	return model.Mahasiswa{
		Nama: r.Nama, Umur: r.Umur, Nim: r.Nim,
		TglLahir: tgl, Alamat: r.Alamat, IDJurusan: r.IDJurusan,
	}, nil
}

type MahasiswaResponse struct {
	ID          int32  `json:"id"`
	Nama        string `json:"nama"`
	Umur        int32  `json:"umur"`
	Nim         string `json:"nim"`
	TglLahir    string `json:"tgl_lahir"`
	Alamat      string `json:"alamat"`
	IDJurusan   int32  `json:"id_jurusan"`
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

func MahasiswaFromModel(m model.Mahasiswa) MahasiswaResponse {
	return MahasiswaResponse{
		ID: m.ID, Nama: m.Nama, Umur: m.Umur, Nim: m.Nim,
		TglLahir: m.TglLahir.Format(time.DateOnly), Alamat: m.Alamat,
		IDJurusan: m.IDJurusan, NamaJurusan: m.NamaJurusan,
		Fakultas: m.Fakultas, Jenjang: m.Jenjang,
	}
}

func MahasiswaListFromModel(ms []model.Mahasiswa) []MahasiswaResponse {
	out := make([]MahasiswaResponse, 0, len(ms))
	for _, m := range ms {
		out = append(out, MahasiswaFromModel(m))
	}
	return out
}