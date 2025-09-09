package leaderboard

type Entry struct {
    UserID int64
    Score  float64
    Rank   int64
}

type Service interface {
    Top(season string, limit int) ([]Entry, error)
}

