package dto

type LeaderboardEntry struct {
    UserID int64   `json:"userId"`
    Score  float64 `json:"score"`
    Rank   int64   `json:"rank"`
}

