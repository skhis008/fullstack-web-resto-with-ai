package controllers

import (
	"backend-gin/models"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func generateKodePesanan() string {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("ORD-%s-%06d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
	}
	return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), strings.ToUpper(hex.EncodeToString(b)))
}

// GetPesanan godoc
// @Summary      Ambil semua daftar pesanan (untuk Dapur & Kasir)
// @Tags         Pesanan
// @Security     BearerAuth
// @Produce      json
// @Param        status_pesanan  query     string  false  "Filter status dapur (pending / dimasak / selesai)"
// @Param        status_bayar    query     string  false  "Filter status bayar (belum_bayar / lunas)"
// @Success      200             {object}  map[string]interface{}
// @Router       /pesanan [get]
func GetPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var daftarPesanan []models.Pesanan

		statusPesanan := strings.ToLower(strings.TrimSpace(ctx.Query("status_pesanan")))
		statusBayar := strings.ToLower(strings.TrimSpace(ctx.Query("status_bayar")))

		query := db.Preload("Meja").Preload("Items.Menu")

		if statusPesanan != "" {
			query = query.Where("status_pesanan = ?", statusPesanan)
		}
		if statusBayar != "" {
			query = query.Where("status_bayar = ?", statusBayar)
		}

		if err := query.Order("id DESC").Limit(100).Find(&daftarPesanan).Error; err != nil {
			log.Printf("[DB Error] GetPesanan: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mengambil data pesanan",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    daftarPesanan,
		})
	}
}

// GetPesananByID godoc
// @Summary      Ambil detail satu pesanan / struk
// @Tags         Pesanan
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /pesanan/{id} [get]
func GetPesananByID(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID pesanan tidak valid",
			})
			return
		}

		var pesanan models.Pesanan
		if err := db.Preload("Meja").Preload("Items.Menu").First(&pesanan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Pesanan tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] GetPesananByID: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mengambil detail pesanan",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    pesanan,
		})
	}
}

// BuatPesanan godoc
// @Summary      Buat pesanan baru
// @Description  Memvalidasi meja kosong dengan row lock, menghitung total harga dari DB, dan mengubah status meja menjadi terisi
// @Tags         Pesanan
// @Accept       json
// @Produce      json
// @Param        pesanan  body      models.PesananInput  true  "Data Pesanan Baru"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]string
// @Router       /pesanan [post]
func BuatPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.PesananInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Input pesanan tidak lengkap atau format tidak valid",
			})
			return
		}

		if len(input.Items) == 0 || len(input.Items) > 30 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Jumlah jenis menu dalam satu pesanan harus antara 1 sampai 30 item",
			})
			return
		}

		namaPelanggan := strings.TrimSpace(input.NamaPelanggan)
		if utf8.RuneCountInString(namaPelanggan) > 100 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Nama pelanggan maksimal 100 karakter",
			})
			return
		}

		tipePesanan := strings.ToLower(strings.TrimSpace(input.TipePesanan))
		if tipePesanan == "" {
			tipePesanan = "dine_in"
		}
		if tipePesanan != "dine_in" && tipePesanan != "takeaway" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Tipe pesanan harus dine_in atau takeaway",
			})
			return
		}

		jumlahPerMenu := make(map[uint]int)
		urutanMenuID := make([]uint, 0, len(input.Items))
		for _, item := range input.Items {
			if item.MenuID == 0 || item.Jumlah <= 0 || item.Jumlah > 50 {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"pesan":   "Jumlah setiap item pesanan harus antara 1 sampai 50 porsi",
				})
				return
			}
			if _, exists := jumlahPerMenu[item.MenuID]; !exists {
				urutanMenuID = append(urutanMenuID, item.MenuID)
			}
			jumlahPerMenu[item.MenuID] += item.Jumlah
			if jumlahPerMenu[item.MenuID] > 50 {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"pesan":   "Total jumlah untuk satu jenis menu maksimal 50 porsi",
				})
				return
			}
		}

		var pesananBaru models.Pesanan
		var clientErr string

		err := db.Transaction(func(tx *gorm.DB) error {
			var meja models.Meja
			if tipePesanan == "dine_in" {
				if input.MejaID == 0 {
					clientErr = "Meja wajib dipilih untuk pesanan dine-in"
					return errors.New(clientErr)
				}

				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&meja, input.MejaID).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						clientErr = "Meja tidak ditemukan"
						return errors.New(clientErr)
					}
					return err
				}

				if meja.Status != "kosong" {
					clientErr = fmt.Sprintf("Meja %s sedang terisi", meja.NomorMeja)
					return errors.New(clientErr)
				}
			}

			var totalHarga float64
			detailItems := make([]models.DetailPesanan, 0, len(urutanMenuID))

			for _, menuID := range urutanMenuID {
				jumlah := jumlahPerMenu[menuID]
				var menu models.Menu
				if err := tx.First(&menu, menuID).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						clientErr = fmt.Sprintf("Menu dengan ID %d tidak ditemukan", menuID)
						return errors.New(clientErr)
					}
					return err
				}

				if !menu.Tersedia {
					clientErr = fmt.Sprintf("Menu '%s' sedang habis", menu.Nama)
					return errors.New(clientErr)
				}

				subtotal := menu.Harga * float64(jumlah)
				totalHarga += subtotal

				detailItems = append(detailItems, models.DetailPesanan{
					MenuID:      menu.ID,
					Jumlah:      jumlah,
					HargaSatuan: menu.Harga,
					Subtotal:    subtotal,
				})
			}

			kodeQr := generateKodePesanan()

			pesananBaru = models.Pesanan{
				KodePesanan:   kodeQr,
				TipePesanan:   tipePesanan,
				NamaPelanggan: namaPelanggan,
				TotalHarga:    totalHarga,
				StatusPesanan: "pending",
				StatusBayar:   "belum_bayar",
				Items:         detailItems,
			}
			if tipePesanan == "dine_in" {
				pesananBaru.MejaID = meja.ID
			}

			if err := tx.Create(&pesananBaru).Error; err != nil {
				return err
			}

			if tipePesanan == "dine_in" {
				if err := tx.Model(&meja).Update("status", "terisi").Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			if clientErr != "" {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"pesan":   clientErr,
				})
				return
			}
			log.Printf("[DB Error] BuatPesanan transaction: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memproses pesanan, silakan coba lagi",
			})
			return
		}

		db.Preload("Meja").Preload("Items.Menu").First(&pesananBaru, pesananBaru.ID)

		ctx.JSON(http.StatusCreated, gin.H{
			"success": true,
			"pesan":   "Pesanan berhasil dibuat",
			"data":    pesananBaru,
		})
	}
}

