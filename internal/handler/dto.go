package handler

// OrderRequest описывает входящий JSON для обновления заказа.
type OrderRequest struct {
	Name       *string `json:"order_name"`
	Phone      *string `json:"order_phone"`
	DelivAdrs  *string `json:"order_delivAdrs"`
	PayType    *string `json:"order_payType"`
	TotalPrice *int64  `json:"order_totalPrice"`
	Prepay     *int64  `json:"order_prepay"`
	Status     *string `json:"status"`
}

// OrderResponse описывает исходящий JSON с данными заказа.
type OrderResponse struct {
	Num        string  `json:"order_number"`
	Name       string  `json:"order_name"`
	Phone      string  `json:"order_phone"`
	DelivAdrs  *string `json:"order_delivAdrs"`
	PayType    string  `json:"order_payType"`
	TotalPrice int64   `json:"order_totalPrice"`
	Prepay     *int64  `json:"order_prepay"`
	Status     string  `json:"status"`
}
