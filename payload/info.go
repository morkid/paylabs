package payload

type Info struct {
	RequestId  string `json:"requestId,omitempty"`
	MerchantId string `json:"merchantId,omitempty"`
}
