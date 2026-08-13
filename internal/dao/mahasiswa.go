package dao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"lamda-backend/internal/model"
	"lamda-backend/umume"
)

type Mahasiswa struct{ pool *pgxpool.Pool }

func NewMahasiswa(pool *pgxpool.Pool) *Mahasiswa { return &Mahasiswa{pool} }

const mhsSelect = `SELECT m.id, m.nama, m.umur, m.nim, m.tgl_lahir, m.alamat, m.id_jurusan,
	j.nama_jurusan, j.fakultas, j.jenjang
FROM db_akademik_lamda_test.mahasiswa m
JOIN db_akademik_lamda_test.jurusan j ON j.id_jurusan = m.id_jurusan`

func scanMahasiswa(r row) (model.Mahasiswa, error) {
	var m model.Mahasiswa
	err := r.Scan(&m.ID, &m.Nama, &m.Umur, &m.Nim, &m.TglLahir, &m.Alamat, &m.IDJurusan,
		&m.NamaJurusan, &m.Fakultas, &m.Jenjang)
	return m, mapPgError(err)
}

func (d *Mahasiswa) List(ctx context.Context, q string, page, limit int) ([]model.Mahasiswa, int64, error) {
	where, args := "", []any{}
	if q != "" {
		where = ` WHERE (m.nama ILIKE '%' || $1 || '%' OR m.nim ILIKE '%' || $1 || '%')`
		args = append(args, q)
	}

	var total int64
	if err := d.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM db_akademik_lamda_test.mahasiswa m`+where, args...).Scan(&total); err != nil {
		return nil, 0, mapPgError(err)
	}

	n := len(args) + 1
	query := mhsSelect + where + fmt.Sprintf(` ORDER BY m.id LIMIT $%d OFFSET $%d`, n, n+1)
	rows, err := d.pool.Query(ctx, query, append(args, limit, (page-1)*limit)...)
	if err != nil {
		return nil, 0, mapPgError(err)
	}
	defer rows.Close()

	out := []model.Mahasiswa{}
	for rows.Next() {
		m, err := scanMahasiswa(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

func (d *Mahasiswa) GetByID(ctx context.Context, id int32) (model.Mahasiswa, error) {
	return scanMahasiswa(d.pool.QueryRow(ctx, mhsSelect+` WHERE m.id=$1`, id))
}

func (d *Mahasiswa) Create(ctx context.Context, m model.Mahasiswa) (model.Mahasiswa, error) {
	var id int32
	err := d.pool.QueryRow(ctx,
		`INSERT INTO db_akademik_lamda_test.mahasiswa (nama, umur, nim, tgl_lahir, alamat, id_jurusan)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		m.Nama, m.Umur, m.Nim, m.TglLahir, m.Alamat, m.IDJurusan).Scan(&id)
	if err != nil {
		return m, mapPgError(err)
	}
	return d.GetByID(ctx, id)
}

func (d *Mahasiswa) Update(ctx context.Context, m model.Mahasiswa) (model.Mahasiswa, error) {
	err := d.pool.QueryRow(ctx,
		`UPDATE db_akademik_lamda_test.mahasiswa
		 SET nama=$2, umur=$3, nim=$4, tgl_lahir=$5, alamat=$6, id_jurusan=$7
		 WHERE id=$1 RETURNING id`,
		m.ID, m.Nama, m.Umur, m.Nim, m.TglLahir, m.Alamat, m.IDJurusan).Scan(&m.ID)
	if err != nil {
		return m, mapPgError(err)
	}
	return d.GetByID(ctx, m.ID)
}

func (d *Mahasiswa) Delete(ctx context.Context, id int32) error {
	tag, err := d.pool.Exec(ctx, `DELETE FROM db_akademik_lamda_test.mahasiswa WHERE id=$1`, id)
	if err != nil {
		return mapPgError(err)
	}
	if tag.RowsAffected() == 0 {
		return umume.ErrNotFound
	}
	return nil
}