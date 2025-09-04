package handlers

import (
	"linkshare-mvp/database"
	"linkshare-mvp/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateLink(c *gin.Context) {
	var link models.Link

	if err := c.ShouldBindJSON(&link); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	link.UserID = "user1"

	if err := database.DB.Create(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create link"})
		return
	}

	c.JSON(http.StatusCreated, link)
}

func GetLinks(c *gin.Context) {
	var links []models.Link

	// Simple user filter for MVP
	if err := database.DB.Where("user_id = ?", "user1").Find(&links).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch links"})
		return
	}

	c.JSON(http.StatusOK, links)
}

func DeleteLink(c *gin.Context) {
	linkID := c.Param("id")

	result := database.DB.Where("id = ? AND user_id = ?", linkID, "user1").Delete(&models.Link{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete link"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Link deleted successfully"})
}
