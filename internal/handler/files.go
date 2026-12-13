package handler

import (
	"errors"
	"fmt"
	"net/http"

	"cloud-storage-exp/internal/storage"
)

// Upload stores the multipart field "file".
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUpload())
	if err := r.ParseMultipartForm(h.maxUpload()); err != nil {
		if tooLarge(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "file is too large")
			return
		}
		writeError(w, http.StatusBadRequest, "expected a multipart form with a file field")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file field is required")
		return
	}
	defer file.Close()

	name, size, err := h.Store.Save(header.Filename, file)
	if errors.Is(err, storage.ErrInvalidName) {
		writeError(w, http.StatusBadRequest, "invalid file name")
		return
	}
	if err != nil {
		h.log().Error("upload", "err", err)
		writeError(w, http.StatusInternalServerError, "could not store file")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"name": name,
		"size": size,
	})
}

// Download streams the object named by the "name" query parameter.
func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	f, err := h.Store.Open(r.URL.Query().Get("name"))
	if errors.Is(err, storage.ErrInvalidName) {
		writeError(w, http.StatusBadRequest, "invalid file name")
		return
	}
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if err != nil {
		h.log().Error("download", "err", err)
		writeError(w, http.StatusInternalServerError, "could not open file")
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		h.log().Error("download stat", "err", err)
		writeError(w, http.StatusInternalServerError, "could not open file")
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", info.Name()))
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
