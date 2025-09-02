package payload

// VirtualAccountResponse is the response payload for virtual account creation
// errCode	String(32)	Yes	0 adalah sukses, untuk lainnya bisa lihat tabel Kode Error
// errCodeDes	String(128)	No	Deskripsi terkait error
// storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
// paymentType	String(20)	Yes	Nama dari Jenis Pembayaran, cek tabel Jenis Pembayaran
// requestAmount	Decimal(12,2)	No	Nominal pada saat permintaan
// amount	Decimal(12,2)	Yes	Nominal dalam Rupiah Indonesia, with 2 decimal places, Jenis pengurangan biaya layanan:Ketika OUR dipilih, biaya layanan akan ditambahkan ke nominal order. Ketika biaya layanan yang dihitung mengandung desimal, biaya layanan akan otomatis +1 setelah menghilangkan desimal. Misalnya, 10.000,11 akan secara otomatis +1 untuk mendapatkan 10.001,00.
// merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
// createTime	String(16)	No	yyyyMMddHHmmss
// vaCode	String(32)	No	Nomor Virtual Account
// platformTradeNo	String(32)	No	Nomor order di platform Paylabs
// successTime	String(16)	No	yyyyMMddHHmmss
// expiredTime	String(16)	No	yyyyMMddHHmmss
// status	String(32)	No	01 PENDING, 09 FAILED, 02 SUCCEEDED
// productName	String(100)	Yes	Nama layanan atau produk
// transFeeRate	Decimal(6,6)	No	Rate Transaksi, mendukung enam angka belakang koma
// transFeeAmount	Decimal(12,2)	No	Biaya, mendukung dua angka belakang koma
// totalTransFee	Decimal(12,2)	No	Total rate biaya layanan transaksi (tidak termasuk vatFee), mendukung dua angka belakang koma
// vatFee	Decimal(12,2)	No	Pajak, mendukung dua angka belakang koma
// feeType	String(3)	No	Jenis pengurangan biaya layanan:BEN、OUR Standarnya adalah BEN. Ketika OUR dipilih, biaya layanan akan ditambahkan ke nominal order secara otomatis.
// productInfo	Array<ProductInfo>(30)	No	Informasi detil atas produk atau layanan dalam transaksi
//   - id	String(10)	Yes	Product ID
//   - name	String(32)	Yes	Product Name
//   - price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//   - type	String(20)	Yes	Product Type
//   - url	String(200)	No	Product URL
//   - quantity	Number(4)	Yes	Product Quantity
type VirtualAccountResponse struct {
	ErrCode         string        `json:"errCode,omitempty" example:"0"`
	ErrCodeDes      string        `json:"errCodeDes,omitempty" example:""`
	StoreID         string        `json:"storeId,omitempty" example:"5eb63bbbe01eeed093cb22bb8f5acd"`
	PaymentType     string        `json:"paymentType,omitempty" example:"VA"`
	RequestAmount   string        `json:"requestAmount,omitempty" example:"10000.00"`
	Amount          string        `json:"amount,omitempty" example:"10000.00"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty" example:"100100011649756102739"`
	CreateTime      string        `json:"createTime,omitempty" example:"20230322120000"`
	VACode          string        `json:"vaCode,omitempty" example:"1234567890"`
	PlatformTradeNo string        `json:"platformTradeNo,omitempty" example:"1234567890"`
	SuccessTime     string        `json:"successTime,omitempty" example:"20230322120000"`
	ExpiredTime     string        `json:"expiredTime,omitempty" example:"20230322120000"`
	Status          string        `json:"status,omitempty" example:"01"`
	ProductName     string        `json:"productName,omitempty" example:"Your Product Name"`
	TransFeeRate    string        `json:"transFeeRate,omitempty" example:"0.000000"`
	TransFeeAmount  string        `json:"transFeeAmount,omitempty" example:"0.00"`
	TotalTransFee   string        `json:"totalTransFee,omitempty" example:"0.00"`
	VatFee          string        `json:"vatFee,omitempty" example:"0.00"`
	FeeType         string        `json:"feeType,omitempty" example:"BEN"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
}
