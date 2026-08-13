package service

import (
	"context"

	"lamda-backend/internal/dao"
	"lamda-backend/internal/dto"
	"lamda-backend/internal/model"
	"lamda-backend/umume"
)

type Jurusan struct{ dao *dao.Jurusan }

func NewJurusan(d *dao.Jurusan) *Jurusan { return &Jurusan{d} }

func (s *Jurusan) List(ctx context.Context, q string) ([]dto.JurusanResponse, error) {
	ms, err := s.dao.List(ctx, q)
	return dto.JurusanListFromModel(ms), err
}

func (s *Jurusan) Get(ctx context.Context, id int32) (dto.JurusanResponse, error) {
	m, err := s.dao.GetByID(ctx, id)
	return dto.JurusanFromModel(m), err
}

func (s *Jurusan) Create(ctx context.Context, req dto.JurusanRequest) (dto.JurusanResponse, []umume.FieldError, error) {
	if fields := req.Validate(); len(fields) > 0 {
		return dto.JurusanResponse{}, fields, umume.ErrValidation
	}
	m, err := s.dao.Create(ctx, model.Jurusan{NamaJurusan: req.NamaJurusan, Fakultas: req.Fakultas, Jenjang: req.Jenjang})
	return dto.JurusanFromModel(m), nil, err
}

func (s *Jurusan) Update(ctx context.Context, id int32, req dto.JurusanRequest) (dto.JurusanResponse, []umume.FieldError, error) {
	if fields := req.Validate(); len(fields) > 0 {
		return dto.JurusanResponse{}, fields, umume.ErrValidation
	}
	m, err := s.dao.Update(ctx, model.Jurusan{IDJurusan: id, NamaJurusan: req.NamaJurusan, Fakultas: req.Fakultas, Jenjang: req.Jenjang})
	return dto.JurusanFromModel(m), nil, err
}

func (s *Jurusan) Delete(ctx context.Context, id int32) error { return s.dao.Delete(ctx, id) }