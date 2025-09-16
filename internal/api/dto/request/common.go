package request

type ListRequest struct {
	Page   int    `json:"page" form:"page,default=1"`
	Size   int    `json:"size" form:"size,default=10"`
	Sort   string `json:"sort" form:"sort,default=created_at"`
	Order  string `json:"order" form:"order,default=desc" binding:"oneof=desc asc"`
	Filter string `json:"filter" form:"filter"`
}

type ListRequestOptions struct {
	From      string `json:"from" form:"from"`
	To        string `json:"to" form:"to"`
	Limit     int64  `json:"limit" form:"limit"`
	Asc       bool   `json:"asc" form:"asc"`
	Event     string `json:"event" form:"event"`
	PageToken string `json:"page_token" form:"page_token"`
}
