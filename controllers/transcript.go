package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"gin-gorm-pg/functions"
	"gin-gorm-pg/models"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

type CreateTranscriptReq struct {
	URL  string `json:"url" binding:"required"`
	Lang string `json:"lang"`
}

type CreateTranscriptRes struct {
	Video      models.Video      `json:"video"`
	Transcript models.Transcript `json:"transcript"`
}

func CreateTranscript(c *gin.Context) {
	var req CreateTranscriptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	vid, err := functions.ParseYouTubeID(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	httpc := &http.Client{Timeout: 20 * time.Second}

	tracks, err := functions.FetchCaptionTracks(ctx, httpc, vid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// choose best track: preferred lang, else first
	chosen := tracks[0]
	if req.Lang != "" {
		for _, t := range tracks {
			if strings.EqualFold(t.LanguageCode, req.Lang) {
				chosen = t
				break
			}
		}
	}

	segments, err := functions.DownloadJSON3(ctx, httpc, chosen.BaseURL)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if len(segments) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no segments in caption track"})
		return
	}

	// Upsert Video (simple: create new each call; you can dedupe by youtube_id if you want)
	video := models.Video{
		YouTubeID:   vid,
		URL:         req.URL,
		Title:       "", // you can enrich later via playerResponse
		Channel:     "",
		Duration:    0,
		HasCaptions: true,
	}
	if err := models.DB.WithContext(ctx).Create(&video).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	segJSON, _ := json.Marshal(segments)
	tr := models.Transcript{
		VideoID:  video.ID,
		Lang:     chosen.LanguageCode,
		Name:     chosen.Name.SimpleText,
		Segments: datatypes.JSON(segJSON),
	}
	if err := models.DB.WithContext(ctx).Create(&tr).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, CreateTranscriptRes{Video: video, Transcript: tr})
}
