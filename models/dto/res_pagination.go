package dto

type ResPagination struct {
	Results   interface{} `json:"results"`
	Paginator Paginator   `json:"paginator"`
}

type Paginator struct {
	CurrentPage  int `json:"currentPage"`
	PerPage      int `json:"limitPerPage"`
	PreviousPage int `json:"backPage"`
	NextPage     int `json:"nextPage"`
	TotalRecords int `json:"totalRecords"`
	TotalPages   int `json:"totalPages"`
}
