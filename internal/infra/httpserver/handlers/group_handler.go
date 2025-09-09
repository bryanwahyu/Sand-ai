package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    app "socialgame/internal/application/group"
    dom "socialgame/internal/domain/group"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/dto"
)

type GroupHandler struct{ svc *app.Service }

func NewGroupHandler(s *app.Service) *GroupHandler { return &GroupHandler{svc: s} }

// @Summary Create group
// @Tags groups
// @Accept json
// @Produce json
// @Param payload body dto.CreateGroupReq true "Create Group"
// @Success 200 {object} dto.GroupResp
// @Security BearerAuth
// @Router /v1/groups [post]
func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateGroupReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    uidStr, _ := r.Context().Value(middleware.ContextUserID).(string)
    ownerID, _ := strconv.ParseInt(uidStr, 10, 64)
    g, err := h.svc.Create(req.Name, ownerID)
    if err != nil { http.Error(w, err.Error(), 500); return }
    _, members, _ := h.svc.Get(g.ID)
    resp := dto.GroupResp{ID: int64(g.ID), Name: g.Name, OwnerID: g.OwnerID}
    for _, m := range members { resp.Members = append(resp.Members, m.UserID) }
    middleware.RespondJSON(w, 200, resp)
}

// @Summary Join group
// @Tags groups
// @Security BearerAuth
// @Param id path int true "Group ID"
// @Success 204 {string} string ""
// @Router /v1/groups/{id}/join [post]
func (h *GroupHandler) Join(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    gid, _ := strconv.ParseInt(vars["id"], 10, 64)
    uidStr, _ := r.Context().Value(middleware.ContextUserID).(string)
    userID, _ := strconv.ParseInt(uidStr, 10, 64)
    if err := h.svc.Join(dom.ID(gid), userID); err != nil { http.Error(w, err.Error(), 500); return }
    w.WriteHeader(204)
}

// @Summary Get group
// @Tags groups
// @Param id path int true "Group ID"
// @Produce json
// @Success 200 {object} dto.GroupResp
// @Router /v1/groups/{id} [get]
func (h *GroupHandler) Get(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    gid, _ := strconv.ParseInt(vars["id"], 10, 64)
    g, ms, err := h.svc.Get(dom.ID(gid))
    if err != nil { http.Error(w, err.Error(), 404); return }
    resp := dto.GroupResp{ID: int64(g.ID), Name: g.Name, OwnerID: g.OwnerID}
    for _, m := range ms { resp.Members = append(resp.Members, m.UserID) }
    middleware.RespondJSON(w, 200, resp)
}
