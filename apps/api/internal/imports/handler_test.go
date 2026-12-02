package imports

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
	"kony-dashboard/apps/api/internal/storage"
)

func TestHandler_UploadDownloadAndRBAC(t *testing.T) {
	repo := newFakeImportRepo()
	store := storage.NewMemoryStore()
	svc := NewService(repo, store, DefaultMaxUploadBytes)
	h := NewHandler(svc, DefaultMaxUploadBytes)

	var currentPrincipal *auth.Principal
	srv := httpserver.NewServer(httpserver.Dependencies{
		RegisterV1: func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					if currentPrincipal != nil {
						req = req.WithContext(auth.WithPrincipal(req.Context(), *currentPrincipal))
					}
					next.ServeHTTP(w, req)
				})
			})
			h.RegisterRoutes(r)
		},
	})

	validXLSX := buildTestXLSX(t, RequiredHeaders, [][]any{
		{"P-01", "I-01", "Desc", 10, "Ended", "", "Kony", "KONY-41", "1", "2026-05-01", "KONY", "Item 1"},
	}).Bytes()

	// Viewer cannot upload -> 403
	viewer := auth.Principal{UserID: uuid.New(), Role: auth.RoleViewer}
	currentPrincipal = &viewer
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "ax.xlsx")
	_, _ = part.Write(validXLSX)
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/imports", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for viewer upload, got %d", rec.Code)
	}

	// Production manager uploads -> 202
	pm := auth.Principal{UserID: uuid.New(), Role: auth.RoleProductionManager}
	currentPrincipal = &pm
	body.Reset()
	mw = multipart.NewWriter(&body)
	part, _ = mw.CreateFormFile("file", "ax.xlsx")
	_, _ = part.Write(validXLSX)
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/imports", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 for manager upload, got %d (%s)", rec.Code, rec.Body.String())
	}

	var resp struct {
		Batch ImportBatch `json:"batch"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&resp)

	// Production manager downloads original from S3 -> 200
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/imports/"+resp.Batch.ID.String()+"/file", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on original file download, got %d", rec.Code)
	}
	dlBytes, _ := io.ReadAll(rec.Body)
	if !bytes.Equal(dlBytes, validXLSX) {
		t.Fatal("downloaded file bytes do not match uploaded workbook")
	}

	// Viewer cannot download raw S3 file -> 403
	currentPrincipal = &viewer
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/imports/"+resp.Batch.ID.String()+"/file", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for viewer raw file download, got %d", rec.Code)
	}
}
