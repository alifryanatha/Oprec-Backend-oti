package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"oprec-backend-oti/config"
)

func setupTestServer(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	if err := os.Setenv("DB_DRIVER", "sqlite"); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("DATABASE_URL", ":memory:"); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("ADMIN_EMAIL", "admin@mail.com"); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("ADMIN_PASSWORD", "admin12345"); err != nil {
		t.Fatal(err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		t.Fatalf("gagal inisialisasi test db: %v", err)
	}

	return SetupRouter(db, "test-jwt-secret")
}

func sendRequest(r *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthCRUDAndSecurity(t *testing.T) {
	r := setupTestServer(t)

	if w := sendRequest(r, http.MethodGet, "/health", nil, ""); w.Code != http.StatusOK {
		t.Fatalf("health check gagal: %d", w.Code)
	}

	if w := sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Budi",
		"email":    "invalid-email",
		"password": "123",
	}, ""); w.Code != http.StatusBadRequest {
		t.Fatalf("validasi input seharusnya 400, dapat: %d", w.Code)
	}

	w := sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Budi",
		"email":    "budi@mail.com",
		"password": "password123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register Budi gagal: %d %s", w.Code, w.Body.String())
	}

	if w := sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Budi Duplikat",
		"email":    "budi@mail.com",
		"password": "password123",
	}, ""); w.Code != http.StatusConflict {
		t.Fatalf("email duplikat seharusnya 409 Conflict, dapat: %d", w.Code)
	}

	w = sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Siti",
		"email":    "siti@mail.com",
		"password": "password123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register Siti gagal: %d", w.Code)
	}

	loginAndGetToken := func(email, password string) string {
		res := sendRequest(r, http.MethodPost, "/api/auth/login", map[string]string{
			"email":    email,
			"password": password,
		}, "")
		if res.Code != http.StatusOK {
			t.Fatalf("login %s gagal: %d %s", email, res.Code, res.Body.String())
		}
		var body struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal decode login response: %v", err)
		}
		return body.Data.Token
	}

	tokenBudi := loginAndGetToken("budi@mail.com", "password123")
	tokenSiti := loginAndGetToken("siti@mail.com", "password123")
	tokenAdmin := loginAndGetToken("admin@mail.com", "admin12345")

	w = sendRequest(r, http.MethodPost, "/api/items", map[string]string{
		"title":       "Belajar Golang Dasar",
		"description": "Latihan bikin REST API",
		"status":      "pending",
	}, tokenBudi)
	if w.Code != http.StatusCreated {
		t.Fatalf("create item gagal: %d %s", w.Code, w.Body.String())
	}

	if res := sendRequest(r, http.MethodGet, "/api/items/999", nil, tokenBudi); res.Code != http.StatusNotFound {
		t.Fatalf("item tidak ada seharusnya 404, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodGet, "/api/items/abc", nil, tokenBudi); res.Code != http.StatusBadRequest {
		t.Fatalf("id bukan angka seharusnya 400, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodGet, "/api/items/1", nil, tokenSiti); res.Code != http.StatusForbidden {
		t.Fatalf("harusnya 403 saat Siti baca item Budi, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodDelete, "/api/items/1", nil, tokenSiti); res.Code != http.StatusForbidden {
		t.Fatalf("harusnya 403 saat Siti hapus item Budi, dapat: %d", res.Code)
	}

	sqli := url.QueryEscape("' OR '1'='1")
	w = sendRequest(r, http.MethodGet, "/api/items?search="+sqli, nil, tokenSiti)
	if w.Code != http.StatusOK {
		t.Fatalf("request SQLi gagal: %d", w.Code)
	}
	var listResp struct {
		Data []interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("gagal decode list response: %v", err)
	}
	if len(listResp.Data) != 0 {
		t.Fatalf("SQL Injection bocor! Siti seharusnya dapat 0 item, tapi dapat %d", len(listResp.Data))
	}

	if res := sendRequest(r, http.MethodPut, "/api/items/1", map[string]string{"status": "done"}, tokenBudi); res.Code != http.StatusOK {
		t.Fatalf("update item Budi gagal: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodDelete, "/api/items/1", nil, tokenBudi); res.Code != http.StatusOK {
		t.Fatalf("delete item Budi gagal: %d", res.Code)
	}

	if res := sendRequest(r, http.MethodGet, "/api/admin/users", nil, tokenBudi); res.Code != http.StatusForbidden {
		t.Fatalf("user biasa harusnya 403 di endpoint admin, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodGet, "/api/admin/users", nil, tokenAdmin); res.Code != http.StatusOK {
		t.Fatalf("admin harusnya 200 di endpoint admin, dapat: %d", res.Code)
	}
}
