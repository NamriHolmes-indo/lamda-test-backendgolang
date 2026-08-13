package dto

import (
	"lamda-backend/internal/model"
	"lamda-backend/umume"
)

type JurusanRequest struct {
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

func (r *JurusanRequest) Validate() []umume.FieldError {
	var errs []umume.FieldError
	if r.NamaJurusan == "" {
		errs = append(errs, umume.FieldError{Field: "nama_jurusan", Message: "wajib diisi"})
	}
	if r.Fakultas == "" {
		errs = append(errs, umume.FieldError{Field: "fakultas", Message: "wajib diisi"})
	}
	if r.Jenjang == "" {
		errs = append(errs, umume.FieldError{Field: "jenjang", Message: "wajib diisi"})
	}
	return errs
}

type JurusanResponse struct {
	IDJurusan   int32  `json:"id_jurusan"`
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

func JurusanFromModel(m model.Jurusan) JurusanResponse {
	return JurusanResponse{IDJurusan: m.IDJurusan, NamaJurusan: m.NamaJurusan, Fakultas: m.Fakultas, Jenjang: m.Jenjang}
}

func JurusanListFromModel(ms []model.Jurusan) []JurusanResponse {
	out := make([]JurusanResponse, 0, len(ms))
	for _, m := range ms {
		out = append(out, JurusanFromModel(m))
	}
	return out
}