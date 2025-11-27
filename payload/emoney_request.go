package payload

// EMoneyRequest is the request payload for creating an e-money transaction
//
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
//	paymentType	String(20)	Yes	Tipe Pembayaran, silahkan lihat Tipe Pembayaran
//	amount	Decimal(12,2)	Yes	Nominal dalam Rupiah Indonesia
//	feeType	String(3)	No	Jenis pengurangan biaya layanan:BEN、OUR Standarnya adalah BEN. Ketika OUR dipilih, biaya layanan akan ditambahkan ke nominal order secara otomatis.
//	merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant
//	notifyUrl	String(200)	No	URL yang akan diakses oleh API jika pembayaran sukses;
//	paymentParams	Map<Object>	No	Parameter tambahan khusus untuk channel tertentu. Mohon cek tabel Tipe Pembayaran .
//	productName	String(100)	Yes	Nama produk atau layanan
//	productInfo	Array<ProductInfo>(30)	No	Informasi detil atas produk atau layanan dalam transaksi
//	  - id	String(10)	Yes	Product ID
//	  - name	String(32)	Yes	Product Name
//	  - price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//	  - type	String(20)	Yes	Product Type
//	  - url	String(200)	No	Product URL
//	  - quantity	Number(4)	Yes	Product Quantity
type EMoneyRequest struct {
	StoreID         string        `json:"storeId,omitempty" example:"5eb63bbbe01eeed093cb22bb8f5acd"`
	PaymentType     string        `json:"paymentType,omitempty" example:"EMONEY"` // Available Options: EMONEY
	Amount          string        `json:"amount,omitempty" example:"10000.00"`
	FeeType         string        `json:"feeType,omitempty" example:"BEN"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty" example:"100100011649756102739"`
	NotifyUrl       string        `json:"notifyUrl,omitempty" example:"https://yourdomain.com/notify"`
	PaymentParams   any           `json:"paymentParams,omitempty"`
	ProductName     string        `json:"productName,omitempty" example:"Your Product Name"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
}
