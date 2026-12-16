package documents

// ListOptions controls a paginated document query.
type ListOptions struct {
	Search       string
	Filters      map[string]string
	SortBy       string
	SortOrder    string
	SearchFields []string
	TitleField   string
	Limit        int
	Offset       int
}

// ListResult contains one page of documents and the matching record count.
type ListResult struct {
	Items  []Document `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}
