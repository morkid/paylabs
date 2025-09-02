package payload

type Info struct {
	RequestID  string `json:"requestId,omitempty"`
	MerchantID string `json:"merchantId,omitempty"`
}
