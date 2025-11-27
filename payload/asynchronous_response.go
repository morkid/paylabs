package payload

// AsynchronousResponse is the response payload for asynchronous transactions
//
//	requestId	String(64)	Yes	Kode unik untuk setiap request
//	merchantId	String(20)	Yes	Merchant ID
//	errCode	String(32)	Yes	0 adalah sukses, untuk lainnya bisa lihat tabel Kode Error
//	errCodeDes	String(128)	No	Deskripsi error
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
type AsynchronousResponse struct {
	Info
	ErrCode    string `json:"errCode,omitempty"`
	ErrCodeDes string `json:"errCodeDes,omitempty"`
	StoreID    string `json:"storeId,omitempty"`
}
