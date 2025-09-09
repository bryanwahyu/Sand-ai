package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    appbattle "socialgame/internal/application/battle"
    appgroup "socialgame/internal/application/group"
    appleader "socialgame/internal/application/leaderboard"
    dom "socialgame/internal/domain/battle"
    domgrp "socialgame/internal/domain/group"
    "socialgame/internal/infra/httpserver/middleware"
)

type BotHandler struct {
    groups *appgroup.Service
    battle *appbattle.Service
    lb     *appleader.Service
}

func NewBotHandler(g *appgroup.Service, b *appbattle.Service, l *appleader.Service) *BotHandler {
    return &BotHandler{groups: g, battle: b, lb: l}
}

type BotReq struct { Text string `json:"text"` }
type BotResp struct { Text string `json:"text"` }

// @Summary Bot webhook
// @Tags bot
// @Accept json
// @Produce json
// @Param payload body BotReq true "Command"
// @Success 200 {object} BotResp
// @Router /v1/bot/webhook [post]
func (h *BotHandler) Webhook(w http.ResponseWriter, r *http.Request) {
    var req BotReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    parts := strings.Fields(req.Text)
    if len(parts) == 0 { middleware.RespondJSON(w, 200, BotResp{Text: "Unknown command"}); return }
    cmd := strings.TrimPrefix(parts[0], "/")
    switch cmd {
    case "join":
        if len(parts) < 2 { middleware.RespondJSON(w, 200, BotResp{Text: "Usage: /join <groupId>"}); return }
        gid, _ := strconv.ParseInt(parts[1], 10, 64)
        uidStr, _ := r.Context().Value(middleware.ContextUserID).(string)
        uid, _ := strconv.ParseInt(uidStr, 10, 64)
        if err := h.groups.Join(domgrp.ID(gid), uid); err != nil { middleware.RespondJSON(w, 200, BotResp{Text: "Join failed"}); return }
        middleware.RespondJSON(w, 200, BotResp{Text: "Joined group"})
    case "rank":
        season := "current"
        if len(parts) >= 2 { season = parts[1] }
        tops, err := h.lb.Top(season, 5)
        if err != nil { middleware.RespondJSON(w, 200, BotResp{Text: "Rank error"}); return }
        var b strings.Builder
        b.WriteString("Top 5\n")
        for _, e := range tops { b.WriteString(strconv.FormatInt(e.Rank,10)+". "+strconv.FormatInt(e.UserID,10)+" ("+strconv.FormatFloat(e.Score,'f',0,64)+")\n") }
        middleware.RespondJSON(w, 200, BotResp{Text: b.String()})
    case "battle":
        if len(parts) < 3 { middleware.RespondJSON(w, 200, BotResp{Text: "Usage: /battle <groupA> <groupB>"}); return }
        a, _ := strconv.ParseInt(parts[1], 10, 64)
        b, _ := strconv.ParseInt(parts[2], 10, 64)
        id, err := h.battle.Start(dom.GroupRef{ID: a}, dom.GroupRef{ID: b})
        if err != nil { middleware.RespondJSON(w, 200, BotResp{Text: "Battle start error"}); return }
        middleware.RespondJSON(w, 200, BotResp{Text: "Battle started: "+string(id)})
    default:
        middleware.RespondJSON(w, 200, BotResp{Text: "Unknown command"})
    }
}

// no alias needed

