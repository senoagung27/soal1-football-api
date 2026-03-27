package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/gorm"
)

type TeamHandler struct {
	DB *gorm.DB
}

type teamCreate struct {
	Name        string `json:"name" binding:"required,min=1,max=200"`
	LogoURL     string `json:"logo_url" binding:"max=2048"`
	FoundedYear int    `json:"founded_year" binding:"required,min=1800"`
	Address     string `json:"address" binding:"required,max=500"`
	City        string `json:"city" binding:"required,max=120"`
}

func (h *TeamHandler) List(c *gin.Context) {
	var teams []models.Team
	if err := h.DB.Order("name asc").Find(&teams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": teams})
}

func (h *TeamHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var t models.Team
	if err := h.DB.First(&t, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": t})
}

func (h *TeamHandler) Create(c *gin.Context) {
	var body teamCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t := models.Team{
		Name:        body.Name,
		LogoURL:     body.LogoURL,
		FoundedYear: body.FoundedYear,
		Address:     body.Address,
		City:        body.City,
	}
	if err := h.DB.Create(&t).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": t})
}

func (h *TeamHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body teamCreate
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var t models.Team
	if err := h.DB.First(&t, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team not found"})
		return
	}
	t.Name = body.Name
	t.LogoURL = body.LogoURL
	t.FoundedYear = body.FoundedYear
	t.Address = body.Address
	t.City = body.City
	if err := h.DB.Save(&t).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": t})
}

func (h *TeamHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res := h.DB.Delete(&models.Team{}, "id = ?", id)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "team not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "team soft-deleted"})
}
