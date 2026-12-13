package controllers

import (
	"backend-gin/models"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func escapeLikeQuery(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func isDuplicateDBError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate key") || strings.Contains(msg, "23505")
}

// GetMenu godoc
// @Summary      Ambil semua daftar menu
// @Tags         Menu
// @Produce      json
// @Param        search    query     string  false  "Cari nama menu"
// @Param        kategori  query     string  false  "Filter kategori"
// @Param        page      query     int     false  "Nomor halaman"
// @Param        limit     query     int     false  "Jumlah data per halaman"
// @Success      200       {object}  map[string]interface{}
// @Router       /menu [get]
func GetMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var daftarMenu []models.Menu

		search := strings.TrimSpace(ctx.Query("search"))
		kategori := strings.TrimSpace(ctx.Query("kategori"))

		if utf8.RuneCountInString(search) > 100 {
			search = string([]rune(search)[:100])
		}

		page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}

		limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
		if err != nil || limit < 1 || limit > 50 {
			limit = 10
		}

		query := db.Model(&models.Menu{})

		if search != "" {
			escaped := escapeLikeQuery(strings.ToLower(search))
			query = query.Where("LOWER(nama) LIKE ? ESCAPE '\\'", "%"+escaped+"%")
		}

		if kategori != "" {
			query = query.Where("LOWER(kategori) = ?", strings.ToLower(kategori))
		}

		var totalData int64
		if err := query.Count(&totalData).Error; err != nil {
			log.Printf("[DB Error] GetMenu count: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal menghitung data menu",
			})
			return
		}

		offset := (page - 1) * limit
		if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&daftarMenu).Error; err != nil {
			log.Printf("[DB Error] GetMenu find: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mengambil data menu",
			})
			return
		}

		totalPages := int(math.Ceil(float64(totalData) / float64(limit)))

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    daftarMenu,
			"meta": gin.H{
				"page":        page,
				"limit":       limit,
				"total_data":  totalData,
				"total_pages": totalPages,
			},
		})
	}
}

// TambahMenu godoc
// @Summary      Tambah menu baru
// @Description  Menambahkan item makanan atau minuman baru ke database
// @Tags         Menu
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        menu  body      models.Menu  true  "Data Menu Baru"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /menu [post]
func TambahMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.Menu

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Format data menu tidak valid",
			})
			return
		}

		input.Nama = strings.TrimSpace(input.Nama)
		input.Kategori = strings.ToLower(strings.TrimSpace(input.Kategori))

		if utf8.RuneCountInString(input.Nama) < 3 || utf8.RuneCountInString(input.Nama) > 100 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Nama menu harus antara 3 sampai 100 karakter",
			})
			return
		}

		if input.Kategori == "" || utf8.RuneCountInString(input.Kategori) > 50 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Kategori wajib diisi (maksimal 50 karakter)",
			})
			return
		}

		if input.Harga <= 0 || input.Harga > 100000000 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Harga harus lebih dari 0 dan valid",
			})
			return
		}

		var existing models.Menu
		if err := db.Where("LOWER(nama) = ?", strings.ToLower(input.Nama)).First(&existing).Error; err == nil {
			ctx.JSON(http.StatusConflict, gin.H{
				"success": false,
				"pesan":   "Menu sudah terdaftar",
			})
			return
		}

		menu := models.Menu{
			Nama:     input.Nama,
			Kategori: input.Kategori,
			Harga:    input.Harga,
			Tersedia: true,
		}

		if err := db.Create(&menu).Error; err != nil {
			if isDuplicateDBError(err) {
				ctx.JSON(http.StatusConflict, gin.H{
					"success": false,
					"pesan":   "Menu sudah terdaftar",
				})
				return
			}
			log.Printf("[DB Error] TambahMenu: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal menyimpan menu",
			})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"success": true,
			"pesan":   "Menu berhasil ditambahkan",
			"data":    menu,
		})
	}
}

