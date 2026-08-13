package model

import "time"

type Jurusan struct {
	IDJurusan   int32
	NamaJurusan string
	Fakultas    string
	Jenjang     string
}

type Mahasiswa struct {
	ID        int32
	Nama      string
	Umur      int32
	Nim       string
	TglLahir  time.Time
	Alamat    string
	IDJurusan int32

	// hasil join, untuk list/detail
	NamaJurusan string
	Fakultas    string
	Jenjang     string
}