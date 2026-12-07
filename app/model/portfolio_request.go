package model

const DateLayout = "2006-01-02"

type CreatePortfolioRequest struct {
	Title       string  `json:"title"`
	CategoryID  int64   `json:"category_id"`
	Description *string `json:"description"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type UpdatePortfolioRequest struct {
	Title       string  `json:"title"`
	CategoryID  int64   `json:"category_id"`
	Description *string `json:"description"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type PortfolioListRequest struct {
	CategoryID *int64
	Page       int
	Limit      int
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PortfolioListResponse struct {
	Data []Portfolio    `json:"data"`
	Meta PaginationMeta `json:"meta"`
}
