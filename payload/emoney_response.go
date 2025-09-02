package payload

// EMoneyResponse is the response payload for creating an e-money transaction
// errCode	String(32)	No	Untuk selengkapnya cek bagian Kode Error
// errCodeDes	String(128)	No	Detail error berdasarkan kode error
// storeId	String(30)	No	Hanya diisi jika perlu menggunakan akun channel cabang
// paymentType	String(20)	Yes	Tipe pembayaran, cek Tipe Pembayaran
// requestAmount	Decimal(12,2)	No	Nominal pada saat permintaan
// amount	Decimal(12,2)	Yes	Nominal transaksi, dalam format Rupiah dengan dua angka belakang koma. Jenis pengurangan biaya layanan:Ketika OUR dipilih, biaya layanan akan ditambahkan ke nominal order. Ketika biaya layanan yang dihitung mengandung desimal, biaya layanan akan otomatis +1 setelah menghilangkan desimal. Misalnya, 10.000,11 akan secara otomatis +1 untuk mendapatkan 10.001,00.
// merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
// createTime	String(16)	Yes	yyyyMMddHHmmss
// platformTradeNo	String(32)	No	Nomor Transaksi Paylabs
// successTime	String(16)	No	yyyyMMddHHmmss
// expiredTime	String(16)	No	yyyyMMddHHmmss
// status	String(32)	No	01: Pending, 09: Failed, 02: Success
// productName	String(100)	Yes	Nama produk atau layanan
// transFeeRate	Decimal(6,6)	No	Rate Transaksi, mendukung enam angka belakang koma
// transFeeAmount	Decimal(12,2)	No	Biaya, mendukung dua angka belakang koma
// totalTransFee	Decimal(12,2)	No	Total rate biaya layanan transaksi (tidak termasuk vatFee), mendukung dua angka belakang koma
// vatFee	Decimal(12,2)	No	Pajak, mendukung dua angka belakang koma
// productInfo	Array<ProductInfo>(30)	No	Informasi detil atas produk atau layanan dalam transaksi
//   - id	String(10)	Yes	Product ID
//   - name	String(32)	Yes	Product Name
//   - price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//   - type	String(20)	Yes	Product Type
//   - url	String(200)	No	Product URL
//   - quantity	Number(4)	Yes	Product Quantity
//
// paymentActions	PaymentAction	No	Informasi URL pembayaran yang bisa berupa URL PC, URL Web dan lainnya.
//   - pcPayUrl	String(200)	No	PC Payment URL
//   - mobilePayUrl	String(200)	No	Mobile Payment URL
//   - appDeeplink	String(200)	No	Langsung buka di App
//   - pushPay	String(200)	No	User buka Akun APP untuk konfirmasi pembayaran
type EMoneyResponse struct {
	ErrCode         string        `json:"errCode,omitempty"`
	ErrCodeDes      string        `json:"errCodeDes,omitempty"`
	StoreID         string        `json:"storeId,omitempty"`
	PaymentType     string        `json:"paymentType,omitempty"`
	RequestAmount   string        `json:"requestAmount,omitempty"`
	Amount          string        `json:"amount,omitempty"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty"`
	CreateTime      string        `json:"createTime,omitempty"`
	PlatformTradeNo string        `json:"platformTradeNo,omitempty"`
	SuccessTime     string        `json:"successTime,omitempty"`
	ExpiredTime     string        `json:"expiredTime,omitempty"`
	Status          string        `json:"status,omitempty"`
	ProductName     string        `json:"productName,omitempty"`
	TransFeeRate    string        `json:"transFeeRate,omitempty"`
	TransFeeAmount  string        `json:"transFeeAmount,omitempty"`
	TotalTransFee   string        `json:"totalTransFee,omitempty"`
	VatFee          string        `json:"vatFee,omitempty"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
	PaymentActions  PaymentAction `json:"paymentActions,omitempty"`
}
