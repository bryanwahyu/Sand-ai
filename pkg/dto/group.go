package dto

type CreateGroupReq struct {
    Name string `json:"name"`
}

type GroupResp struct {
    ID      int64    `json:"id"`
    Name    string   `json:"name"`
    OwnerID int64    `json:"ownerId"`
    Members []int64  `json:"members"`
}

