package payload

// QrisResponse represents the response for a QRIS payment request.
type QrisResponse struct {
	ErrCode         string        `json:"errCode,omitempty"`
	ErrCodeDes      string        `json:"errCodeDes,omitempty"`
	StoreID         string        `json:"storeId,omitempty"`
	PaymentType     string        `json:"paymentType,omitempty"`
	RequestAmount   string        `json:"requestAmount,omitempty"`
	Amount          string        `json:"amount,omitempty"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty"`
	CreateTime      string        `json:"createTime,omitempty"`
	QRCode          string        `json:"qrCode,omitempty"`
	QrisUrl         string        `json:"qrisUrl,omitempty"`
	Nmid            string        `json:"nmid,omitempty"`
	PlatformTradeNo string        `json:"platformTradeNo,omitempty"`
	SuccessTime     string        `json:"successTime,omitempty"`
	ExpiredTime     string        `json:"expiredTime,omitempty"`
	Status          string        `json:"status,omitempty"`
	ProductName     string        `json:"productName,omitempty"`
	RRN             string        `json:"rrn,omitempty"`
	Tid             string        `json:"tid,omitempty"`
	Payer           string        `json:"payer,omitempty"`
	PhoneNumber     string        `json:"phoneNumber,omitempty"`
	IssuerID        string        `json:"issuerId,omitempty"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
	TransFeeRate    string        `json:"transFeeRate,omitempty"`
	TransFeeAmount  string        `json:"transFeeAmount,omitempty"`
	TotalTransFee   string        `json:"totalTransFee,omitempty"`
	VatFee          string        `json:"vatFee,omitempty"`
}
