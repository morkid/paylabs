package payload

// QrisCancelResponse is the response payload for cancelling a QRIS transaction
// errCode	String(32)	Yes	0 adalah sukses, untuk lainnya bisa lihat tabel Kode Error
// errCodeDes	String(128)	No	Deskripsi terkait error
// storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
// paymentType	String(20)	Yes	Nama dari Jenis Pembayaran, cek tabel Jenis Pembayaran
// amount	decimal(12,2)	Yes	Nominal dalam Rupiah Indonesia, with 2 decimal places
// merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
// createTime	String(16)	No	yyyyMMddHHmmss
// qrCode	String(300)	No	Kode dari QRIS
// platformTradeNo	String(32)	No	Nomor transaksi di Paylabs
// expiredTime	String(16)	No	yyyyMMddHHmmss
// status	String(32)	No	01 PENDING 09 FAILED 06 CANCEL
type QrisCancelResponse struct {
	ErrCode         string `json:"errCode,omitempty" example:"0"`
	ErrCodeDes      string `json:"errCodeDes,omitempty" example:"bad request"`
	StoreID         string `json:"storeId,omitempty" example:"123"`
	PaymentType     string `json:"paymentType,omitempty" example:"QRIS"`
	Amount          string `json:"amount,omitempty" example:"10000.00"`
	MerchantTradeNo string `json:"merchantTradeNo,omitempty" example:"TRX123456"`
	CreateTime      string `json:"createTime,omitempty" example:"20230322120000"`
	QRCode          string `json:"qrCode,omitempty" example:"00020101021226610016ID.CO.PAYLABS.WWW01189360091800200340760208200340760303UMI520467895303360540810000.005802ID5918Paylabs Test Store6015KOTA JAKARTA BA6105111116223051920220412000000000266304741E"`
	PlatformTradeNo string `json:"platformTradeNo,omitempty" example:"PLT123456"`
	ExpiredTime     string `json:"expiredTime,omitempty" example:"20230322120000"`
	Status          string `json:"status,omitempty" example:"01"`
}
