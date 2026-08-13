package service

import (
	"context"
	"math"

	"lamda-backend/internal/dao"
	"lamda-backend/internal/dto"
	"lamda-backend/umume"
)

type Mahasiswa struct{ dao *dao.Mahasiswa }

func NewMahasiswa(d *dao.Mahasiswa) *Mahasiswa { return &Mahasiswa{d} }

func (s *Mahasiswa) List(ctx context.Context, q string, page, limit int) ([]dto.MahasiswaResponse, *umume.Meta, error) {
	ms, total, err := s.dao.List(ctx, q, page, limit)
	if err != nil {
		return nil, nil, err
	}
	meta := &umume.Meta{
		Page: page, Limit: limit, Total: total,
		TotalPages: int(math.Ceil(float64(total) / float64(limit))),
	}
	return dto.MahasiswaListFromModel(ms), meta, nil
}

func (s *Mahasiswa) Get(ctx context.Context, id int32) (dto.MahasiswaResponse, error) {
	m, err := s.dao.GetByID(ctx, id)
	return dto.MahasiswaFromModel(m), err
}

func (s *Mahasiswa) Create(ctx context.Context, req dto.MahasiswaRequest) (dto.MahasiswaResponse, []umume.FieldError, error) {
	if fields := req.Validate(); len(fields) > 0 {
		return dto.MahasiswaResponse{}, fields, umume.ErrValidation
	}
	m, err := req.ToModel()
	if err != nil {
		return dto.MahasiswaResponse{}, []umume.FieldError{{Field: "tgl_lahir", Message: "format YYYY-MM-DD"}}, umume.ErrValidation
	}
	created, err := s.dao.Create(ctx, m)
	return dto.MahasiswaFromModel(created), nil, err
}

func (s *Mahasiswa) Update(ctx context.Context, id int32, req dto.MahasiswaRequest) (dto.MahasiswaResponse, []umume.FieldError, error) {
	if fields := req.Validate(); len(fields) > 0 {
		return dto.MahasiswaResponse{}, fields, umume.ErrValidation
	}
	m, err := req.ToModel()
	if err != nil {
		return dto.MahasiswaResponse{}, []umume.FieldError{{Field: "tgl_lahir", Message: "format YYYY-MM-DD"}}, umume.ErrValidation
	}
	m.ID = id
	updated, err := s.dao.Update(ctx, m)
	return dto.MahasiswaFromModel(updated), nil, err
}

func (s *Mahasiswa) Delete(ctx context.Context, id int32) error { return s.dao.Delete(ctx, id) }