// UpdateStatusPesanan godoc
// @Summary      Update status masak dapur
// @Description  Mengubah status pesanan menjadi dimasak atau selesai
// @Tags         Dapur
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      int                       true  "ID Pesanan"
// @Param        status  body      models.UpdateStatusInput  true  "Status Baru (dimasak / selesai)"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]string
// @Router       /pesanan/{id}/status [patch]
func UpdateStatusPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID pesanan tidak valid",
			})
			return
		}

		var input models.UpdateStatusInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Status harus diisi 'dimasak' atau 'selesai'",
			})
			return
		}

		statusBaru := strings.ToLower(strings.TrimSpace(input.StatusPesanan))
		if statusBaru != "pending" && statusBaru != "dimasak" && statusBaru != "selesai" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Status tidak valid, pilih 'pending', 'dimasak', atau 'selesai'",
			})
			return
		}

		var pesanan models.Pesanan
		if err := db.First(&pesanan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Pesanan tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] UpdateStatusPesanan find: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mencari pesanan",
			})
			return
		}

		if err := db.Model(&pesanan).Update("status_pesanan", statusBaru).Error; err != nil {
			log.Printf("[DB Error] UpdateStatusPesanan update: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memperbarui status dapur",
			})
			return
		}

		pesanan.StatusPesanan = statusBaru
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"pesan":   "Status pesanan diperbarui menjadi " + statusBaru,
			"data":    pesanan,
		})
	}
}

