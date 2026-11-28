package handler

import (
	"github.com/gofiber/fiber/v3"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
)

type jumlahJenis struct {
	Nama   string `json:"nama"`
	Jumlah int64  `json:"jumlah"`
}

// Dashboard merangkum data milik pengguna (admin: semua) untuk halaman beranda.
func (h *Handler) Dashboard(c fiber.Ctx) error {
	today := model.Today()

	var nHewan, nHariIni, nMendatang, nRiwayat int64
	if err := h.DB.Model(&model.Hewan{}).Where("id IN (?)", h.hewanMilikku(c)).Count(&nHewan).Error; err != nil {
		return err
	}
	if err := h.DB.Model(&model.Jadwal{}).
		Where("id_hewan IN (?) AND status_jadwal = ? AND tanggal = ?", h.hewanMilikku(c), model.StatusTerjadwal, today).
		Count(&nHariIni).Error; err != nil {
		return err
	}
	if err := h.DB.Model(&model.Jadwal{}).
		Where("id_hewan IN (?) AND status_jadwal = ? AND tanggal > ?", h.hewanMilikku(c), model.StatusTerjadwal, today).
		Count(&nMendatang).Error; err != nil {
		return err
	}
	if err := h.DB.Model(&model.Riwayat{}).Where("id_hewan IN (?)", h.hewanMilikku(c)).Count(&nRiwayat).Error; err != nil {
		return err
	}

	var totalBiaya float64
	if err := h.DB.Model(&model.Riwayat{}).Where("id_hewan IN (?)", h.hewanMilikku(c)).
		Select("COALESCE(SUM(biaya), 0)").Scan(&totalBiaya).Error; err != nil {
		return err
	}

	perJenis := []jumlahJenis{}
	qj := h.DB.Table("hewan").
		Select("jenis_hewan.nama_jenis AS nama, COUNT(hewan.id) AS jumlah").
		Joins("JOIN jenis_hewan ON jenis_hewan.id = hewan.id_jenis").
		Group("jenis_hewan.nama_jenis").Order("jumlah DESC")
	if !isAdmin(c) {
		qj = qj.Where("hewan.user_id = ?", middleware.UserID(c))
	}
	if err := qj.Scan(&perJenis).Error; err != nil {
		return err
	}

	terdekat := []model.Jadwal{}
	if err := h.DB.Preload("Hewan.Jenis").
		Where("id_hewan IN (?) AND status_jadwal = ? AND tanggal >= ?", h.hewanMilikku(c), model.StatusTerjadwal, today).
		Order("tanggal ASC, waktu ASC, id ASC").Limit(5).Find(&terdekat).Error; err != nil {
		return err
	}

	terbaru := []model.Riwayat{}
	if err := h.DB.Preload("Hewan").
		Where("id_hewan IN (?)", h.hewanMilikku(c)).
		Order("tanggal_perawatan DESC, id DESC").Limit(5).Find(&terbaru).Error; err != nil {
		return err
	}

	return response.OK(c, "Ringkasan dashboard.", fiber.Map{
		"jumlah_hewan":     nHewan,
		"jadwal_hari_ini":  nHariIni,
		"jadwal_mendatang": nMendatang,
		"jumlah_riwayat":   nRiwayat,
		"total_biaya":      totalBiaya,
		"per_jenis":        perJenis,
		"jadwal_terdekat":  terdekat,
		"riwayat_terbaru":  terbaru,
	})
}
