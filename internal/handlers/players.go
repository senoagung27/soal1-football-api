package handlers

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/gorm"
)

type PlayerHandler struct {
	DB *gorm.DB
}

type playerCreate struct {
	Name         string             `json:"name" binding:"required,max=200"`
	HeightCM     int                `json:"height_cm" binding:"required,min=100,max=230"`
	WeightKG     int                `json:"weight_kg" binding:"required,min=30,max=150"`
	Position     models.PlayerPosition `json:"position" binding:"required"`
	JerseyNumber int                `json:"jersey_number" binding:"required,min=0,max=999"`
}

var allowedPositions = []models.PlayerPosition{
	models.PositionForward,
	models.PositionMid,
	models.PositionDefender,
	models.PositionKeeper,
}

func validPosition(p models.PlayerPosition) bool {
	return slices.Contains(allowedPositions, p)
}

func (h *PlayerHandler) ListByTeam(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("teamId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team id"})
		return
	}
	var players []models.Player
	if err := h.DB.Where("team_id = ?", tid).Order("jersey_number asc").Find(&players).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": players})
}

func (h *PlayerHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var p models.Player
	if err := h.DB.Preload("Team").First(&p, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *PlayerHandler) Create(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("teamId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team id"})
		return
	}
	var body playerCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !validPosition(body.Position) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "position must be one of penyerang, gelandang, bertahan, penjaga_gawang"})
		return
	}
	var team models.Team
	if err := h.DB.First(&team, "id = ?", tid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team not found"})
		return
	}
	p := models.Player{
		TeamID:       tid,
		Name:         body.Name,
		HeightCM:     body.HeightCM,
		WeightKG:     body.WeightKG,
		Position:     body.Position,
		JerseyNumber: body.JerseyNumber,
	}
	if err := h.DB.Create(&p).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": p})
}

func (h *PlayerHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body playerCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !validPosition(body.Position) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid position"})
		return
	}
	var p models.Player
	if err := h.DB.First(&p, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player not found"})
		return
	}
	p.Name = body.Name
	p.HeightCM = body.HeightCM
	p.WeightKG = body.WeightKG
	p.Position = body.Position
	p.JerseyNumber = body.JerseyNumber
	if err := h.DB.Save(&p).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *PlayerHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res := h.DB.Delete(&models.Player{}, "id = ?", id)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "player not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "player soft-deleted"})
}
