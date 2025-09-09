package dto

type GiftReq struct {
    ToUser int64  `json:"toUser"`
    Item   string `json:"item"`
}

type HelpReq struct {
    Topic string `json:"topic"`
}

