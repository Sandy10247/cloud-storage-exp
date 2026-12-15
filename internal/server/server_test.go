package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloud-storage-exp/internal/config"
	"cloud-storage-exp/internal/storage"
)

func TestAPI(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	api := Routes(config.Config{Version: "test", MaxUpload: 1 << 20}, store, nil)

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("hello storage")); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}

	upload := httptest.NewRequest(http.MethodPost, "/upload-file", &body)
	upload.Header.Set("Content-Type", form.FormDataContentType())
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, upload)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var created struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Name != "hello.txt" || created.Size != int64(len("hello storage")) {
		t.Fatalf("created = %+v", created)
	}

	download := httptest.NewRequest(http.MethodGet, "/download-file?name=hello.txt", nil)
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, download)
	if rec.Code != http.StatusOK {
		t.Fatalf("download status = %d, body = %s", rec.Code, rec.Body.String())
	}
	got, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello storage" {
		t.Fatalf("download body = %q", got)
	}

	missing := httptest.NewRequest(http.MethodGet, "/download-file?name=missing.txt", nil)
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, missing)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", rec.Code)
	}

	escape := httptest.NewRequest(http.MethodGet, "/download-file?name=../secret", nil)
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, escape)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("escape status = %d", rec.Code)
	}

	for _, path := range []string{"/health", "/Heath"} {
		health := httptest.NewRequest(http.MethodGet, path, nil)
		rec = httptest.NewRecorder()
		api.ServeHTTP(rec, health)
		if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"status":"ok"`)) {
			t.Fatalf("%s = %d %s", path, rec.Code, rec.Body.String())
		}
	}

	version := httptest.NewRequest(http.MethodGet, "/version", nil)
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, version)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"version":"test"`)) {
		t.Fatalf("version = %d %s", rec.Code, rec.Body.String())
	}

	var big bytes.Buffer
	bigForm := multipart.NewWriter(&big)
	bigPart, err := bigForm.CreateFormFile("file", "big.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bigPart.Write(bytes.Repeat([]byte("x"), 2<<20)); err != nil {
		t.Fatal(err)
	}
	if err := bigForm.Close(); err != nil {
		t.Fatal(err)
	}
	over := httptest.NewRequest(http.MethodPost, "/upload-file", &big)
	over.Header.Set("Content-Type", bigForm.FormDataContentType())
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, over)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d, body = %s", rec.Code, rec.Body.String())
	}

	wrong := httptest.NewRequest(http.MethodGet, "/upload-file", nil)
	rec = httptest.NewRecorder()
	api.ServeHTTP(rec, wrong)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status = %d", rec.Code)
	}
}
