package payload

// PaymentAction is the action payload for payment URLs
//
//	pcPayUrl	String(200)	No	PC Payment URL
//	mobilePayUrl	String(200)	No	Mobile Payment URL
//	appDeeplink	String(200)	No	Langsung buka di App
//	pushPay	String(200)	No	User buka Akun APP untuk konfirmasi pembayaran
type PaymentAction struct {
	PcPayUrl     string `json:"pcPayUrl,omitempty"`
	MobilePayUrl string `json:"mobilePayUrl,omitempty"`
	AppDeeplink  string `json:"appDeeplink,omitempty"`
	PushPay      string `json:"pushPay,omitempty"`
}
