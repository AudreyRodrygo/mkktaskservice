package domain

type TeamSummary struct {
	TeamID        int64
	TeamName      string
	Members       int64
	DoneLast7Days int64
}

type TopCreator struct {
	TeamID       int64
	TeamName     string
	UserID       int64
	UserName     string
	TasksCreated int64
	Rank         int
}

type InvalidAssignee struct {
	TaskID     int64
	Title      string
	TeamID     int64
	AssigneeID int64
}
