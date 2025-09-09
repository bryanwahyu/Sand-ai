package social

type Gift struct {
    FromUser int64
    ToUser   int64
    Item     string
}

type HelpReq struct {
    UserID int64
    Topic  string
}