// BayarPesanan godoc
// @Summary      Pelunasan pembayaran pesanan
// @Description  Mengubah status bayar menjadi lunas dan mengembalikan status meja menjadi kosong
// @Tags         Pembayaran
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /pesanan/{id}/bayar [patch]
func BayarPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID pesanan tidak valid",
			})
			return
		}

		var pesanan models.Pesanan
		var clientErr string

		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&pesanan, id).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					clientErr = "Pesanan tidak ditemukan"
					return errors.New(clientErr)
				}
				return err
			}

			if pesanan.StatusBayar == "lunas" {
				clientErr = "Pesanan ini sudah dibayar sebelumnya"
				return errors.New(clientErr)
			}

			if err := tx.Model(&pesanan).Updates(map[string]interface{}{
				"status_bayar":   "lunas",
				"status_pesanan": "selesai",
			}).Error; err != nil {
				return err
			}

			if pesanan.MejaID > 0 {
				if err := tx.Model(&models.Meja{}).Where("id = ?", pesanan.MejaID).Update("status", "kosong").Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			if clientErr != "" {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"pesan":   clientErr,
				})
				return
			}
			log.Printf("[DB Error] BayarPesanan transaction: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memproses pembayaran",
			})
			return
		}

		db.Preload("Meja").Preload("Items.Menu").First(&pesanan, pesanan.ID)

		pesan := "Pembayaran lunas"
		if pesanan.MejaID > 0 {
			pesan = "Pembayaran lunas, meja kini kosong kembali"
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"pesan":   pesan,
			"data":    pesanan,
		})
	}
}

// GenerateQRMeja godoc
// @Summary      Generate gambar QR Code untuk meja restoran
// @Description  Menghasilkan gambar PNG QR Code berisi link pemesanan dengan parameter meja_id
// @Tags         Meja
// @Security     BearerAuth
// @Produce      image/png
// @Param        id   path      int  true  "ID Meja"
// @Success      200  {file}    binary
// @Router       /meja/{id}/qr [get]
func GenerateQRMeja(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID tidak valid",
			})
			return
		}

		var meja models.Meja
		if err := db.First(&meja, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Nomor meja tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] GenerateQRMeja: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memuat data meja",
			})
			return
		}

		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL == "" {
			frontendURL = os.Getenv("URL_FRONTEND")
		}
		if frontendURL == "" {
			if os.Getenv("VERCEL") == "1" {
				frontendURL = "https://smartresto-ai.vercel.app"
			} else {
				frontendURL = "http://localhost:5173"
			}
		}
		frontendURL = strings.TrimRight(frontendURL, "/")

		qrContent := fmt.Sprintf("%s/order?meja_id=%d&nomor_meja=%s", frontendURL, meja.ID, url.QueryEscape(meja.NomorMeja))

		pngBytes, err := qrcode.Encode(qrContent, qrcode.Medium, 256)
		if err != nil {
			log.Printf("[QR Error] GenerateQRMeja: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal membuat QR code",
			})
			return
		}

		ctx.Data(http.StatusOK, "image/png", pngBytes)
	}
}

// GenerateQRPesanan godoc
// @Summary      Generate gambar QR Code untuk nomor pesanan
// @Description  Menghasilkan gambar PNG QR Code berisi kode pesanan untuk ditunjukkan ke kasir atau tracking
// @Tags         Pesanan
// @Produce      image/png
// @Param        id   path      int  true  "ID Pesanan"
// @Success      200  {file}    binary
// @Router       /pesanan/{id}/qr [get]
func GenerateQRPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID pesanan tidak valid",
			})
			return
		}

		var pesanan models.Pesanan
		if err := db.First(&pesanan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Pesanan tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] GenerateQRPesanan: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memuat data pesanan",
			})
			return
		}

		pngBytes, err := qrcode.Encode(pesanan.KodePesanan, qrcode.Medium, 256)
		if err != nil {
			log.Printf("[QR Error] GenerateQRPesanan: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal membuat QR code pesanan",
			})
			return
		}

		ctx.Data(http.StatusOK, "image/png", pngBytes)
	}
}

// TrackPesanan godoc
// @Summary      Cek status pesanan berdasarkan kode pesanan (hasil scan QR)
// @Tags         Pesanan
// @Produce      json
// @Param        kode  path      string  true  "Kode Pesanan (contoh: ORD-20261213-A9F41C)"
// @Success      200   {object}  map[string]interface{}
// @Router       /pesanan/track/{kode} [get]
func TrackPesanan(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		kode := strings.ToUpper(strings.TrimSpace(ctx.Param("kode")))
		if len(kode) < 5 || len(kode) > 40 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Format kode pesanan tidak valid",
			})
			return
		}

		var pesanan models.Pesanan
		if err := db.Preload("Meja").Preload("Items.Menu").Where("kode_pesanan = ?", kode).First(&pesanan).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Nomor pesanan tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] TrackPesanan: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mencari pesanan",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    pesanan,
		})
	}
}
