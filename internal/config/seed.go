package config

import (
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"petcare/internal/model"
)

// Akun demo administrator. Dibuat hanya jika belum ada.
const (
	DemoEmail    = "admin-demo@petcare.local"
	DemoPassword = "DemoAdmin123"
)

func ptrTime(t time.Time) *time.Time { return &t }
func ptrF(f float64) *float64        { return &f }

// seedDemo mengisi contoh data: jenis tambahan, 1 akun demo, 6 hewan, jadwal, dan riwayat.
// Tanggal dihitung relatif terhadap hari ini supaya penanda "Hari ini" / "≤ 7 hari" tampil.
func seedDemo(db *gorm.DB) error {
	var n int64
	if err := db.Model(&model.User{}).Where("email = ?", DemoEmail).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := model.User{Nama: "Administrator Demo", Email: DemoEmail, Password: string(hash), Role: model.RoleAdmin}
	if err := db.Omit(clause.Associations).Create(&user).Error; err != nil {
		return err
	}

	// Hindari menggandakan data contoh pada database dari versi sebelumnya.
	var legacyDemo int64
	if err := db.Model(&model.User{}).Where("email = ?", "demo@petcare.local").Count(&legacyDemo).Error; err != nil {
		return err
	}
	if legacyDemo > 0 {
		log.Printf("Akun admin demo dibuat. Data contoh lama tetap dapat diakses.")
		return nil
	}

	// Jenis tambahan (Kucing, Anjing, Kelinci sudah dibuat oleh seeder dasar).
	tambahan := []model.JenisHewan{
		{NamaJenis: "Burung", Deskripsi: "Perlu kandang luas, sinar matahari pagi, dan pemeriksaan paruh/bulu."},
		{NamaJenis: "Hamster", Deskripsi: "Hewan pengerat nokturnal; butuh roda lari dan alas kandang bersih."},
		{NamaJenis: "Kura-kura", Deskripsi: "Perlu akuarium/kolam, lampu UV, dan pakan berserat."},
	}
	for _, j := range tambahan {
		var c int64
		if err := db.Model(&model.JenisHewan{}).Where("LOWER(nama_jenis) = ?", strings.ToLower(j.NamaJenis)).Count(&c).Error; err != nil {
			return err
		}
		if c == 0 {
			if err := db.Omit(clause.Associations).Create(&j).Error; err != nil {
				return err
			}
		}
	}
	idJenis := map[string]uint{}
	var semua []model.JenisHewan
	if err := db.Find(&semua).Error; err != nil {
		return err
	}
	for _, j := range semua {
		idJenis[j.NamaJenis] = j.ID
	}

	t := model.Today()
	hari := func(d int) time.Time { return t.AddDate(0, 0, d) }

	hewan := []model.Hewan{
		{NamaHewan: "Mimi", Ras: "Persia", JenisKelamin: "Betina", TanggalLahir: ptrTime(t.AddDate(-2, -3, 0)), BeratKg: ptrF(4.2), Warna: "Putih", Catatan: "Alergi ikan laut. Suka dielus di bagian dagu.", IDJenis: idJenis["Kucing"]},
		{NamaHewan: "Oreo", Ras: "Domestik", JenisKelamin: "Jantan", TanggalLahir: ptrTime(t.AddDate(-1, -1, 0)), BeratKg: ptrF(3.6), Warna: "Hitam putih", Catatan: "Sangat aktif, perlu mainan tiap hari.", IDJenis: idJenis["Kucing"]},
		{NamaHewan: "Bruno", Ras: "Golden Retriever", JenisKelamin: "Jantan", TanggalLahir: ptrTime(t.AddDate(-3, 0, -10)), BeratKg: ptrF(29.5), Warna: "Emas", Catatan: "Jalan pagi 30 menit. Takut suara petir.", IDJenis: idJenis["Anjing"]},
		{NamaHewan: "Luna", Ras: "Anggora", JenisKelamin: "Betina", TanggalLahir: ptrTime(t.AddDate(0, -8, 0)), BeratKg: ptrF(1.8), Warna: "Abu-abu", Catatan: "Pakan wortel dan hay timothy.", IDJenis: idJenis["Kelinci"]},
		{NamaHewan: "Kiki", Ras: "Lovebird", JenisKelamin: "Jantan", TanggalLahir: ptrTime(t.AddDate(-1, 0, 0)), BeratKg: ptrF(0.05), Warna: "Hijau kuning", Catatan: "Dijemur pukul 07.00–08.00.", IDJenis: idJenis["Burung"]},
		{NamaHewan: "Mochi", Ras: "Syrian", JenisKelamin: "Betina", TanggalLahir: ptrTime(t.AddDate(0, -5, 0)), BeratKg: ptrF(0.12), Warna: "Krem", Catatan: "", IDJenis: idJenis["Hamster"]},
	}
	for i := range hewan {
		hewan[i].UserID = user.ID
		if err := db.Omit(clause.Associations).Create(&hewan[i]).Error; err != nil {
			return err
		}
	}
	mimi, oreo, bruno, luna, kiki, mochi := hewan[0].ID, hewan[1].ID, hewan[2].ID, hewan[3].ID, hewan[4].ID, hewan[5].ID

	// Jadwal mendatang / hari ini.
	jadwalBaru := []model.Jadwal{
		{IDHewan: bruno, JenisPerawatan: "Vaksinasi", Tanggal: hari(0), Waktu: "10:00", LokasiKlinik: "Klinik Hewan Sahabat Satwa", Catatan: "Booster rabies. Bawa buku vaksin.", StatusJadwal: model.StatusTerjadwal},
		{IDHewan: mimi, JenisPerawatan: "Mandi", Tanggal: hari(2), Waktu: "15:30", LokasiKlinik: "Paws & Bubbles Grooming", Catatan: "Minta sampo hipoalergenik.", StatusJadwal: model.StatusTerjadwal},
		{IDHewan: oreo, JenisPerawatan: "Potong Kuku", Tanggal: hari(5), Waktu: "09:00", LokasiKlinik: "Rumah (groomer panggilan)", StatusJadwal: model.StatusTerjadwal},
		{IDHewan: luna, JenisPerawatan: "Pemeriksaan Kesehatan", Tanggal: hari(12), Waktu: "13:00", LokasiKlinik: "Klinik Hewan Sahabat Satwa", Catatan: "Cek gigi dan berat badan.", StatusJadwal: model.StatusTerjadwal},
		{IDHewan: kiki, JenisPerawatan: "Pemeriksaan Kesehatan", Tanggal: hari(20), Waktu: "11:00", LokasiKlinik: "Avian Care Center", StatusJadwal: model.StatusTerjadwal},
		{IDHewan: mochi, JenisPerawatan: "Lainnya", Tanggal: hari(-4), Waktu: "16:00", LokasiKlinik: "Rumah", Catatan: "Ganti alas kandang total.", StatusJadwal: model.StatusDibatalkan},
	}
	for i := range jadwalBaru {
		if err := db.Omit(clause.Associations).Create(&jadwalBaru[i]).Error; err != nil {
			return err
		}
	}

	// Jadwal yang sudah selesai + riwayatnya (satu jadwal satu riwayat).
	selesai := []struct {
		j model.Jadwal
		r model.Riwayat
	}{
		{
			model.Jadwal{IDHewan: mimi, JenisPerawatan: "Vaksinasi", Tanggal: hari(-30), Waktu: "10:30", LokasiKlinik: "Klinik Hewan Sahabat Satwa", StatusJadwal: model.StatusSelesai},
			model.Riwayat{IDHewan: mimi, TanggalPerawatan: hari(-30), JenisPerawatan: "Vaksinasi", NamaPetugas: "drh. Sari Wulandari", HasilPemeriksaan: "Vaksin tricat diberikan. Kondisi sehat, suhu 38,5°C.", Biaya: 175000, Catatan: "Ulangi 1 tahun lagi."},
		},
		{
			model.Jadwal{IDHewan: bruno, JenisPerawatan: "Pemeriksaan Kesehatan", Tanggal: hari(-45), Waktu: "14:00", LokasiKlinik: "Klinik Hewan Sahabat Satwa", StatusJadwal: model.StatusSelesai},
			model.Riwayat{IDHewan: bruno, TanggalPerawatan: hari(-45), JenisPerawatan: "Pemeriksaan Kesehatan", NamaPetugas: "drh. Andi Prakoso", HasilPemeriksaan: "Berat ideal, sendi baik. Disarankan suplemen glukosamin.", Biaya: 250000},
		},
		{
			model.Jadwal{IDHewan: oreo, JenisPerawatan: "Mandi", Tanggal: hari(-14), Waktu: "11:00", LokasiKlinik: "Paws & Bubbles Grooming", StatusJadwal: model.StatusSelesai},
			model.Riwayat{IDHewan: oreo, TanggalPerawatan: hari(-14), JenisPerawatan: "Mandi", NamaPetugas: "Rina (groomer)", HasilPemeriksaan: "Bulu bersih, tidak ada kutu.", Biaya: 85000},
		},
	}
	for i := range selesai {
		if err := db.Omit(clause.Associations).Create(&selesai[i].j).Error; err != nil {
			return err
		}
		id := selesai[i].j.ID
		selesai[i].r.IDJadwal = &id
		if err := db.Omit(clause.Associations).Create(&selesai[i].r).Error; err != nil {
			return err
		}
	}

	// Riwayat tanpa jadwal (input manual).
	manual := []model.Riwayat{
		{IDHewan: luna, TanggalPerawatan: hari(-60), JenisPerawatan: "Potong Kuku", NamaPetugas: "drh. Sari Wulandari", HasilPemeriksaan: "Kuku dipotong, tidak ada luka.", Biaya: 40000},
		{IDHewan: kiki, TanggalPerawatan: hari(-90), JenisPerawatan: "Pemeriksaan Kesehatan", NamaPetugas: "drh. Dimas", HasilPemeriksaan: "Bulu sehat, nafsu makan baik.", Biaya: 120000, Catatan: "Tambahkan sayuran hijau."},
		{IDHewan: bruno, TanggalPerawatan: hari(-7), JenisPerawatan: "Mandi", NamaPetugas: "Rina (groomer)", HasilPemeriksaan: "Perawatan bulu dan telinga.", Biaya: 150000},
	}
	for i := range manual {
		if err := db.Omit(clause.Associations).Create(&manual[i]).Error; err != nil {
			return err
		}
	}

	log.Printf("Data contoh dibuat. Login demo: %s / %s", DemoEmail, DemoPassword)
	return nil
}
