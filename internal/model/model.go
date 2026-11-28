package model

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

const (
	RoleAdmin     = "admin"
	RoleUser      = "pelanggan"
	RolePelanggan = "pelanggan"

	StatusTerjadwal     = "Terjadwal"
	StatusSelesai       = "Selesai"
	StatusDibatalkan    = "Dibatalkan"
	StatusMenunggu      = "Menunggu Konfirmasi"
	StatusDikonfirmasi  = "Dikonfirmasi"
	StatusDitolak       = "Ditolak"
	SumberBookingOnline = "online"
	SumberBookingWalkin = "walk_in"
)

// Lokasi waktu aplikasi; diatur dari config saat startup.
var Lokasi = time.FixedZone("WIB", 7*3600)

// Hari ini (tanggal lokal) sebagai tengah malam UTC, agar sebanding dengan kolom DATE.
func Today() time.Time {
	n := time.Now().In(Lokasi)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

type User struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Nama       string    `gorm:"size:100;not null" json:"nama"`
	Email      string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password   string    `gorm:"size:255;not null" json:"-"` // tidak pernah dikirim ke klien
	Role       string    `gorm:"size:20;not null;default:pelanggan" json:"role"`
	Telepon    string    `gorm:"size:30" json:"telepon"`
	Alamat     string    `gorm:"type:text" json:"alamat"`
	FotoProfil string    `gorm:"size:255" json:"foto_profil"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }

type JenisHewan struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	NamaJenis   string    `gorm:"size:50;uniqueIndex;not null" json:"nama_jenis"`
	Deskripsi   string    `gorm:"type:text" json:"deskripsi"`
	JumlahHewan int64     `gorm:"->;-:migration" json:"jumlah_hewan"` // hanya baca, dihitung lewat query
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (JenisHewan) TableName() string { return "jenis_hewan" }

type Hewan struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `gorm:"index;not null" json:"user_id"`
	Pemilik      User       `gorm:"foreignKey:UserID" json:"pemilik,omitempty"`
	NamaHewan    string     `gorm:"size:100;not null" json:"nama_hewan"`
	IDJenis      uint       `gorm:"index;not null" json:"id_jenis"`
	Jenis        JenisHewan `gorm:"foreignKey:IDJenis;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"jenis"`
	Ras          string     `gorm:"size:100" json:"ras"`
	JenisKelamin string     `gorm:"size:10;not null" json:"jenis_kelamin"`
	TanggalLahir *time.Time `gorm:"type:date" json:"tanggal_lahir"`
	BeratKg      *float64   `gorm:"type:decimal(6,2)" json:"berat_kg"`
	Warna        string     `gorm:"size:50" json:"warna"`
	Foto         string     `gorm:"size:255" json:"foto"`
	Catatan      string     `gorm:"type:text" json:"catatan"`
	Umur         string     `gorm:"-" json:"umur"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (Hewan) TableName() string { return "hewan" }

func (h *Hewan) AfterFind(*gorm.DB) error {
	h.Umur = HitungUmur(h.TanggalLahir)
	return nil
}

// HitungUmur mengembalikan umur dalam teks, mis. "2 tahun 3 bulan".
func HitungUmur(lahir *time.Time) string {
	if lahir == nil {
		return ""
	}
	t := Today()
	bulan := (t.Year()-lahir.Year())*12 + int(t.Month()) - int(lahir.Month())
	if t.Day() < lahir.Day() {
		bulan--
	}
	if bulan < 0 {
		return ""
	}
	th, bl := bulan/12, bulan%12
	switch {
	case th > 0 && bl > 0:
		return fmt.Sprintf("%d tahun %d bulan", th, bl)
	case th > 0:
		return fmt.Sprintf("%d tahun", th)
	case bl > 0:
		return fmt.Sprintf("%d bulan", bl)
	}
	return "kurang dari 1 bulan"
}

type Jadwal struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	IDHewan        uint      `gorm:"index;not null" json:"id_hewan"`
	Hewan          Hewan     `gorm:"foreignKey:IDHewan;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"hewan"`
	JenisPerawatan string    `gorm:"size:30;not null" json:"jenis_perawatan"`
	Tanggal        time.Time `gorm:"type:date;not null;index" json:"tanggal"`
	Waktu          string    `gorm:"size:5;not null" json:"waktu"`
	LokasiKlinik   string    `gorm:"size:150;not null" json:"lokasi_klinik"`
	Catatan        string    `gorm:"type:text" json:"catatan"`
	StatusJadwal   string    `gorm:"size:20;not null;default:Terjadwal;index" json:"status_jadwal"`
	Penanda        string    `gorm:"-" json:"penanda"` // "hari_ini" | "7_hari" | ""
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Jadwal) TableName() string { return "jadwal_perawatan" }

