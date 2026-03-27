package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/gorm"
)

type ResultHandler struct {
	DB *gorm.DB
}

type goalInput struct {
	PlayerID       uuid.UUID `json:"player_id" binding:"required"`
	OccurredMinute int       `json:"occurred_minute" binding:"required,min=0,max=200"`
}

type resultBody struct {
	HomeScore int         `json:"home_score" binding:"required,min=0"`
	AwayScore int         `json:"away_score" binding:"required,min=0"`
	Goals     []goalInput `json:"goals"`
}

func (h *ResultHandler) CreateOrReplace(c *gin.Context, replace bool) {
	mid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match id"})
		return
	}
	var body resultBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := h.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var m models.Match
	if err := tx.First(&m, "id = ?", mid).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}

	var existing models.MatchResult
	hasExisting := tx.Where("match_id = ?", mid).First(&existing).Error == nil
	if hasExisting && !replace {
		tx.Rollback()
		c.JSON(http.StatusConflict, gin.H{"error": "result already exists; use PUT to update"})
		return
	}

	homeGoals := 0
	awayGoals := 0
	playerIDs := make([]uuid.UUID, 0, len(body.Goals))
	for _, g := range body.Goals {
		playerIDs = append(playerIDs, g.PlayerID)
	}
	if len(playerIDs) == 0 && (body.HomeScore > 0 || body.AwayScore > 0) {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "goals required when score > 0"})
		return
	}

	pmap := make(map[uuid.UUID]models.Player)
	if len(playerIDs) > 0 {
		var players []models.Player
		if err := tx.Preload("Team").Find(&players, "id IN ?", playerIDs).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if len(players) != len(playerIDs) {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "one or more players not found"})
			return
		}
		for _, p := range players {
			pmap[p.ID] = p
		}
	}

	for _, g := range body.Goals {
		pl := pmap[g.PlayerID]
		switch pl.TeamID {
		case m.HomeTeamID:
			homeGoals++
		case m.AwayTeamID:
			awayGoals++
		default:
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "player not in this match: " + pl.Name})
			return
		}
	}

	if homeGoals != body.HomeScore || awayGoals != body.AwayScore {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "goal events must match home_score and away_score"})
		return
	}

	var res models.MatchResult
	if hasExisting {
		res = existing
		res.HomeScore = body.HomeScore
		res.AwayScore = body.AwayScore
		if err := tx.Save(&res).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := tx.Where("match_result_id = ?", res.ID).Delete(&models.Goal{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		res = models.MatchResult{
			MatchID:   mid,
			HomeScore: body.HomeScore,
			AwayScore: body.AwayScore,
		}
		if err := tx.Create(&res).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	for _, g := range body.Goals {
		gRow := models.Goal{
			MatchResultID:  res.ID,
			PlayerID:       g.PlayerID,
			OccurredMinute: g.OccurredMinute,
		}
		if err := tx.Create(&gRow).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	_ = h.DB.Preload("Goals.Player").First(&res, "id = ?", res.ID)
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *ResultHandler) PostResult(c *gin.Context) {
	h.CreateOrReplace(c, false)
}

func (h *ResultHandler) PutResult(c *gin.Context) {
	h.CreateOrReplace(c, true)
}

func (h *ResultHandler) DeleteResult(c *gin.Context) {
	mid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match id"})
		return
	}
	tx := h.DB.Begin()
	var res models.MatchResult
	if err := tx.Where("match_id = ?", mid).First(&res).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "result not found"})
		return
	}
	if err := tx.Where("match_result_id = ?", res.ID).Delete(&models.Goal{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := tx.Delete(&res).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "match result soft-deleted"})
}
