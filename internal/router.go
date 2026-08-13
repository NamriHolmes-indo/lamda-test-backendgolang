package internal

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"lamda-backend/internal/dto"
	"lamda-backend/internal/service"
	"lamda-backend/umume"
)


type Router struct {
	Mhs *service.Mahasiswa
	Jur *service.Jurusan
}

func NewRouter(mhs *service.Mahasiswa, jur *service.Jurusan, corsOrigin string) http.Handler {
	rt := &Router{Mhs: mhs, Jur: jur}
	r := chi.NewRouter()

	r.Use(umume.RequestID)
	r.Use(umume.Logger)
	r.Use(umume.Recover)
	r.Use(umume.Timeout(10 * time.Second))
	r.Use(umume.CORS(corsOrigin))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		umume.OK(w, http.StatusOK, "ok", map[string]string{"status": "up"}, nil)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/mahasiswa", func(r chi.Router) {
			r.Get("/", rt.listMahasiswa)
			r.Post("/", rt.createMahasiswa)
			r.Get("/{id}", rt.getMahasiswa)
			r.Put("/{id}", rt.updateMahasiswa)
			r.Delete("/{id}", rt.deleteMahasiswa)
		})
		r.Route("/jurusan", func(r chi.Router) {
			r.Get("/", rt.listJurusan)
			r.Post("/", rt.createJurusan)
			r.Get("/{id}", rt.getJurusan)
			r.Put("/{id}", rt.updateJurusan)
			r.Delete("/{id}", rt.deleteJurusan)
		})
	})
	return r
}

// --- helper ---

func atoiDef(s string, def, max int) int {
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 {
		return def
	}
	if max > 0 && v > max {
		return max
	}
	return v
}

func idParam(r *http.Request) (int32, bool) {
	v, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || v < 1 {
		return 0, false
	}
	return int32(v), true
}

// --- handler mahasiswa (tipis) ---

func (rt *Router) listMahasiswa(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := atoiDef(q.Get("page"), 1, 0), atoiDef(q.Get("limit"), 10, 100)
	data, meta, err := rt.Mhs.List(r.Context(), q.Get("search"), page, limit)
	if err != nil {
		umume.Fail(w, err)
		return
	}
	umume.OK(w, http.StatusOK, "ok", data, meta)
}

func (rt *Router) createMahasiswa(w http.ResponseWriter, r *http.Request) {
	var req dto.MahasiswaRequest
	if err := decode(r, &req); err != nil {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "body", Message: "format JSON tidak valid"})
		return
	}
	resp, fields, err := rt.Mhs.Create(r.Context(), req)
	if err != nil {
		umume.Fail(w, err, fields...)
		return
	}
	umume.OK(w, http.StatusCreated, "mahasiswa dibuat", resp, nil)
}

func (rt *Router) getMahasiswa(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	resp, err := rt.Mhs.Get(r.Context(), id)
	if err != nil {
		umume.Fail(w, err)
		return
	}
	umume.OK(w, http.StatusOK, "ok", resp, nil)
}

func (rt *Router) updateMahasiswa(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	var req dto.MahasiswaRequest
	if err := decode(r, &req); err != nil {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "body", Message: "format JSON tidak valid"})
		return
	}
	resp, fields, err := rt.Mhs.Update(r.Context(), id, req)
	if err != nil {
		umume.Fail(w, err, fields...)
		return
	}
	umume.OK(w, http.StatusOK, "mahasiswa diperbarui", resp, nil)
}

func (rt *Router) deleteMahasiswa(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	if err := rt.Mhs.Delete(r.Context(), id); err != nil {
		umume.Fail(w, err)
		return
	}
	umume.NoContent(w)
}

// --- handler jurusan ---

func (rt *Router) listJurusan(w http.ResponseWriter, r *http.Request) {
	data, err := rt.Jur.List(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		umume.Fail(w, err)
		return
	}
	umume.OK(w, http.StatusOK, "ok", data, nil)
}

func (rt *Router) createJurusan(w http.ResponseWriter, r *http.Request) {
	var req dto.JurusanRequest
	if err := decode(r, &req); err != nil {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "body", Message: "format JSON tidak valid"})
		return
	}
	resp, fields, err := rt.Jur.Create(r.Context(), req)
	if err != nil {
		umume.Fail(w, err, fields...)
		return
	}
	umume.OK(w, http.StatusCreated, "jurusan dibuat", resp, nil)
}

func (rt *Router) getJurusan(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	resp, err := rt.Jur.Get(r.Context(), id)
	if err != nil {
		umume.Fail(w, err)
		return
	}
	umume.OK(w, http.StatusOK, "ok", resp, nil)
}

func (rt *Router) updateJurusan(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	var req dto.JurusanRequest
	if err := decode(r, &req); err != nil {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "body", Message: "format JSON tidak valid"})
		return
	}
	resp, fields, err := rt.Jur.Update(r.Context(), id, req)
	if err != nil {
		umume.Fail(w, err, fields...)
		return
	}
	umume.OK(w, http.StatusOK, "jurusan diperbarui", resp, nil)
}

func (rt *Router) deleteJurusan(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		umume.Fail(w, umume.ErrValidation, umume.FieldError{Field: "id", Message: "id tidak valid"})
		return
	}
	if err := rt.Jur.Delete(r.Context(), id); err != nil {
		umume.Fail(w, err)
		return
	}
	umume.NoContent(w)
}

func decode(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }