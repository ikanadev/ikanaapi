package domain

type MetricsRepository interface {
	GetAppViewsSummary(app string) (AppViewsSummary, error)
	GetAppViews(app string) (AppViews, error)
	GetAppPageViews(app string, page, limit int) (PaginatedPageViews, error)
}
