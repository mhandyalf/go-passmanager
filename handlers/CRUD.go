package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mhandyalf/go-passmanager/models"
	"github.com/mhandyalf/go-passmanager/repository"
	"github.com/mhandyalf/go-passmanager/utils"
	"gorm.io/gorm"
)

var pwdRepo repository.PasswordRepository

// InitHandlers initializes handler-level dependencies.
func InitHandlers(p repository.PasswordRepository) {
	pwdRepo = p
}

// CreatePassword ...
func CreatePassword(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var input struct {
		Title    string `json:"title" binding:"required"`
		Username string `json:"username"`
		Password string `json:"password" binding:"required"`
		Tags     string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	encryptedPassword, err := utils.EncryptAES(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt password"})
		return
	}

	password := models.Password{
		Title:             input.Title,
		Username:          input.Username,
		EncryptedPassword: encryptedPassword,
		Tags:              input.Tags,
		UserID:            userID,
	}

	if err := pwdRepo.Create(&password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": password})
}

// GetPasswords ...
func GetPasswords(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	passwords, err := pwdRepo.GetByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch passwords"})
		return
	}

	for i := range passwords {
		decrypted, err := utils.DecryptAES(passwords[i].EncryptedPassword)
		if err != nil {
			log.Printf("[GetPasswords] failed to decrypt stored vault data")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read vault data"})
			return
		}
		passwords[i].DecryptedPassword = decrypted
	}

	c.JSON(http.StatusOK, gin.H{"data": passwords})
}

// UpdatePassword ...
func UpdatePassword(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var input models.UpdatePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var password *models.Password
	p, err := pwdRepo.GetByIDAndUserID(c.Param("id"), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Password not found"})
		return
	}
	password = p

	updates := map[string]interface{}{
		"title":    input.Title,
		"username": input.Username,
		"tags":     input.Tags,
	}

	if input.Password != "" {
		encryptedPassword, err := utils.EncryptAES(input.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt password"})
			return
		}
		updates["encrypted_password"] = encryptedPassword
	}

	if err := pwdRepo.Update(password, userID, updates); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Password not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	// reload to return fresh data
	updated, err := pwdRepo.GetByIDAndUserID(c.Param("id"), userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"data": password})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": updated})
}

// DeletePassword ...
func DeletePassword(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	p, err := pwdRepo.GetByIDAndUserID(c.Param("id"), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Password not found"})
		return
	}

	if err := pwdRepo.Delete(p, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Password not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}
