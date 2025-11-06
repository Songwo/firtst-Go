package dto

type AddListRequest struct {
	Content string `json:"content"`
}

type SearchRequest struct {
	Content string `json:"content"`
}

type StatusRequest struct {
	Status bool `json:"status"`
}

type TimeRequest struct {
	OrderType string `json:"order_type"`
}

type UpdateListRequest struct {
	Id      uint   `json:"id"`
	Content string `json:"content"`
	Status  bool   `json:"status"`
}
