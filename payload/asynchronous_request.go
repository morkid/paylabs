package payload

// AsynchronousRequest is the request payload for asynchronous transactions
//
//	requestId	String(64)	Yes	Kode unik untuk setiap request
//	merchantId	String(20)	Yes	Merchant ID
//	errCode	String(32)	Yes	0 adalah sukses, untuk lainnya bisa lihat tabel Kode Error
//	errCodeDes	String(128)	No	Deskripsi terkait error
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
//	paymentType	String(20)	Yes	Nama tipe pembayaran, cek tabel Tipe Pembayaran
//	amount	Decimal(12,2)	Yes	Nominal dalam Rupiah Indonesia, with 2 decimal places
//	merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
//	platformTradeNo	String(32)	No	Nomor order di platform Paylabs
//	createTime	String(16)	No	yyyyMMddHHmmss
//	successTime	String(16)	No	yyyyMMddHHmmss
//	status	String(32)	No	01: Pending, 09: Failed, 02: Success
//	productName	String(100)	No	Nama produk atau layanan
//	paymentMethodInfo	Object	No	Informasi tambahan terkait Payment channel
//	transFeeRate	Decimal(6,6)	No	Rate Transaksi, mendukung enam angka belakang koma
//	transFeeAmount	Decimal(12,2)	No	Biaya, mendukung dua angka belakang koma
//	totalTransFee	Decimal(12,2)	No	Total rate biaya layanan transaksi (tidak termasuk vatFee), mendukung dua angka belakang koma
//	vatFee	Decimal(12,2)	No	Pajak, mendukung dua angka belakang koma
//	productInfo	Array<ProductInfo>(30)	No	Informasi detil atas produk atau layanan dalam transaksi
//	  - id	String(10)	Yes	Product ID
//	  - name	String(32)	Yes	Product Name
//	  - price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//	  - type	String(20)	Yes	Product Type
//	  - url	String(200)	No	Product URL
//	  - quantity	Number(4)	Yes	Product Quantity
type AsynchronousRequest struct {
	Info
	ErrCode           string        `json:"errCode,omitempty"`
	ErrCodeDes        string        `json:"errCodeDes,omitempty"`
	StoreID           string        `json:"storeId,omitempty" example:"123"`
	PaymentType       string        `json:"paymentType,omitempty"`
	Amount            string        `json:"amount,omitempty"`
	MerchantTradeNo   string        `json:"merchantTradeNo,omitempty"`
	PlatformTradeNo   string        `json:"platformTradeNo,omitempty"`
	CreateTime        string        `json:"createTime,omitempty"`
	SuccessTime       string        `json:"successTime,omitempty"`
	Status            string        `json:"status,omitempty"`
	ProductName       string        `json:"productName,omitempty"`
	PaymentMethodInfo string        `json:"paymentMethodInfo,omitempty"`
	TransFeeRate      string        `json:"transFeeRate,omitempty"`
	TransFeeAmount    string        `json:"transFeeAmount,omitempty"`
	TotalTransFee     string        `json:"totalTransFee,omitempty"`
	VatFee            string        `json:"vatFee,omitempty"`
	ProductInfo       []ProductInfo `json:"productInfo,omitempty"`
}
