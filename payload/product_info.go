package payload

// ProductInfo is the detailed information about a product or service in a transaction
//
//	id	String(10)	Yes	Product ID
//	name	String(32)	Yes	Product Name
//	price	decimal(12,2)	Yes	Nilai dalam Rupiah, mendukung dua angka belakang koma
//	type	String(20)	Yes	Product Type
//	url	String(200)	No	Product URL
//	quantity	Number(4)	Yes	Product Quantity
type ProductInfo struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Price    string `json:"price,omitempty"`
	Type     string `json:"type,omitempty"`
	URL      string `json:"url,omitempty"`
	Quantity string `json:"quantity,omitempty"`
}
