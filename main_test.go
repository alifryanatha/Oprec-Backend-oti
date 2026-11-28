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

	_ = os.Setenv("DB_DRIVER", "sqlite")
	_ = os.Setenv("DATABASE_URL", ":memory:")
	_ = os.Setenv("ADMIN_EMAIL", "admin@mail.com")
	_ = os.Setenv("ADMIN_PASSWORD", "admin12345")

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

	// 1. Health Check
	w := sendRequest(r, http.MethodGet, "/health", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("health check gagal: %d", w.Code)
	}

	// 2. Register User A & User B
	w = sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Budi",
		"email":    "budi@mail.com",
		"password": "password123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register Budi gagal: %d %s", w.Code, w.Body.String())
	}

	w = sendRequest(r, http.MethodPost, "/api/auth/register", map[string]string{
		"name":     "Siti",
		"email":    "siti@mail.com",
		"password": "password123",
	}, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register Siti gagal: %d", w.Code)
	}

	// 3. Login Budi, Siti, dan Admin
	loginAndGetToken := func(email, password string) string {
		res := sendRequest(r, http.MethodPost, "/api/auth/login", map[string]string{
			"email":    email,
			"password": password,
		}, "")
		if res.Code != http.StatusOK {
			t.Fatalf("login %s gagal: %d %s", email, res.Code, res.Body.String())
		}
		var body struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(res.Body.Bytes(), &body)
		return body.Token
	}

	tokenBudi := loginAndGetToken("budi@mail.com", "password123")
	tokenSiti := loginAndGetToken("siti@mail.com", "password123")
	tokenAdmin := loginAndGetToken("admin@mail.com", "admin12345")

	// 4. Budi buat Item (ID = 1)
	w = sendRequest(r, http.MethodPost, "/api/items", map[string]string{
		"title":       "Belajar Golang Dasar",
		"description": "Latihan bikin REST API",
		"status":      "pending",
	}, tokenBudi)
	if w.Code != http.StatusCreated {
		t.Fatalf("create item gagal: %d %s", w.Code, w.Body.String())
	}

	// 5. Cek Authorization (Siti tidak boleh akses/hapus item milik Budi -> 403)
	if res := sendRequest(r, http.MethodGet, "/api/items/1", nil, tokenSiti); res.Code != http.StatusForbidden {
		t.Fatalf("harusnya 403 saat Siti baca item Budi, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodDelete, "/api/items/1", nil, tokenSiti); res.Code != http.StatusForbidden {
		t.Fatalf("harusnya 403 saat Siti hapus item Budi, dapat: %d", res.Code)
	}

	// 6. Cek Anti SQL Injection pada parameter search
	sqli := url.QueryEscape("' OR '1'='1")
	w = sendRequest(r, http.MethodGet, "/api/items?search="+sqli, nil, tokenSiti)
	if w.Code != http.StatusOK {
		t.Fatalf("request SQLi gagal: %d", w.Code)
	}
	var listResp struct {
		Data []interface{} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	if len(listResp.Data) != 0 {
		t.Fatalf("SQL Injection bocor! Siti seharusnya dapat 0 item, tapi dapat %d", len(listResp.Data))
	}

	// 7. Budi update & hapus item miliknya sendiri -> 200 OK
	if res := sendRequest(r, http.MethodPut, "/api/items/1", map[string]string{"status": "done"}, tokenBudi); res.Code != http.StatusOK {
		t.Fatalf("update item Budi gagal: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodDelete, "/api/items/1", nil, tokenBudi); res.Code != http.StatusOK {
		t.Fatalf("delete item Budi gagal: %d", res.Code)
	}

	// 8. Cek RBAC Admin (/api/admin/users)
	if res := sendRequest(r, http.MethodGet, "/api/admin/users", nil, tokenBudi); res.Code != http.StatusForbidden {
		t.Fatalf("user biasa harusnya 403 di endpoint admin, dapat: %d", res.Code)
	}
	if res := sendRequest(r, http.MethodGet, "/api/admin/users", nil, tokenAdmin); res.Code != http.StatusOK {
		t.Fatalf("admin harusnya 200 di endpoint admin, dapat: %d", res.Code)
	}
}
