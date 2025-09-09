package dto

type StartBattleReq struct {
    GroupAID int64 `json:"groupAId"`
    GroupBID int64 `json:"groupBId"`
}

type StartBattleResp struct {
    BattleID string `json:"battleId"`
}

type ActionReq struct {
    Type    string                 `json:"type"`
    Payload map[string]interface{} `json:"payload"`
}

