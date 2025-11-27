package payload

// VirtualAccountRequest is the request payload for creating a virtual account
//
//	storeId	String(30)	No	Jika Merchant memiliki cabang dan ingin membuat order dengan ID cabang
//	paymentType	String(20)	Yes	Nama tipe pembayaran, cek tabel Tipe Pembayaran
//	amount	Decimal(12,2)	Yes	Nominal dalam Rupiah Indonesia
//	merchantTradeNo	String(32)	Yes	Kode unik yang dibuat oleh Merchant untuk setiap transaksi
//	notifyUrl	String(200)	No	URL yang akan ditembak saat terjadi pembayaran. Untuk parameter-parameternya cek di bagian Inquiry Order
//	payer	String(60)	Yes	Nama orang yang melakukan pembayaran
//	productName	String(100)	Yes	Nama layanan atau produk
//	productInfo	Array<ProductInfo>(30)	No	Informasi detil atas produk atau layanan dalam transaksi
//	  - id	String(10)	Yes	Product ID
//	  - name	String(32)	Yes	Product Name
//	  - price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//	  - type	String(20)	Yes	Product Type
//	  - url	String(200)	No	Product URL
//	  - quantity	Number(4)	Yes	Product Quantity
type VirtualAccountRequest struct {
	StoreID         string        `json:"storeId,omitempty" example:"5eb63bbbe01eeed093cb22bb8f5acd"`
	PaymentType     string        `json:"paymentType,omitempty" example:"VA"` // Available Options: SinarmasVA,MaybankVA,DanamonVA,BNCVA,BCAVA,INAVA,BNIVA,PermataVA,MuamalatVA,BSIVA,BRIVA,MandiriVA,CIMBVA
	Amount          string        `json:"amount,omitempty" example:"10000.00"`
	MerchantTradeNo string        `json:"merchantTradeNo,omitempty" example:"100100011649756102739"`
	NotifyUrl       string        `json:"notifyUrl,omitempty" example:"https://yourdomain.com/notify"`
	Payer           string        `json:"payer,omitempty" example:"John Doe"`
	ProductName     string        `json:"productName,omitempty" example:"Your Product Name"`
	ProductInfo     []ProductInfo `json:"productInfo,omitempty"`
}
