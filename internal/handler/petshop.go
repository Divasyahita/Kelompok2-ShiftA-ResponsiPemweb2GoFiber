package handler

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
)

func userID(c fiber.Ctx) uint    { return middleware.UserID(c) }
func adminOnly(c fiber.Ctx) bool { return isAdmin(c) }
func (h *Handler) allowedBooking(c fiber.Ctx, id uint) (*model.Booking, error) {
	var b model.Booking
	q := h.DB.Preload("Pelanggan").Preload("Hewan.Jenis").Preload("Layanan")
	if !adminOnly(c) {
		q = q.Where("user_id = ?", userID(c))
	}
	if err := q.First(&b, id).Error; err != nil {
		return nil, notFoundOr(err, "Booking tidak ditemukan.")
	}
	return &b, nil
}
func (h *Handler) ListPelanggan(c fiber.Ctx) error {
	q := h.DB.Model(&model.User{}).Where("role = ?", model.RolePelanggan)
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		q = q.Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ? OR telepon LIKE ?", like, like, like)
	}
	var rows []model.User
	meta, err := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB { return d.Order("nama ASC") })
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Data pelanggan.", rows, meta)
}
func (h *Handler) TambahPelanggan(c fiber.Ctx) error {
	var x struct {
		Nama     string `json:"nama" validate:"required,max=100"`
		Email    string `json:"email" validate:"required,email,max=150"`
		Password string `json:"password" validate:"required,min=8,max=72"`
		Telepon  string `json:"telepon"`
		Alamat   string `json:"alamat"`
	}
	if err := parse(c, &x); err != nil {
		return err
	}
	x.Nama = strings.TrimSpace(x.Nama)
	x.Email = strings.ToLower(strings.TrimSpace(x.Email))
	if x.Nama == "" || x.Email == "" || len(x.Password) < 8 {
		return response.InvalidField("pelanggan", "Nama, email, dan password minimal 8 karakter wajib diisi.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(x.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := model.User{Nama: x.Nama, Email: x.Email, Password: string(hash), Role: model.RolePelanggan, Telepon: x.Telepon, Alamat: x.Alamat}
	if err = h.DB.Create(&u).Error; err != nil {
		return response.InvalidField("email", "Email sudah digunakan atau data tidak valid.")
	}
	return response.Created(c, "Pelanggan berhasil ditambahkan.", u)
}
func (h *Handler) ListLayanan(c fiber.Ctx) error {
	q := h.DB.Model(&model.Layanan{})
	if !adminOnly(c) {
		q = q.Where("aktif = ?", true)
	}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		q = q.Where("LOWER(nama) LIKE ?", "%"+escapeLike(strings.ToLower(s))+"%")
	}
	var rows []model.Layanan
	meta, err := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB { return d.Order("nama ASC") })
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar layanan.", rows, meta)
}
func (h *Handler) SimpanLayanan(c fiber.Ctx) error {
	var x struct {
		Nama        string  `json:"nama"`
		Deskripsi   string  `json:"deskripsi"`
		Harga       float64 `json:"harga"`
		DurasiMenit int     `json:"durasi_menit"`
		Aktif       *bool   `json:"aktif"`
	}
	if err := parse(c, &x); err != nil {
		return err
	}
	x.Nama = strings.TrimSpace(x.Nama)
	if x.Nama == "" || x.Harga < 0 || x.DurasiMenit < 1 {
		return response.InvalidField("layanan", "Nama, harga nonnegatif, dan durasi minimal 1 menit wajib diisi.")
	}
	aktif := true
	if x.Aktif != nil {
		aktif = *x.Aktif
	}
	row := model.Layanan{Nama: x.Nama, Deskripsi: x.Deskripsi, Harga: x.Harga, DurasiMenit: x.DurasiMenit, Aktif: aktif}
	if id := c.Params("id"); id != "" {
		n, e := strconv.ParseUint(id, 10, 64)
		if e != nil {
			return response.BadRequest("ID layanan tidak valid.")
		}
		var old model.Layanan
		if e = h.DB.First(&old, n).Error; e != nil {
			return notFoundOr(e, "Layanan tidak ditemukan.")
		}
		old.Nama = row.Nama
		old.Deskripsi = row.Deskripsi
		old.Harga = row.Harga
		old.DurasiMenit = row.DurasiMenit
		old.Aktif = row.Aktif
		if e = h.DB.Save(&old).Error; e != nil {
			return e
		}
		return response.OK(c, "Layanan berhasil diperbarui.", old)
	}
	if err := h.DB.Create(&row).Error; err != nil {
		return response.InvalidField("nama", "Nama layanan sudah digunakan.")
	}
	return response.Created(c, "Layanan berhasil ditambahkan.", row)
}
func (h *Handler) HapusLayanan(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	var n int64
	if e = h.DB.Model(&model.Booking{}).Where("id_layanan = ?", id).Count(&n).Error; e != nil {
		return e
	}
	if n > 0 {
		if e = h.DB.Model(&model.Layanan{}).Where("id = ?", id).Update("aktif", false).Error; e != nil {
			return e
		}
		return response.OK(c, "Layanan sudah digunakan, sehingga dinonaktifkan.", nil)
	}
	if e = h.DB.Delete(&model.Layanan{}, id).Error; e != nil {
		return e
	}
	return response.OK(c, "Layanan berhasil dihapus.", nil)
}
func (h *Handler) ListBooking(c fiber.Ctx) error {
	q := h.DB.Model(&model.Booking{})
	if !adminOnly(c) {
		q = q.Where("user_id = ?", userID(c))
	}
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	var rows []model.Booking
	meta, e := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB {
		return d.Preload("Pelanggan").Preload("Hewan.Jenis").Preload("Layanan").Order("tanggal DESC,waktu DESC,id DESC")
	})
	if e != nil {
		return e
	}
	return response.OKMeta(c, "Daftar booking.", rows, meta)
}
func (h *Handler) TambahBooking(c fiber.Ctx) error {
	var x struct {
		IDHewan   uint   `json:"id_hewan"`
		IDLayanan uint   `json:"id_layanan"`
		Tanggal   string `json:"tanggal"`
		Waktu     string `json:"waktu"`
		Catatan   string `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	if x.IDHewan == 0 || x.IDLayanan == 0 || x.Waktu == "" {
		return response.InvalidField("booking", "Hewan, layanan, tanggal, dan waktu wajib diisi.")
	}
	if _, e := h.ambilHewan(c, x.IDHewan); e != nil {
		return response.InvalidField("id_hewan", "Hewan tidak ditemukan atau bukan milik Anda.")
	}
	t, e := parseTanggal(x.Tanggal)
	if e != nil || t.Before(model.Today()) {
		return response.InvalidField("tanggal", "Tanggal booking tidak valid atau sudah lewat.")
	}
	if _, e := time.Parse("15:04", x.Waktu); e != nil {
		return response.InvalidField("waktu", "Jam booking harus berformat HH:MM.")
	}
	var svc model.Layanan
	if e = h.DB.Where("aktif = ?", true).First(&svc, x.IDLayanan).Error; e != nil {
		return response.InvalidField("id_layanan", "Layanan tidak tersedia.")
	}
	b := model.Booking{UserID: userID(c), IDHewan: x.IDHewan, IDLayanan: x.IDLayanan, Tanggal: t, Waktu: x.Waktu, Catatan: x.Catatan, Status: model.StatusMenunggu, Sumber: model.SumberBookingOnline, HargaSaatBooking: svc.Harga}
	if e = h.DB.Create(&b).Error; e != nil {
		return e
	}
	h.DB.Preload("Hewan.Jenis").Preload("Layanan").First(&b, b.ID)
	return response.Created(c, "Booking berhasil diajukan dan menunggu konfirmasi admin.", b)
}
func (h *Handler) UbahStatusBooking(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	b, e := h.allowedBooking(c, id)
	if e != nil {
		return e
	}
	var x struct {
		Status           string `json:"status"`
		CatatanPenolakan string `json:"catatan_penolakan"`
	}
	if e = parse(c, &x); e != nil {
		return e
	}
	if adminOnly(c) {
		switch x.Status {
		case model.StatusDikonfirmasi, model.StatusDitolak, model.StatusSelesai:
		default:
			return response.InvalidField("status", "Status admin tidak valid.")
		}
		if b.Status == model.StatusSelesai || b.Status == model.StatusDitolak || b.Status == model.StatusDibatalkan {
			return response.BadRequest("Booking yang sudah final tidak dapat diubah.")
		}
		if x.Status == model.StatusSelesai {
			return response.BadRequest("Selesaikan booking setelah riwayat perawatan dibuat.")
		}
		catatan := ""
		if x.Status == model.StatusDitolak {
			catatan = strings.TrimSpace(x.CatatanPenolakan)
			if catatan == "" {
				return response.InvalidField("catatan_penolakan", "Catatan penolakan wajib diisi.")
			}
		}
		uid := userID(c)
		// Hitung bentrok dan tulis dalam satu transaksi; tulisan bersyarat agar dua
		// admin yang mengonfirmasi dua booking di slot sama tidak lolos bersamaan.
		e = h.DB.Transaction(func(tx *gorm.DB) error {
			if x.Status == model.StatusDikonfirmasi {
				var bentrok int64
				if e := tx.Model(&model.Booking{}).Where("tanggal = ? AND waktu = ? AND status = ? AND id <> ?", b.Tanggal, b.Waktu, model.StatusDikonfirmasi, b.ID).Count(&bentrok).Error; e != nil {
					return e
				}
				if bentrok > 0 {
					return response.BadRequest("Jadwal bertabrakan dengan booking yang sudah dikonfirmasi. Tolak booking dan sertakan catatan atau pilih jadwal lain.")
				}
			}
			res := tx.Model(&model.Booking{}).
				Where("id = ? AND status IN ?", b.ID, []string{model.StatusMenunggu, model.StatusDikonfirmasi}).
				Updates(map[string]any{"status": x.Status, "admin_id": uid, "catatan_penolakan": catatan})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				// 409: status sudah berubah oleh permintaan lain di antara baca dan tulis.
				return response.New(fiber.StatusConflict, "Status booking baru saja berubah. Muat ulang halaman lalu coba lagi.")
			}
			return nil
		})
		if e != nil {
			return e
		}
	} else {
		if x.Status != model.StatusDibatalkan || !(b.Status == model.StatusMenunggu || b.Status == model.StatusDikonfirmasi) {
			return response.Forbidden("Pelanggan hanya dapat membatalkan booking yang masih aktif.")
		}
		// Tulisan bersyarat: batal gagal bila booking sudah final oleh permintaan lain.
		res := h.DB.Model(&model.Booking{}).
			Where("id = ? AND status IN ?", b.ID, []string{model.StatusMenunggu, model.StatusDikonfirmasi}).
			Update("status", model.StatusDibatalkan)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return response.New(fiber.StatusConflict, "Status booking baru saja berubah. Muat ulang halaman lalu coba lagi.")
		}
	}
	fresh, e := h.allowedBooking(c, id)
	if e != nil {
		return e
	}
	return response.OK(c, "Status booking berhasil diperbarui.", fresh)
}
func (h *Handler) ListRiwayatPetshop(c fiber.Ctx) error {
	q := h.DB.Model(&model.Riwayat{})
	if !adminOnly(c) {
		q = q.Where("id_hewan IN (?)", h.hewanMilikku(c))
	}
	if s := c.Query("q"); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		q = q.Joins("JOIN hewan ON hewan.id = riwayat_perawatan.id_hewan").Where("LOWER(hewan.nama_hewan) LIKE ? ESCAPE '\\'", like)
	}
	var rows []model.Riwayat
	meta, e := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB {
		return d.Preload("Hewan.Jenis").Preload("Jadwal").Order("tanggal_perawatan DESC,id DESC")
	})
	if e != nil {
		return e
	}
	return response.OKMeta(c, "Riwayat perawatan.", rows, meta)
}
func (h *Handler) SimpanRiwayatPetshop(c fiber.Ctx) error {
	var x struct {
		IDBooking   *uint   `json:"id_booking"`
		IDHewan     uint    `json:"id_hewan"`
		IDLayanan   uint    `json:"id_layanan"`
		Tanggal     string  `json:"tanggal_perawatan"`
		NamaPetugas string  `json:"nama_petugas"`
		Hasil       string  `json:"hasil_pemeriksaan"`
		Biaya       float64 `json:"biaya"`
		Catatan     string  `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	if x.IDHewan == 0 || x.NamaPetugas == "" || x.Biaya < 0 {
		return response.InvalidField("riwayat", "Hewan dan nama petugas wajib diisi, serta biaya tidak boleh negatif.")
	}
	t, e := parseTanggal(x.Tanggal)
	if e != nil || t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak valid.")
	}
	if e = h.DB.First(&model.Hewan{}, x.IDHewan).Error; e != nil {
		return response.InvalidField("id_hewan", "Data hewan tidak ditemukan.")
	}
	r := model.Riwayat{IDHewan: x.IDHewan, IDBooking: x.IDBooking, IDLayanan: ptrUint(x.IDLayanan), IDAdmin: ptrUint(userID(c)), TanggalPerawatan: t, NamaPetugas: x.NamaPetugas, HasilPemeriksaan: x.Hasil, Biaya: x.Biaya, HargaLayanan: x.Biaya, Catatan: x.Catatan, JenisPerawatan: "Layanan Klinik"}
	if x.IDBooking != nil {
		var b model.Booking
		if e = h.DB.First(&b, *x.IDBooking).Error; e != nil {
			return response.InvalidField("id_booking", "Booking tidak ditemukan.")
		}
		if b.Status != model.StatusDikonfirmasi {
			return response.BadRequest("Riwayat hanya dapat dibuat dari booking yang sudah dikonfirmasi.")
		}
		if b.IDHewan != x.IDHewan {
			return response.InvalidField("id_hewan", "Hewan tidak sesuai dengan booking.")
		}
		r.IDLayanan = &b.IDLayanan
		r.HargaLayanan = b.HargaSaatBooking
	}
	e = h.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&r).Error; e != nil {
			return e
		}
		if x.IDBooking != nil {
			return tx.Model(&model.Booking{}).Where("id = ?", *x.IDBooking).Update("status", model.StatusSelesai).Error
		}
		return nil
	})
	if e != nil {
		return e
	}
	h.DB.Preload("Hewan.Jenis").First(&r, r.ID)
	return response.Created(c, "Riwayat perawatan berhasil disimpan.", r)
}
func ptrUint(v uint) *uint {
	if v == 0 {
		return nil
	}
	return &v
}
func (h *Handler) HapusRiwayatPetshop(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	if e = h.DB.Delete(&model.Riwayat{}, id).Error; e != nil {
		return e
	}
	return response.OK(c, "Riwayat berhasil dihapus.", nil)
}
func (h *Handler) TambahHewanUntukPelanggan(c fiber.Ctx) error {
	var x struct {
		UserID       uint     `json:"user_id"`
		NamaHewan    string   `json:"nama_hewan"`
		IDJenis      uint     `json:"id_jenis"`
		Ras          string   `json:"ras"`
		JenisKelamin string   `json:"jenis_kelamin"`
		TanggalLahir string   `json:"tanggal_lahir"`
		BeratKg      *float64 `json:"berat_kg"`
		Warna        string   `json:"warna"`
		Catatan      string   `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var u model.User
	if e := h.DB.Where("id = ? AND role = ?", x.UserID, model.RolePelanggan).First(&u).Error; e != nil {
		return response.InvalidField("user_id", "Pelanggan tidak ditemukan.")
	}
	req := hewanReq{NamaHewan: x.NamaHewan, IDJenis: x.IDJenis, Ras: x.Ras, JenisKelamin: x.JenisKelamin, TanggalLahir: x.TanggalLahir, BeratKg: x.BeratKg, Warna: x.Warna, Catatan: x.Catatan}
	hw := model.Hewan{UserID: u.ID}
	if e := h.terapkanHewan(&req, &hw); e != nil {
		return e
	}
	if e := h.DB.Create(&hw).Error; e != nil {
		return e
	}
	h.DB.Preload("Jenis").First(&hw, hw.ID)
	return response.Created(c, "Data hewan pelanggan berhasil ditambahkan.", hw)
}
func (h *Handler) WalkIn(c fiber.Ctx) error {
	var x struct {
		UserID      uint    `json:"user_id"`
		IDHewan     uint    `json:"id_hewan"`
		IDLayanan   uint    `json:"id_layanan"`
		Tanggal     string  `json:"tanggal_perawatan"`
		Waktu       string  `json:"waktu"`
		NamaPetugas string  `json:"nama_petugas"`
		Hasil       string  `json:"hasil_pemeriksaan"`
		Biaya       float64 `json:"biaya"`
		Catatan     string  `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var hw model.Hewan
	if e := h.DB.Where("id = ? AND user_id = ?", x.IDHewan, x.UserID).First(&hw).Error; e != nil {
		return response.InvalidField("id_hewan", "Hewan tidak sesuai dengan pelanggan.")
	}
	var svc model.Layanan
	if e := h.DB.Where("aktif = ?", true).First(&svc, x.IDLayanan).Error; e != nil {
		return response.InvalidField("id_layanan", "Layanan tidak ditemukan.")
	}
	t, e := parseTanggal(x.Tanggal)
	if e != nil || t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak valid.")
	}
	if x.NamaPetugas == "" || x.Biaya < 0 {
		return response.InvalidField("nama_petugas", "Nama petugas wajib diisi dan biaya tidak boleh negatif.")
	}
	if _, e := time.Parse("15:04", x.Waktu); e != nil {
		return response.InvalidField("waktu", "Jam harus berformat HH:MM.")
	}
	b := model.Booking{UserID: x.UserID, IDHewan: x.IDHewan, IDLayanan: x.IDLayanan, Tanggal: t, Waktu: x.Waktu, Status: model.StatusSelesai, Sumber: model.SumberBookingWalkin, HargaSaatBooking: svc.Harga, AdminID: ptrUint(userID(c)), Catatan: x.Catatan}
	r := model.Riwayat{IDHewan: x.IDHewan, IDLayanan: &x.IDLayanan, IDAdmin: ptrUint(userID(c)), TanggalPerawatan: t, JenisPerawatan: "Layanan Klinik", NamaPetugas: x.NamaPetugas, HasilPemeriksaan: x.Hasil, Biaya: x.Biaya, HargaLayanan: svc.Harga, Catatan: x.Catatan}
	e = h.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&b).Error; e != nil {
			return e
		}
		r.IDBooking = &b.ID
		if e := tx.Create(&r).Error; e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		return e
	}
	return response.Created(c, "Perawatan walk-in berhasil dicatat.", fiber.Map{"booking": b, "riwayat": r})
}
func (h *Handler) UpdateProfil(c fiber.Ctx) error {
	var x struct {
		Nama    string `json:"nama"`
		Telepon string `json:"telepon"`
		Alamat  string `json:"alamat"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var u model.User
	if e := h.DB.First(&u, userID(c)).Error; e != nil {
		return response.Unauthorized("Akun tidak ditemukan.")
	}
	u.Nama = strings.TrimSpace(x.Nama)
	u.Telepon = x.Telepon
	u.Alamat = x.Alamat
	if u.Nama == "" {
		return response.InvalidField("nama", "Nama wajib diisi.")
	}
	if e := h.DB.Save(&u).Error; e != nil {
		return e
	}
	return response.OK(c, "Profil berhasil diperbarui.", u)
}
func (h *Handler) HapusPelanggan(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	var n, historyCount int64
	if e = h.DB.Model(&model.Booking{}).Where("user_id = ?", id).Count(&n).Error; e != nil {
		return e
	}
	if e = h.DB.Model(&model.Riwayat{}).Where("id_hewan IN (?)", h.DB.Model(&model.Hewan{}).Select("id").Where("user_id = ?", id)).Count(&historyCount).Error; e != nil {
		return e
	}
	if n > 0 || historyCount > 0 {
		return response.BadRequest("Pelanggan memiliki transaksi atau riwayat perawatan sehingga tidak dapat dihapus.")
	}
	var foto []string
	if e = h.DB.Model(&model.Hewan{}).Where("user_id = ? AND foto <> ''", id).Pluck("foto", &foto).Error; e != nil {
		return e
	}
	if e = h.DB.Where("user_id = ?", id).Delete(&model.Hewan{}).Error; e != nil {
		return e
	}
	for _, f := range foto {
		h.hapusFile(f)
	}
	if e = h.DB.Where("id = ? AND role = ?", id, model.RolePelanggan).Delete(&model.User{}).Error; e != nil {
		return e
	}
	return response.OK(c, "Pelanggan berhasil dihapus.", nil)
}

func (h *Handler) DashboardPetshop(c fiber.Ctx) error {
	var customers, pets, bookings, pending, histories int64
	q := h.DB.Model(&model.Booking{})
	if !adminOnly(c) {
		q = q.Where("user_id = ?", userID(c))
	}
	if adminOnly(c) {
		h.DB.Model(&model.User{}).Where("role = ?", model.RolePelanggan).Count(&customers)
		h.DB.Model(&model.Hewan{}).Count(&pets)
	} else {
		h.DB.Model(&model.Hewan{}).Where("user_id = ?", userID(c)).Count(&pets)
	}
	q.Count(&bookings)
	q.Where("status = ?", model.StatusMenunggu).Count(&pending)
	hq := h.DB.Model(&model.Riwayat{})
	if !adminOnly(c) {
		hq = hq.Where("id_hewan IN (?)", h.hewanMilikku(c))
	}
	hq.Count(&histories)
	var recent []model.Booking
	q2 := h.DB.Model(&model.Booking{})
	if !adminOnly(c) {
		q2 = q2.Where("user_id = ?", userID(c))
	}
	q2.Preload("Pelanggan").Preload("Hewan.Jenis").Preload("Layanan").Order("created_at DESC").Limit(6).Find(&recent)
	var cost float64
	hq.Select("COALESCE(SUM(biaya),0)").Scan(&cost)
	return response.OK(c, "Ringkasan PetCare.", fiber.Map{"jumlah_pelanggan": customers, "jumlah_hewan": pets, "jumlah_booking": bookings, "booking_menunggu": pending, "jumlah_riwayat": histories, "total_pendapatan": cost, "booking_terbaru": recent})
}

// UnggahFotoProfil menyimpan foto profil milik akun yang sedang login.
func (h *Handler) UnggahFotoProfil(c fiber.Ctx) error {
	fh, err := c.FormFile("foto")
	if err != nil {
		return response.InvalidField("foto", "Pilih foto profil terlebih dahulu.")
	}
	if fh.Size > 2<<20 {
		return response.InvalidField("foto", "Ukuran foto maksimal 2 MB.")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, _ := io.ReadFull(f, buf)
	ext := ""
	switch http.DetectContentType(buf[:n]) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	default:
		return response.InvalidField("foto", "Foto harus JPG atau PNG.")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err = os.MkdirAll(h.Cfg.UploadDir, 0755); err != nil {
		return err
	}
	name := "profile-" + uuid.NewString() + ext
	out, err := os.Create(filepath.Join(h.Cfg.UploadDir, name))
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, io.LimitReader(f, (2<<20)+1))
	closeErr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if closeErr != nil {
		return closeErr
	}
	var u model.User
	if err = h.DB.First(&u, userID(c)).Error; err != nil {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, name))
		return response.Unauthorized("Akun tidak ditemukan.")
	}
	old := u.FotoProfil
	u.FotoProfil = name
	if err = h.DB.Save(&u).Error; err != nil {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, name))
		return err
	}
	if old != "" {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, filepath.Base(old)))
	}
	return response.OK(c, "Foto profil berhasil diperbarui.", u)
}
