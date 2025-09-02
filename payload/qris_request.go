package payload

type QrisRequest struct {
	Info
	StoreID         string        `json:"storeId,omitempty"`
	PaymentType     string        `json:"paymentType,omitempty"`
	Amount          string        `json:"amount,omitempty"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty"`
	NotifyUrl       string        `json:"notifyUrl,omitempty"`
	Expire          string        `json:"expire,omitempty"`
	FeeType         string        `json:"feeType,omitempty"`
	ProductName     string        `json:"productName,omitempty"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
}
