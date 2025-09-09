package handlers

import (
    "net/http"
    "strconv"

    app "socialgame/internal/application/leaderboard"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/dto"
)

type LeaderboardHandler struct{ svc *app.Service }

func NewLeaderboardHandler(s *app.Service) *LeaderboardHandler { return &LeaderboardHandler{svc: s} }

// @Summary Global leaderboard
// @Tags leaderboard
// @Produce json
// @Param season query string true "Season" example(2025Q3)
// @Param limit query int false "Limit" default(50)
// @Success 200 {array} dto.LeaderboardEntry
// @Router /v1/leaderboard/global [get]
func (h *LeaderboardHandler) Global(w http.ResponseWriter, r *http.Request) {
    season := r.URL.Query().Get("season")
    if season == "" { http.Error(w, "missing season", 400); return }
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    if limit <= 0 { limit = 50 }
    tops, err := h.svc.Top(season, limit)
    if err != nil { http.Error(w, err.Error(), 500); return }
    out := make([]dto.LeaderboardEntry, 0, len(tops))
    for _, e := range tops { out = append(out, dto.LeaderboardEntry{UserID: e.UserID, Score: e.Score, Rank: e.Rank}) }
    middleware.RespondJSON(w, 200, out)
}

