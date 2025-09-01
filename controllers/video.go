package controllers

import (
	"net/http"

	"gin-gorm-pg/models"

	"github.com/gin-gonic/gin"
)

// GET Video Transcript By Youtube ID
func GetVideoTranscriptByYouTubeID(c *gin.Context) {
	yid := c.Param("youtube_id")
	var v models.Video
	if err := models.DB.Where("you_tube_id = ?", yid).Preload("Transcripts").First(&v).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
		return
	}

	c.JSON(http.StatusOK, v)
}
