package dao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"lamda-backend/internal/model"
	"lamda-backend/umume"
)

type Jurusan struct{ pool *pgxpool.Pool }

func NewJurusan(pool *pgxpool.Pool) *Jurusan { return &Jurusan{pool} }

const jurSelect = `SELECT id_jurusan, nama_jurusan, fakultas, jenjang
FROM db_akademik_lamda_test.jurusan`

func scanJurusan(r row) (model.Jurusan, error) {
	var m model.Jurusan
	err := r.Scan(&m.IDJurusan, &m.NamaJurusan, &m.Fakultas, &m.Jenjang)
	return m, mapPgError(err)
}

func (d *Jurusan) List(ctx context.Context, q string) ([]model.Jurusan, error) {
	query, args := jurSelect, []any{}
	if q != "" {
		query += ` WHERE nama_jurusan ILIKE '%' || $1 || '%' OR fakultas ILIKE '%' || $1 || '%'`
		args = append(args, q)
	}
	rows, err := d.pool.Query(ctx, query+` ORDER BY nama_jurusan`, args...)
	if err != nil {
		return nil, mapPgError(err)
	}
	defer rows.Close()

	out := []model.Jurusan{}
	for rows.Next() {
		m, err := scanJurusan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (d *Jurusan) GetByID(ctx context.Context, id int32) (model.Jurusan, error) {
	return scanJurusan(d.pool.QueryRow(ctx, jurSelect+` WHERE id_jurusan=$1`, id))
}

func (d *Jurusan) Create(ctx context.Context, m model.Jurusan) (model.Jurusan, error) {
	err := d.pool.QueryRow(ctx,
		`INSERT INTO db_akademik_lamda_test.jurusan (nama_jurusan, fakultas, jenjang)
		 VALUES ($1,$2,$3) RETURNING id_jurusan`,
		m.NamaJurusan, m.Fakultas, m.Jenjang).Scan(&m.IDJurusan)
	return m, mapPgError(err)
}

func (d *Jurusan) Update(ctx context.Context, m model.Jurusan) (model.Jurusan, error) {
	err := d.pool.QueryRow(ctx,
		`UPDATE db_akademik_lamda_test.jurusan
		 SET nama_jurusan=$2, fakultas=$3, jenjang=$4 WHERE id_jurusan=$1 RETURNING id_jurusan`,
		m.IDJurusan, m.NamaJurusan, m.Fakultas, m.Jenjang).Scan(&m.IDJurusan)
	if err != nil {
		return m, mapPgError(err)
	}
	return m, nil
}

func (d *Jurusan) Delete(ctx context.Context, id int32) error {
	var used int
	if err := d.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM db_akademik_lamda_test.mahasiswa WHERE id_jurusan=$1`, id).Scan(&used); err != nil {
		return mapPgError(err)
	}
	if used > 0 {
		return fmt.Errorf("%w: masih ada mahasiswa terdaftar", umume.ErrConflict)
	}
	tag, err := d.pool.Exec(ctx, `DELETE FROM db_akademik_lamda_test.jurusan WHERE id_jurusan=$1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return umume.ErrNotFound
	}
	return nil
}