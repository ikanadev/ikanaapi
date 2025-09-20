package domain

import (
	"time"

	"github.com/google/uuid"
)

type ViewStats struct {
	Views        int
	UniqueViews  int
	LastWeek     int
	TwoWeeksAgo  int
	LastMonth    int
	TwoMonthsAgo int
}

type AppViewsSummary struct {
	ViewStats
	App          string
}

type PageView struct {
	ID        uuid.UUID
	UserID    string
	URL       string
	CreatedAt time.Time
	Ips       []string
}

type PaginatedPageViews struct {
	Views      []PageView
	Pagination Pagination
}

type TopPageViewsSummary struct {
	URL         string
	Views       int
	UniqueViews int
}

type AppViews struct {
	ViewStats
	App          string
	TopPages     []TopPageViewsSummary
}

