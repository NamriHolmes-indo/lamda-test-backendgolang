package dto

import "lamda-backend/umume"

type MahasiswaDoc struct {
	Status  int               `json:"status"`
	Message string            `json:"message"`
	Data    MahasiswaResponse `json:"data"`
}

type MahasiswaListDoc struct {
	Status  int                 `json:"status"`
	Message string              `json:"message"`
	Data    []MahasiswaResponse `json:"data"`
	Meta    umume.Meta          `json:"meta"`
}

type JurusanDoc struct {
	Status  int             `json:"status"`
	Message string          `json:"message"`
	Data    JurusanResponse `json:"data"`
}

type JurusanListDoc struct {
	Status  int               `json:"status"`
	Message string            `json:"message"`
	Data    []JurusanResponse `json:"data"`
}

type ErrorDoc struct {
	Status  int                `json:"status"`
	Message string             `json:"message"`
	Errors  []umume.FieldError `json:"errors"`
}