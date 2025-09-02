package payload

// Info represents the information returned in the response.
type Info struct {
	RequestID  string `json:"requestId,omitempty"`
	MerchantID string `json:"merchantId,omitempty"`
}