func (j *Jadwal) AfterFind(*gorm.DB) error {
	if j.StatusJadwal != StatusTerjadwal {
		return nil
	}
	t := Today()
	switch {
	case j.Tanggal.Equal(t):
		j.Penanda = "hari_ini"
	case j.Tanggal.After(t) && !j.Tanggal.After(t.AddDate(0, 0, 7)):
		j.Penanda = "7_hari"
	}
	return nil
}

type Riwayat struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	IDHewan          uint      `gorm:"index;not null" json:"id_hewan"`
	Hewan            Hewan     `gorm:"foreignKey:IDHewan;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"hewan"`
	IDJadwal         *uint     `gorm:"uniqueIndex" json:"id_jadwal"` // satu jadwal hanya satu riwayat
	IDBooking        *uint     `gorm:"uniqueIndex" json:"id_booking"`
	IDLayanan        *uint     `gorm:"index" json:"id_layanan"`
	IDAdmin          *uint     `gorm:"index" json:"id_admin"`
	HargaLayanan     float64   `gorm:"type:decimal(12,2);not null;default:0" json:"harga_layanan"`
	Jadwal           *Jadwal   `gorm:"foreignKey:IDJadwal;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"jadwal,omitempty"`
	TanggalPerawatan time.Time `gorm:"type:date;not null;index" json:"tanggal_perawatan"`
	JenisPerawatan   string    `gorm:"size:30;not null" json:"jenis_perawatan"`
	NamaPetugas      string    `gorm:"size:100;not null" json:"nama_petugas"`
	HasilPemeriksaan string    `gorm:"type:text" json:"hasil_pemeriksaan"`
	Biaya            float64   `gorm:"type:decimal(12,2);not null;default:0" json:"biaya"`
	Catatan          string    `gorm:"type:text" json:"catatan"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Riwayat) TableName() string { return "riwayat_perawatan" }

type Layanan struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Nama        string    `gorm:"size:120;not null;uniqueIndex" json:"nama"`
	Deskripsi   string    `gorm:"type:text" json:"deskripsi"`
	Harga       float64   `gorm:"type:decimal(12,2);not null" json:"harga"`
	DurasiMenit int       `gorm:"not null;default:30" json:"durasi_menit"`
	Aktif       bool      `gorm:"not null;default:true;index" json:"aktif"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Layanan) TableName() string { return "layanan" }

type Booking struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           uint      `gorm:"index;not null" json:"user_id"`
	Pelanggan        User      `gorm:"foreignKey:UserID" json:"pelanggan,omitempty"`
	IDHewan          uint      `gorm:"index;not null" json:"id_hewan"`
	Hewan            Hewan     `gorm:"foreignKey:IDHewan" json:"hewan"`
	IDLayanan        uint      `gorm:"index;not null" json:"id_layanan"`
	Layanan          Layanan   `gorm:"foreignKey:IDLayanan" json:"layanan"`
	Tanggal          time.Time `gorm:"type:date;not null;index" json:"tanggal"`
	Waktu            string    `gorm:"size:5;not null" json:"waktu"`
	Catatan          string    `gorm:"type:text" json:"catatan"`
	CatatanPenolakan string    `gorm:"type:text" json:"catatan_penolakan"`
	Status           string    `gorm:"size:30;not null;default:Menunggu Konfirmasi;index" json:"status"`
	Sumber           string    `gorm:"size:20;not null;default:online" json:"sumber"`
	HargaSaatBooking float64   `gorm:"type:decimal(12,2);not null" json:"harga_saat_booking"`
	AdminID          *uint     `gorm:"index" json:"admin_id"`
	Admin            *User     `gorm:"foreignKey:AdminID" json:"admin,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Booking) TableName() string { return "booking" }

func All() []any {
	return []any{&User{}, &JenisHewan{}, &Hewan{}, &Jadwal{}, &Riwayat{}, &Layanan{}, &Booking{}}
}
