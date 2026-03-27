package handlers

import (
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/gorm"
)

type ReportHandler struct {
	DB *gorm.DB
}

type matchSortKey struct {
	Date time.Time
	Time string
	ID   uuid.UUID
}

func lessKey(a, b matchSortKey) bool {
	if !a.Date.Equal(b.Date) {
		return a.Date.Before(b.Date)
	}
	if a.Time != b.Time {
		return a.Time < b.Time
	}
	return a.ID.String() < b.ID.String()
}

func (h *ReportHandler) MatchReport(c *gin.Context) {
	mid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match id"})
		return
	}

	var m models.Match
	if err := h.DB.Preload("HomeTeam").Preload("AwayTeam").First(&m, "id = ?", mid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match not found"})
		return
	}
	var res models.MatchResult
	if err := h.DB.Preload("Goals.Player").First(&res, "match_id = ?", mid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "match has no result yet"})
		return
	}

	status := "Draw"
	if res.HomeScore > res.AwayScore {
		status = "Tim Home Menang"
	} else if res.AwayScore > res.HomeScore {
		status = "Tim Away Menang"
	}

	// Top scorer(s) in this match
	counts := map[uuid.UUID]int{}
	for _, g := range res.Goals {
		counts[g.PlayerID]++
	}
	maxG := 0
	for _, n := range counts {
		if n > maxG {
			maxG = n
		}
	}
	topPlayers := make([]gin.H, 0)
	if maxG > 0 {
		for _, g := range res.Goals {
			if counts[g.PlayerID] == maxG {
				seen := false
				for _, p := range topPlayers {
					if p["player_id"] == g.PlayerID.String() {
						seen = true
						break
					}
				}
				if !seen {
					topPlayers = append(topPlayers, gin.H{
						"player_id":   g.PlayerID.String(),
						"player_name": g.Player.Name,
						"goals":       maxG,
					})
				}
			}
		}
	}

	// All completed matches up to and including this one (by schedule order)
	type row struct {
		Match  models.Match
		Result models.MatchResult
	}
	var matches []models.Match
	_ = h.DB.Preload("HomeTeam").Preload("AwayTeam").Find(&matches)
	var results []models.MatchResult
	_ = h.DB.Find(&results)
	resByMatch := map[uuid.UUID]models.MatchResult{}
	for _, r := range results {
		resByMatch[r.MatchID] = r
	}

	rows := make([]row, 0)
	for _, mm := range matches {
		if r, ok := resByMatch[mm.ID]; ok {
			rows = append(rows, row{Match: mm, Result: r})
		}
	}
	selfKey := matchSortKey{Date: m.MatchDate, Time: m.MatchTime, ID: m.ID}
	sort.Slice(rows, func(i, j int) bool {
		ki := matchSortKey{Date: rows[i].Match.MatchDate, Time: rows[i].Match.MatchTime, ID: rows[i].Match.ID}
		kj := matchSortKey{Date: rows[j].Match.MatchDate, Time: rows[j].Match.MatchTime, ID: rows[j].Match.ID}
		return lessKey(ki, kj)
	})

	homeWins := 0
	awayWins := 0
	for _, rw := range rows {
		k := matchSortKey{Date: rw.Match.MatchDate, Time: rw.Match.MatchTime, ID: rw.Match.ID}
		if lessKey(selfKey, k) {
			break
		}
		hr := rw.Result
		var winID *uuid.UUID
		if hr.HomeScore > hr.AwayScore {
			winID = &rw.Match.HomeTeamID
		} else if hr.AwayScore > hr.HomeScore {
			winID = &rw.Match.AwayTeamID
		}
		if winID != nil {
			if *winID == m.HomeTeamID {
				homeWins++
			}
			if *winID == m.AwayTeamID {
				awayWins++
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"match": gin.H{
				"id":           m.ID.String(),
				"match_date":   m.MatchDate.Format("2006-01-02"),
				"match_time":   m.MatchTime,
				"home_team":    m.HomeTeam,
				"away_team":    m.AwayTeam,
				"final_score":  gin.H{"home": res.HomeScore, "away": res.AwayScore},
				"final_status": status,
			},
			"top_scorers": topPlayers,
			"cumulative_wins_until_match": gin.H{
				"home_team_id":   m.HomeTeamID.String(),
				"home_team_name": m.HomeTeam.Name,
				"home_wins":      homeWins,
				"away_team_id":   m.AwayTeamID.String(),
				"away_team_name": m.AwayTeam.Name,
				"away_wins":      awayWins,
			},
		},
	})
}
