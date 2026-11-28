package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/model"
	"petcare/internal/response"
)

type riwayatReq struct {
	IDHewan          uint    `json:"id_hewan" validate:"required,gt=0"`
	IDJadwal         *uint   `json:"id_jadwal" validate:"omitempty,gt=0"`
	TanggalPerawatan string  `json:"tanggal_perawatan" validate:"required,datetime=2006-01-02"`
	JenisPerawatan   string  `json:"jenis_perawatan" validate:"required,oneof='Mandi' 'Vaksinasi' 'Pemeriksaan Kesehatan' 'Potong Kuku' 'Lainnya'"`
	NamaPetugas      string  `json:"nama_petugas" validate:"required,max=100"`
	HasilPemeriksaan string  `json:"hasil_pemeriksaan" validate:"max=5000"`
	Biaya            float64 `json:"biaya" validate:"gte=0,lte=999999999"`
	Catatan          string  `json:"catatan" validate:"max=2000"`
}

func (h *Handler) ambilRiwayat(c fiber.Ctx, id uint) (*model.Riwayat, error) {
	var r model.Riwayat
	err := h.DB.Preload("Hewan").Preload("Jadwal").
		Where("id_hewan IN (?)", h.hewanMilikku(c)).First(&r, id).Error
	if err != nil {
		return nil, notFoundOr(err, "Riwayat tidak ditemukan.")
	}
	return &r, nil
}

// ListRiwayat melayani GET /riwayat dan GET /hewan/:id/riwayat (riwayat per hewan).
func (h *Handler) ListRiwayat(c fiber.Ctx) error {
	q := h.DB.Model(&model.Riwayat{}).Where("id_hewan IN (?)", h.hewanMilikku(c))
	idHewan := c.Params("id")
	if idHewan == "" {
		idHewan = c.Query("id_hewan")
	}
	if idHewan != "" {
		q = q.Where("id_hewan = ?", idHewan)
	}
	if v := c.Query("jenis_perawatan"); v != "" {
		q = q.Where("jenis_perawatan = ?", v)
	}
	if v := c.Query("dari"); v != "" {
		t, err := parseTanggal(v)
		if err != nil {
			return response.InvalidField("dari", "dari harus berformat TTTT-BB-HH.")
		}
		q = q.Where("tanggal_perawatan >= ?", t)
	}
	if v := c.Query("sampai"); v != "" {
		t, err := parseTanggal(v)
		if err != nil {
			return response.InvalidField("sampai", "sampai harus berformat TTTT-BB-HH.")
		}
		q = q.Where("tanggal_perawatan <= ?", t)
	}
	var total float64
	if err := q.Session(&gorm.Session{}).Select("COALESCE(SUM(biaya),0)").Scan(&total).Error; err != nil {
		return err
	}
	var data []model.Riwayat
	meta, err := paginate(c, q, &data, func(d *gormDB) *gormDB {
		return d.Preload("Hewan").Order("tanggal_perawatan DESC, id DESC")
	})
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar riwayat perawatan.", data, fiber.Map{
		"page": meta.Page, "limit": meta.Limit, "total": meta.Total,
		"total_pages": meta.TotalPages, "total_biaya": total,
	})
}

func (h *Handler) DetailRiwayat(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	r, err := h.ambilRiwayat(c, id)
	if err != nil {
		return err
	}
	return response.OK(c, "Detail riwayat.", r)
}

func (h *Handler) TambahRiwayat(c fiber.Ctx) error {
	var req riwayatReq
	if err := parse(c, &req); err != nil {
		return err
	}
	if _, err := h.ambilHewan(c, req.IDHewan); err != nil {
		return response.InvalidField("id_hewan", "Hewan tidak ditemukan.")
	}
	t, _ := parseTanggal(req.TanggalPerawatan)
	if t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak boleh di masa depan.")
	}
	r := model.Riwayat{
		IDHewan: req.IDHewan, IDJadwal: req.IDJadwal, TanggalPerawatan: t,
		JenisPerawatan: req.JenisPerawatan, NamaPetugas: strings.TrimSpace(req.NamaPetugas),
		HasilPemeriksaan: req.HasilPemeriksaan, Biaya: req.Biaya, Catatan: req.Catatan,
	}
	var jadwal *model.Jadwal
	if req.IDJadwal != nil {
		j, err := h.ambilJadwal(c, *req.IDJadwal)
		if err != nil || j.IDHewan != req.IDHewan {
			return response.InvalidField("id_jadwal", "Jadwal tidak ditemukan atau bukan milik hewan ini.")
		}
		if j.StatusJadwal == model.StatusDibatalkan {
			return response.InvalidField("id_jadwal", "Jadwal yang dibatalkan tidak dapat dijadikan riwayat.")
		}
		var n int64
		if err := h.DB.Model(&model.Riwayat{}).Where("id_jadwal = ?", j.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return response.InvalidField("id_jadwal", "Jadwal ini sudah memiliki riwayat.")
		}
		jadwal = j
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Hewan", "Jadwal").Create(&r).Error; err != nil {
			return err
		}
		// Riwayat dari jadwal otomatis menyelesaikan jadwal.
		if jadwal != nil && jadwal.StatusJadwal == model.StatusTerjadwal {
			return tx.Model(&model.Jadwal{}).Where("id = ?", jadwal.ID).
				Update("status_jadwal", model.StatusSelesai).Error
		}
		return nil
	})
	if err != nil {
		return err
	}
	res, err := h.ambilRiwayat(c, r.ID)
	if err != nil {
		return err
	}
	return response.Created(c, "Riwayat perawatan berhasil ditambahkan.", res)
}

// UbahRiwayat: id_hewan dan id_jadwal tidak dapat diubah (menjaga konsistensi relasi).
func (h *Handler) UbahRiwayat(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	r, err := h.ambilRiwayat(c, id)
	if err != nil {
		return err
	}
	var req riwayatReq
	if err := parse(c, &req); err != nil {
		return err
	}
	if req.IDHewan != r.IDHewan {
		return response.InvalidField("id_hewan", "Hewan pada riwayat tidak dapat diubah.")
	}
	t, _ := parseTanggal(req.TanggalPerawatan)
	if t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak boleh di masa depan.")
	}
	err = h.DB.Model(&model.Riwayat{}).Where("id = ?", id).Updates(map[string]any{
		"tanggal_perawatan": t,
		"jenis_perawatan":   req.JenisPerawatan,
		"nama_petugas":      strings.TrimSpace(req.NamaPetugas),
		"hasil_pemeriksaan": req.HasilPemeriksaan,
		"biaya":             req.Biaya,
		"catatan":           req.Catatan,
	}).Error
	if err != nil {
		return err
	}
	res, err := h.ambilRiwayat(c, id)
	if err != nil {
		return err
	}
	return response.OK(c, "Riwayat perawatan berhasil diperbarui.", res)
}

// HapusRiwayat: tidak mengubah status jadwal terkait.
func (h *Handler) HapusRiwayat(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if _, err := h.ambilRiwayat(c, id); err != nil {
		return err
	}
	if err := h.DB.Delete(&model.Riwayat{}, id).Error; err != nil {
		return err
	}
	return response.OK(c, "Riwayat perawatan berhasil dihapus.", nil)
}
