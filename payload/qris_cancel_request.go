package payload

// QrisCancelRequest is the request payload for cancelling a QRIS transaction
//
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
//	merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
//	platformTradeNo	String(32)	Yes	Nomor order di platform Paylabs
//	qrCode	String(300)	No	Kode dari QRIS
type QrisCancelRequest struct {
	StoreID         string `json:"storeId,omitempty" example:"5eb63bbbe01eeed093cb22bb8f5acd"`
	MerchantTradeNo string `json:"merchantTradeNo,omitempty" example:"100100011649756102739"`
	PlatformTradeNo string `json:"platformTradeNo,omitempty" example:"2022041200000000026"`
	QRCode          string `json:"qrCode,omitempty" example:"00020101021226610016ID.CO.PAYLABS.WWW01189360091800200340760208200340760303UMI520467895303360540810000.005802ID5918Paylabs Test Store6015KOTA JAKARTA BA6105111116223051920220412000000000266304741E"`
}
