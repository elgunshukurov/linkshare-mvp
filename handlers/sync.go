package handlers

import (
	"encoding/base64"
	"linkshare-mvp/database"
	"linkshare-mvp/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

func CreateSyncToken(c *gin.Context) {
	var request struct {
		DeviceName string `json:"device_name"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	syncToken := models.SyncToken{
		UserID:     "user1",
		DeviceName: request.DeviceName,
	}

	if err := database.DB.Create(&syncToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sync token"})
		return
	}

	c.JSON(http.StatusCreated, syncToken)
}

func GetLinksByToken(c *gin.Context) {
	token := c.Param("token")

	var syncToken models.SyncToken
	if err := database.DB.Where("token = ?", token).First(&syncToken).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	database.DB.Model(&syncToken).Update("last_sync", time.Now())

	var links []models.Link
	if err := database.DB.Where("user_id = ?", syncToken.UserID).Find(&links).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch links"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_name": syncToken.DeviceName,
		"last_sync":   syncToken.LastSync,
		"links":       links,
	})
}

func CreateLinkByToken(c *gin.Context) {
	token := c.Param("token")

	var syncToken models.SyncToken
	if err := database.DB.Where("token = ?", token).First(&syncToken).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	var link models.Link
	if err := c.ShouldBindJSON(&link); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	link.UserID = syncToken.UserID

	if err := database.DB.Create(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create link"})
		return
	}

	c.JSON(http.StatusCreated, link)
}

func GetSyncTokens(c *gin.Context) {
	var tokens []models.SyncToken

	if err := database.DB.Where("user_id = ?", "user1").Find(&tokens).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch devices"})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

func GetSyncQRCode(c *gin.Context) {
	token := c.Param("token")

	var syncToken models.SyncToken
	if err := database.DB.Where("token = ?", token).First(&syncToken).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	syncURL := "http://localhost:8080/api/v1/sync/" + token + "/links"

	png, err := qrcode.Encode(syncURL, qrcode.Medium, 256)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate QR code"})
		return
	}

	encoded := base64.StdEncoding.EncodeToString(png)

	c.JSON(http.StatusOK, gin.H{
		"device_name":    syncToken.DeviceName,
		"token":          token,
		"sync_url":       syncURL,
		"qr_code_base64": "data:image/png;base64," + encoded,
		"message":        "Scan this QR code on another device to sync links",
	})
}