// UbahMenu godoc
// @Summary      Ubah data menu
// @Description  Memperbarui nama, kategori, atau harga menu berdasarkan ID
// @Tags         Menu
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "ID Menu"
// @Param        menu  body      models.Menu  true  "Data Menu yang Diperbarui"
// @Success      200   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]string
// @Router       /menu/{id} [put]
func UbahMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID menu tidak valid",
			})
			return
		}

		var menu models.Menu
		if err := db.First(&menu, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Menu tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] UbahMenu find: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mencari menu",
			})
			return
		}

		var input models.Menu
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Format data menu tidak valid",
			})
			return
		}

		input.Nama = strings.TrimSpace(input.Nama)
		input.Kategori = strings.ToLower(strings.TrimSpace(input.Kategori))

		if utf8.RuneCountInString(input.Nama) < 3 || utf8.RuneCountInString(input.Nama) > 100 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Nama menu harus antara 3 sampai 100 karakter",
			})
			return
		}

		if input.Kategori == "" || utf8.RuneCountInString(input.Kategori) > 50 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Kategori wajib diisi (maksimal 50 karakter)",
			})
			return
		}

		if input.Harga <= 0 || input.Harga > 100000000 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Harga harus lebih dari 0 dan valid",
			})
			return
		}

		var duplicate models.Menu
		if err := db.Where("LOWER(nama) = ? AND id <> ?", strings.ToLower(input.Nama), id).First(&duplicate).Error; err == nil {
			ctx.JSON(http.StatusConflict, gin.H{
				"success": false,
				"pesan":   "Nama menu sudah digunakan",
			})
			return
		}

		if err := db.Model(&menu).Updates(map[string]interface{}{
			"nama":     input.Nama,
			"kategori": input.Kategori,
			"harga":    input.Harga,
			"tersedia": input.Tersedia,
		}).Error; err != nil {
			if isDuplicateDBError(err) {
				ctx.JSON(http.StatusConflict, gin.H{
					"success": false,
					"pesan":   "Nama menu sudah digunakan",
				})
				return
			}
			log.Printf("[DB Error] UbahMenu update: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mengubah menu",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"pesan":   "Menu berhasil diubah",
			"data":    menu,
		})
	}
}

// HapusMenu godoc
// @Summary      Hapus menu
// @Description  Menghapus data menu dari database berdasarkan ID
// @Tags         Menu
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID Menu"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /menu/{id} [delete]
func HapusMenu(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "ID menu tidak valid",
			})
			return
		}

		var menu models.Menu
		if err := db.First(&menu, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"pesan":   "Menu tidak ditemukan",
				})
				return
			}
			log.Printf("[DB Error] HapusMenu find: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mencari menu",
			})
			return
		}

		var jumlahDipakai int64
		if err := db.Model(&models.DetailPesanan{}).Where("menu_id = ?", id).Count(&jumlahDipakai).Error; err == nil && jumlahDipakai > 0 {
			ctx.JSON(http.StatusConflict, gin.H{
				"success": false,
				"pesan":   "Menu sudah memiliki riwayat pesanan. Ubah status menjadi tidak tersedia saja.",
			})
			return
		}

		if err := db.Delete(&menu).Error; err != nil {
			log.Printf("[DB Error] HapusMenu delete: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal menghapus menu",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"pesan":   "Menu berhasil dihapus",
		})
	}
}

// GetMeja godoc
// @Summary      Ambil semua daftar meja
// @Tags         Meja
// @Produce      json
// @Param        status  query     string  false  "Filter status meja (kosong / terisi)"
// @Success      200     {object}  map[string]interface{}
// @Router       /meja [get]
func GetMeja(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var daftarMeja []models.Meja

		status := strings.ToLower(strings.TrimSpace(ctx.Query("status")))
		if status != "" && status != "kosong" && status != "terisi" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Filter status meja hanya mendukung 'kosong' atau 'terisi'",
			})
			return
		}

		query := db.Model(&models.Meja{})
		if status != "" {
			query = query.Where("LOWER(status) = ?", status)
		}

		if err := query.Order("nomor_meja ASC").Find(&daftarMeja).Error; err != nil {
			log.Printf("[DB Error] GetMeja: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal mengambil data meja",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    daftarMeja,
		})
	}
}

// TambahMeja godoc
// @Summary      Tambah meja baru
// @Description  Mendaftarkan nomor meja baru dengan status awal kosong
// @Tags         Meja
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        meja  body      models.Meja  true  "Data Meja Baru"
// @Success      201   {object}  map[string]interface{}
// @Router       /meja [post]
func TambahMeja(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.Meja

		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Format data meja tidak valid",
			})
			return
		}

		input.NomorMeja = strings.ToUpper(strings.TrimSpace(input.NomorMeja))
		if input.NomorMeja == "" || utf8.RuneCountInString(input.NomorMeja) > 20 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Nomor meja wajib diisi (maksimal 20 karakter)",
			})
			return
		}

		var existing models.Meja
		if err := db.Where("LOWER(nomor_meja) = ?", strings.ToLower(input.NomorMeja)).First(&existing).Error; err == nil {
			ctx.JSON(http.StatusConflict, gin.H{
				"success": false,
				"pesan":   "Nomor meja sudah terdaftar",
			})
			return
		}

		meja := models.Meja{
			NomorMeja: input.NomorMeja,
			Status:    "kosong",
		}

		if err := db.Create(&meja).Error; err != nil {
			if isDuplicateDBError(err) {
				ctx.JSON(http.StatusConflict, gin.H{
					"success": false,
					"pesan":   "Nomor meja sudah terdaftar",
				})
				return
			}
			log.Printf("[DB Error] TambahMeja: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal menyimpan meja",
			})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"success": true,
			"pesan":   "Meja berhasil ditambahkan",
			"data":    meja,
		})
	}
}
