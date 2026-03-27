package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/gorm"
)

type MatchHandler struct {
	DB *gorm.DB
}

type matchCreate struct {
	HomeTeamID uuid.UUID `json:"home_team_id" binding:"required"`
	AwayTeamID uuid.UUID `json:"away_team_id" binding:"required"`
	MatchDate  string    `json:"match_date" binding:"required"` // YYYY-MM-DD
	MatchTime  string    `json:"match_time" binding:"required"` // HH:MM
}

func (h *MatchHandler) List(c *gin.Context) {
	var matches []models.Match
	if err := h.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Result").
		Order("match_date asc").Order("match_time asc").Find(&matches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": matches})
}

func (h *MatchHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var m models.Match
	if err := h.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Result.Goals.Player").
		First(&m, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": m})
}

func (h *MatchHandler) Create(c *gin.Context) {
	var body matchCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.HomeTeamID == body.AwayTeamID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "home and away team must differ"})
		return
	}
	d, err := time.Parse("2006-01-02", body.MatchDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match_date must be YYYY-MM-DD"})
		return
	}
	if _, err := time.Parse("15:04", body.MatchTime); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match_time must be HH:MM (24h)"})
		return
	}
	var hc, ac int64
	h.DB.Model(&models.Team{}).Where("id = ?", body.HomeTeamID).Count(&hc)
	h.DB.Model(&models.Team{}).Where("id = ?", body.AwayTeamID).Count(&ac)
	if hc == 0 || ac == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "home or away team not found"})
		return
	}
	m := models.Match{
		HomeTeamID: body.HomeTeamID,
		AwayTeamID: body.AwayTeamID,
		MatchDate:  d,
		MatchTime:  body.MatchTime,
	}
	if err := h.DB.Create(&m).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.DB.Preload("HomeTeam").Preload("AwayTeam").First(&m, "id = ?", m.ID)
	c.JSON(http.StatusCreated, gin.H{"data": m})
}

func (h *MatchHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body matchCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.HomeTeamID == body.AwayTeamID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "home and away team must differ"})
		return
	}
	d, err := time.Parse("2006-01-02", body.MatchDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match_date"})
		return
	}
	if _, err := time.Parse("15:04", body.MatchTime); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match_time"})
		return
	}
	var m models.Match
	if err := h.DB.First(&m, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	m.HomeTeamID = body.HomeTeamID
	m.AwayTeamID = body.AwayTeamID
	m.MatchDate = d
	m.MatchTime = body.MatchTime
	if err := h.DB.Save(&m).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.DB.Preload("HomeTeam").Preload("AwayTeam").First(&m, "id = ?", m.ID)
	c.JSON(http.StatusOK, gin.H{"data": m})
}

func (h *MatchHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res := h.DB.Delete(&models.Match{}, "id = ?", id)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "match soft-deleted"})
}
