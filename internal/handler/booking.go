package handler

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/model"
	"petcare/internal/response"
)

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
		if x.Status == model.StatusDikonfirmasi {
			var bentrok int64
			if e = h.DB.Model(&model.Booking{}).Where("tanggal = ? AND waktu = ? AND status = ? AND id <> ?", b.Tanggal, b.Waktu, model.StatusDikonfirmasi, b.ID).Count(&bentrok).Error; e != nil {
				return e
			}
			if bentrok > 0 {
				return response.BadRequest("Jadwal bertabrakan dengan booking yang sudah dikonfirmasi. Tolak booking dan sertakan catatan atau pilih jadwal lain.")
			}
		}
		uid := userID(c)
		b.AdminID = &uid
		b.Status = x.Status
		if x.Status == model.StatusDitolak {
			if strings.TrimSpace(x.CatatanPenolakan) == "" {
				return response.InvalidField("catatan_penolakan", "Catatan penolakan wajib diisi.")
			}
			b.CatatanPenolakan = strings.TrimSpace(x.CatatanPenolakan)
		} else {
			b.CatatanPenolakan = ""
		}
	} else {
		if x.Status != model.StatusDibatalkan || !(b.Status == model.StatusMenunggu || b.Status == model.StatusDikonfirmasi) {
			return response.Forbidden("Pelanggan hanya dapat membatalkan booking yang masih aktif.")
		}
		b.Status = model.StatusDibatalkan
	}
	if e = h.DB.Save(b).Error; e != nil {
		return e
	}
	return response.OK(c, "Status booking berhasil diperbarui.", b)
}
