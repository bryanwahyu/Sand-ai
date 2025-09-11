package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    app "socialgame/internal/application/battle"
    dom "socialgame/internal/domain/battle"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/dto"
    "socialgame/internal/observability"
)

type BattleHandler struct{ svc *app.Service }

func NewBattleHandler(s *app.Service) *BattleHandler { return &BattleHandler{svc: s} }

// @Summary Start battle
// @Tags battles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body dto.StartBattleReq true "Start Battle"
// @Success 200 {object} dto.StartBattleResp
// @Router /v1/battles [post]
func (h *BattleHandler) Start(w http.ResponseWriter, r *http.Request) {
    var req dto.StartBattleReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    id, err := h.svc.Start(dom.GroupRef{ID: req.GroupAID}, dom.GroupRef{ID: req.GroupBID})
    if err != nil { http.Error(w, err.Error(), 500); return }
    observability.BattleStarts.Inc()
    middleware.RespondJSON(w, 200, dto.StartBattleResp{BattleID: string(id)})
}

// @Summary Submit action
// @Tags battles
// @Security BearerAuth
// @Param id path string true "Battle ID"
// @Param payload body dto.ActionReq true "Action"
// @Success 204 {string} string ""
// @Router /v1/battles/{id}/actions [post]
func (h *BattleHandler) Action(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    bid := dom.ID(vars["id"])
    var req dto.ActionReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    uidStr, _ := r.Context().Value(middleware.ContextUserID).(string)
    uid, _ := strconv.ParseInt(uidStr, 10, 64)
    act := dom.Action{UserID: uid, Type: req.Type, Payload: req.Payload}
    if err := h.svc.Submit(bid, act); err != nil { http.Error(w, err.Error(), 400); return }
    observability.BattleActions.Inc()
    w.WriteHeader(204)
}

// @Summary Battle state
// @Tags battles
// @Security BearerAuth
// @Param id path string true "Battle ID"
// @Produce json
// @Success 200 {object} map[string]any
// @Router /v1/battles/{id} [get]
func (h *BattleHandler) Get(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    bid := dom.ID(vars["id"])
    st, err := h.svc.State(bid)
    if err != nil { http.Error(w, err.Error(), 404); return }
    middleware.RespondJSON(w, 200, st)
}
