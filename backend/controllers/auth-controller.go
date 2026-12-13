package controllers

import (
	"backend-gin/models"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Register godoc
// @Summary      Daftarkan akun staf / admin baru
// @Tags         Auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      models.RegisterInput  true  "Data Akun Baru"
// @Success      201      {object}  map[string]interface{}
// @Router       /auth/register [post]
func Register(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.RegisterInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Data pendaftaran tidak lengkap atau format tidak valid",
			})
			return
		}

		username := strings.ToLower(strings.TrimSpace(input.Username))
		nama := strings.TrimSpace(input.Nama)
		if len(username) < 3 || len(nama) < 2 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Nama minimal 2 karakter dan username minimal 3 karakter",
			})
			return
		}

		if len(input.Password) < 8 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Password minimal 8 karakter",
			})
			return
		}

		role := strings.ToLower(strings.TrimSpace(input.Role))
		switch role {
		case "admin", "kasir":
		default:
			role = "kasir"
		}

		hashPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("[Auth Error] Register bcrypt: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal memproses keamanan akun",
			})
			return
		}

		user := models.User{
			Nama:     nama,
			Username: username,
			Password: string(hashPassword),
			Role:     role,
		}

		if err := db.Create(&user).Error; err != nil {
			errMsg := strings.ToLower(err.Error())
			if strings.Contains(errMsg, "unique") || strings.Contains(errMsg, "duplicate key") || strings.Contains(errMsg, "23505") {
				ctx.JSON(http.StatusConflict, gin.H{
					"success": false,
					"pesan":   "Username sudah digunakan",
				})
				return
			}
			log.Printf("[DB Error] Register create user: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal membuat akun baru",
			})
			return
		}

		user.Password = ""
		ctx.JSON(http.StatusCreated, gin.H{
			"success": true,
			"pesan":   "Akun berhasil dibuat",
			"data":    user,
		})
	}
}

// Login godoc
// @Summary      Login staf / admin untuk mendapatkan JWT Token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      models.LoginInput  true  "Username dan Password"
// @Success      200      {object}  map[string]interface{}
// @Router       /auth/login [post]
func Login(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input models.LoginInput
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"pesan":   "Username dan password wajib diisi",
			})
			return
		}

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			log.Println("[Auth Error] Login: JWT_SECRET belum diatur di environment")
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Konfigurasi autentikasi server belum lengkap",
			})
			return
		}

		var user models.User
		username := strings.ToLower(strings.TrimSpace(input.Username))
		if err := db.Where("username = ?", username).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				ctx.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"pesan":   "Username atau password salah",
				})
				return
			}
			log.Printf("[DB Error] Login query user: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Terjadi kesalahan pada server",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"pesan":   "Username atau password salah",
			})
			return
		}

		now := time.Now()
		claims := jwt.MapClaims{
			"user_id":  user.ID,
			"username": user.Username,
			"role":     user.Role,
			"iat":      now.Unix(),
			"exp":      now.Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(secret))
		if err != nil {
			log.Printf("[Auth Error] Login sign token: %v", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"pesan":   "Gagal membuat sesi login",
			})
			return
		}

		user.Password = ""
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"pesan":   "Login berhasil",
			"token":   tokenString,
			"user":    user,
		})
	}
}
