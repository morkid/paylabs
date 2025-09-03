package paylabs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"paylabs/internal"
	"paylabs/lib"
	"paylabs/payload"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2/utils"
	"github.com/google/uuid"
)

func TestPaylabsQRIS(t *testing.T) {
	payloadString := `{
		"merchantTradeNo":"100100011649756102739",
		"requestId":"200100011649756102739",
		"paymentType":"QRIS",
		"amount":"10000.00",
		"productName":"Test"
	}`

	var qris payload.QrisRequest
	err := json.Unmarshal([]byte(payloadString), &qris)
	utils.AssertEqual(t, nil, err)

	pl := New(Config{
		BaseURL:    "https://sit-pay.paylabs.co.id",
		PrivateKey: RSAKEY,
		PublicKey:  PUBLIC_KEY,
		PartnerID:  "010539",
		HttpConfig: lib.HttpConfig{
			Timeout:                20,
			LogEnabled:             true,
			LogResponseBodyEnabled: true,
			Interceptor: func(req *http.Request) error {
				fmt.Println("X-Signature:", req.Header.Get("X-Signature"))
				fmt.Println("X-Partner-ID:", req.Header.Get("X-Partner-ID"))
				fmt.Println("X-Request-ID:", req.Header.Get("X-Request-ID"))
				fmt.Println("X-Timestamp:", req.Header.Get("X-Timestamp"))
				fmt.Println("Content-type:", req.Header.Get("Content-type"))
				reqBody, err := io.ReadAll(req.Body)
				defer req.Body.Close()
				if err == nil {
					fmt.Println()
					fmt.Println(string(reqBody))
				}

				return &lib.HttpClientInterceptor{
					Coupdetat: func(req *http.Request) (res *http.Response, err error) {
						return &http.Response{
							Header: http.Header{
								"content-type": []string{"application/json"},
							},
							Status:     "200 OK",
							StatusCode: 200,
							Body: io.NopCloser(strings.NewReader(`{
								"success": true
							}`)),
						}, nil
					},
				}
			},
		},
	})

	res, err := pl.request("/payment/v2.1/qris/create", qris, uuid.NewString())
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 200, res.StatusCode)

	signature, err := internal.SHA256WithRSA(RSAKEY, "hello world")
	utils.AssertEqual(t, nil, err)

	err = pl.ValidateSignature(signature, "hello world")
	utils.AssertEqual(t, nil, err)
}

const RSAKEY = `-----BEGIN RSA PRIVATE KEY-----
MIIEowIBAAKCAQEAu8SjWZKwLmR06FsUQIDvnZ3jwjAWdbive2dF8vMtc3yVE5Yb
3CdWRb0RTE1fohumgwkGqq4iu3K8WnQty/RzB6Cdd//0dsjMPGunVfBxPDMKDvQV
zfhcKQvW4ebPngd0A+sH73M5X8yhBTyiwXWKzKYMAInqXXXcsH3XN0/qDrCkfQQk
b/KnebhWjhsjG5vGTgu8Oaa4a1C2yAP8Wi5AYw1Wk6tYSrtxqGmYfnjSlrR9gY+f
uCvxBVRbQzz0bkSyAex1vtzQUT11lWEU+rhrUn6tcP63jBGWUN7++vh1Wzb0yPjx
K2WrT3VOAjtzlP+B06ebPcFJ0ng29zxBUsJACQIDAQABAoIBAAbSXRDrCGWXFrw+
Wt0BEjOKwfSTJK3AOPflx5/M//C7LPtaL8bu0u6TsOYxxXCxSnpmQIzA6NggkgFD
SUqopek4B6CNdwc9wlXLn3e61ZJXVF04tvYVuNtw56yrYw2dvbRKvK4RZJs7Zvo2
ur8GkzVeLv9yA0bD+nGbEM+coqdH6bKtVUUlKduk++siQcANeyaAql1JvY7eyibK
vCPbgxsdQZljhEbuY+5oTU4vdVz61QYdNakCE1mghPhCoZSz8W2Pjy3+bRDHIdVk
Vc2KVyqR8yr6qWVW/9T0c5M6jz1jYsueEQzG8h6cUHEK6GYPPKlq48+dDZZhKoMv
z1JSlNECgYEA4BPtDzYZTrbEcRHXM+PRdilqcr38ojRna8EQ46bOKcHg9zrM3jRJ
wUKpM098mL3ir+FP2B5ValYxCvNCElCaBxEHE4ypES+pOcrBf5JHZYVs+B9NWDso
2YEBhLCbVi9EUKQ1xKRS2RseqhRC9tTMdlfB5ppDkN6/aCfGFg6ovf0CgYEA1oSA
/mF5+mGqgjvX5DfD8pq0VP4SgM55XVmknaL2ZvxPPTHT3lqJ5TXhiqelSuUpwJ9B
obsyalTWREtKyT5LtyTUGeJ3XnNg/URsRtNoBc+Hk3VoOElyqhvZjNFkRmvaiZYZ
3nyJiCwe1T3tJoZk2wfTgrI8VHvdsrXWc0nqgf0CgYB7STtS9TbzYgevFlvLRvtG
Af95ZiKLtD16wdzjBDHGM8/s9sMlNqul02F4w7EP8Nm6X0Mo63efbBDLr4+YuBQm
8y1riiazN//pti7EW91AdCrCUaaidtpA4YPOV8T/pD34CIE00hxrK0qx1TgKyoY8
Toh2skWefY/eZJPOKv6YmQKBgQCvvwbfYYTJeNJ0uAp70qQaUlyDdVQ7au1LaXHQ
I/6zCOryO6xUcuCehLIvIoHtBipawR7IHdGEA9U3RmgSz5LAjM+oFT2uh+BiHniG
3hRPDmMIkBu+YY4rh32IPNRmTV5RckPnXyheA6ePFJkCAwEF4TeLz/JVVNWg4BC9
i0UxEQKBgHovI+xx3QuexIMEPOQOpTh6zrUUdAhP0feKzfh0BAFOPH2mQhtjCHjm
ruqmrVTqHhqfNEskf/R0IWkJemeoCan3nEVeuYNs/pz84SVbx7GgYl3b26femynw
KlNNWyM/f++6rTHrLYLhmPqOQ3SHvJRqvi/jiiH0tpcHt2fszNT+
-----END RSA PRIVATE KEY-----
`

const PUBLIC_KEY = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAu8SjWZKwLmR06FsUQIDv
nZ3jwjAWdbive2dF8vMtc3yVE5Yb3CdWRb0RTE1fohumgwkGqq4iu3K8WnQty/Rz
B6Cdd//0dsjMPGunVfBxPDMKDvQVzfhcKQvW4ebPngd0A+sH73M5X8yhBTyiwXWK
zKYMAInqXXXcsH3XN0/qDrCkfQQkb/KnebhWjhsjG5vGTgu8Oaa4a1C2yAP8Wi5A
Yw1Wk6tYSrtxqGmYfnjSlrR9gY+fuCvxBVRbQzz0bkSyAex1vtzQUT11lWEU+rhr
Un6tcP63jBGWUN7++vh1Wzb0yPjxK2WrT3VOAjtzlP+B06ebPcFJ0ng29zxBUsJA
CQIDAQAB
-----END PUBLIC KEY-----
`
