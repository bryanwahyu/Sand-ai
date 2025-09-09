package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    app "socialgame/internal/application/social"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/dto"
)

type SocialHandler struct{ svc *app.Service }

func NewSocialHandler(s *app.Service) *SocialHandler { return &SocialHandler{svc: s} }

// @Summary Send gift
// @Tags social
// @Security BearerAuth
// @Accept json
// @Param payload body dto.GiftReq true "Gift"
// @Success 204 {string} string ""
// @Router /v1/social/gifts [post]
func (h *SocialHandler) Gift(w http.ResponseWriter, r *http.Request) {
    var req dto.GiftReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    fromStr, _ := r.Context().Value(middleware.ContextUserID).(string)
    from, _ := strconv.ParseInt(fromStr, 10, 64)
    if err := h.svc.SendGift(r.Context(), from, req.ToUser, req.Item); err != nil { http.Error(w, err.Error(), 429); return }
    w.WriteHeader(204)
}

// @Summary Request help
// @Tags social
// @Security BearerAuth
// @Accept json
// @Param payload body dto.HelpReq true "Help"
// @Success 204 {string} string ""
// @Router /v1/social/help [post]
func (h *SocialHandler) Help(w http.ResponseWriter, r *http.Request) {
    var req dto.HelpReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    fromStr, _ := r.Context().Value(middleware.ContextUserID).(string)
    uid, _ := strconv.ParseInt(fromStr, 10, 64)
    if err := h.svc.RequestHelp(r.Context(), uid, req.Topic); err != nil { http.Error(w, err.Error(), 429); return }
    w.WriteHeader(204)
}
