package payload

// InquiryRequest is the request payload for QRIS transaction inquiry
//
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
//	merchantTradeNo	String(32)	Choice	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
//	rrn	String(32)	Choice	Nomor pembayaran yang berhasil yang secara unik mengidentifikasi transaksi
//	paymentType	String(20)	Yes	Tipe pembayaran, cek Tipe Pembayaran
type InquiryRequest struct {
	StoreID         string `json:"storeId,omitempty" example:"5eb63bbbe01eeed093cb22bb8f5acd"`
	MerchantTradeNo string `json:"merchantTradeNo,omitempty" example:"100100011649756102739"`
	RRN             string `json:"rrn,omitempty" example:"123456789012"`
	PaymentType     string `json:"paymentType,omitempty" example:"QRIS"`
}
