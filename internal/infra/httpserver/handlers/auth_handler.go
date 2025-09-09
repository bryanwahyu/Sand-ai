package handlers

import (
    "encoding/json"
    "net/http"

    "socialgame/internal/application/auth"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/dto"
)

type AuthHandler struct {
    svc *auth.Service
    // @title Social Game API
    // @version 1.0
    // @description Backend for social multiplayer game.
    // @BasePath /
}

func NewAuthHandler(svc *auth.Service) *AuthHandler { return &AuthHandler{svc: svc} }

// Login godoc
// @Summary Login
// @Description Verify email & password, return opaque token
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body dto.LoginReq true "Login"
// @Success 200 {object} dto.LoginResp
// @Failure 401 {object} map[string]string
// @Router /v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req dto.LoginReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    token, uid, err := h.svc.Login(r.Context(), req.Email, req.Password)
    if err != nil {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }
    middleware.RespondJSON(w, http.StatusOK, dto.LoginResp{Token: token, UserID: int64(uid)})
}
