package router

import (
	"bytes"
	"encoding/json"
	"github.com/gofiber/fiber/v3"
	"net/http"
	"net/http/httptest"
	"petcare/internal/config"
	"petcare/internal/model"
	"testing"
)

func setup(t *testing.T) *fiber.App {
	t.Helper()
	cfg := &config.Config{JWTSecret: "rahasia-untuk-pengujian-saja", JWTExpireHours: 1, DBDriver: "sqlite", DSN: "file:" + t.Name() + "?mode=memory&cache=shared", CORSOrigins: []string{"*"}, UploadDir: t.TempDir(), Lokasi: model.Lokasi, AdminEmail: "admin@test.local", AdminPassword: "AdminPass123", AdminNama: "Admin"}
	db, e := config.OpenDB(cfg)
	if e != nil {
		t.Fatal(e)
	}
	if e = config.Migrate(db, cfg); e != nil {
		t.Fatal(e)
	}
	return NewApp(cfg, db, t.TempDir())
}
func call(t *testing.T, app *fiber.App, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&b).Encode(body)
	}
	req := httptest.NewRequest(method, path, &b)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}
func login(t *testing.T, app *fiber.App, email, pass string) string {
	t.Helper()
	c, o := call(t, app, "POST", "/api/auth/login", "", map[string]string{"email": email, "password": pass})
	if c != http.StatusOK {
		t.Fatalf("login gagal: %d %v", c, o)
	}
	return o["data"].(map[string]any)["token"].(string)
}
func TestRoleDanAlurBooking(t *testing.T) {
	app := setup(t)
	if c, _ := call(t, app, "GET", "/api/hewan", "", nil); c != 401 {
		t.Fatalf("tanpa token harus 401, dapat %d", c)
	}
	if c, _ := call(t, app, "POST", "/api/auth/register", "", map[string]string{"nama": "Pelanggan", "email": "p@test.local", "password": "rahasia1", "role": "admin"}); c != 201 {
		t.Fatalf("registrasi gagal: %d", c)
	}
	_, out := call(t, app, "POST", "/api/auth/login", "", map[string]string{"email": "p@test.local", "password": "rahasia1"})
	if out["data"].(map[string]any)["user"].(map[string]any)["role"] != "pelanggan" {
		t.Fatal("registrasi publik harus menjadi pelanggan")
	}
	user := login(t, app, "p@test.local", "rahasia1")
	admin := login(t, app, "admin@test.local", "AdminPass123")
	if c, _ := call(t, app, "POST", "/api/jenis-hewan", user, map[string]string{"nama_jenis": "Hamster"}); c != 403 {
		t.Fatalf("pelanggan tambah jenis harus 403, dapat %d", c)
	}
	if c, _ := call(t, app, "POST", "/api/jenis-hewan", admin, map[string]string{"nama_jenis": "Hamster"}); c != 201 {
		t.Fatalf("admin tambah jenis harus 201, dapat %d", c)
	}
	c, p := call(t, app, "POST", "/api/hewan", user, map[string]any{"nama_hewan": "Mimi", "id_jenis": 1, "jenis_kelamin": "Betina"})
	if c != 201 {
		t.Fatalf("tambah hewan gagal: %d %v", c, p)
	}
	hid := p["data"].(map[string]any)["id"].(float64)
	_, services := call(t, app, "GET", "/api/layanan", user, nil)
	sid := services["data"].([]any)[0].(map[string]any)["id"].(float64)
	booking := map[string]any{"id_hewan": hid, "id_layanan": sid, "tanggal": model.Today().AddDate(0, 0, 3).Format("2006-01-02"), "waktu": "10:00"}
	c, b := call(t, app, "POST", "/api/booking", user, booking)
	if c != 201 {
		t.Fatalf("booking gagal: %d %v", c, b)
	}
	bid := b["data"].(map[string]any)["id"].(float64)
	if b["data"].(map[string]any)["status"] != model.StatusMenunggu {
		t.Fatal("booking harus menunggu konfirmasi")
	}
	if c, _ = call(t, app, "PATCH", "/api/booking/"+itoa(bid)+"/status", admin, map[string]string{"status": model.StatusDikonfirmasi}); c != 200 {
		t.Fatalf("admin konfirmasi gagal: %d", c)
	}
	if c, _ = call(t, app, "POST", "/api/riwayat", user, map[string]any{}); c != 403 {
		t.Fatalf("pelanggan membuat riwayat harus 403, dapat %d", c)
	}
	if c, _ = call(t, app, "POST", "/api/riwayat", admin, map[string]any{"id_booking": bid, "id_hewan": hid, "tanggal_perawatan": model.Today().Format("2006-01-02"), "nama_petugas": "drh. Sari", "biaya": 100000}); c != 201 {
		t.Fatalf("admin membuat riwayat gagal: %d", c)
	}
	if c, _ = call(t, app, "GET", "/api/riwayat", user, nil); c != 200 {
		t.Fatalf("pelanggan membaca riwayat harus 200, dapat %d", c)
	}
}
func itoa(f float64) string { b, _ := json.Marshal(int(f)); return string(b) }
