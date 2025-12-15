package paylabs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"paylabs/internal"
	"paylabs/lib"
	"paylabs/payload"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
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
		PartnerID:  "000001",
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

				if req.URL.Path == "/example" {
					return &lib.HttpClientInterceptor{
						Coupdetat: func(req *http.Request) (res *http.Response, err error) {
							return &http.Response{
								StatusCode: 400,
								Body:       io.NopCloser(strings.NewReader(`{"errCode":"400","errCodeDes":"Bad Request"}`)),
								Proto:      "HTTP/1.1",
								Header: http.Header{
									"X-Signature":  []string{"test-signature"},
									"X-Request-ID": []string{"test-request-id"},
								},
							}, nil
						},
					}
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
								"merchantId": "010539",
								"requestId": "20250908211052826",
								"errCode": "0",
								"paymentType": "QRIS",
								"amount": "10000.00",
								"merchantTradeNo": "20250908211052826",
								"createTime": "20250908141059",
								"platformTradeNo": "2025090853900000047",
								"expiredTime": "20250909141059",
								"status": "01",
								"productName": "Test",
								"transFeeRate": "0.007000",
								"transFeeAmount": "0.00",
								"totalTransFee": "70.00",
								"vatFee": "0",
								"qrCode": "MOCK-QRIS:2025090853900000047",
								"qrisUrl": "https://sit-payer.paylabs.co.id/payer-api/qr?43a384c07fe939fe72641747ebee3e69MOCK-QRIS%3A2025090853900000047"
							}`)),
						}, nil
					},
				}
			},
		},
	})

	qrisResponse, err := pl.CreateQrisPayment(qris, uuid.NewString())
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "0", qrisResponse.ErrCode)

	signature, err := internal.SHA256WithRSA(RSAKEY, "hello world")
	utils.AssertEqual(t, nil, err)

	err = pl.ValidateSignature(signature, "hello world")
	utils.AssertEqual(t, nil, err)

	res, err := pl.request("/example", qris, uuid.NewString())
	utils.AssertEqual(t, false, err == nil)
	utils.AssertEqual(t, 400, res.StatusCode)

	httpLog, ok := err.(*lib.HttpLog)
	utils.AssertEqual(t, true, ok)
	utils.AssertEqual(t, 400, httpLog.StatusCode)

	qrisResponse, err = pl.InquiryQRIS(qrisResponse.MerchantTradeNo, uuid.NewString())
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "0", qrisResponse.ErrCode)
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

const PRIVATEKEY = `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7xKNZkrAuZHTo
WxRAgO+dnePCMBZ1uK97Z0Xy8y1zfJUTlhvcJ1ZFvRFMTV+iG6aDCQaqriK7crxa
dC3L9HMHoJ13//R2yMw8a6dV8HE8MwoO9BXN+FwpC9bh5s+eB3QD6wfvczlfzKEF
PKLBdYrMpgwAiepdddywfdc3T+oOsKR9BCRv8qd5uFaOGyMbm8ZOC7w5prhrULbI
A/xaLkBjDVaTq1hKu3GoaZh+eNKWtH2Bj5+4K/EFVFtDPPRuRLIB7HW+3NBRPXWV
YRT6uGtSfq1w/reMEZZQ3v76+HVbNvTI+PErZatPdU4CO3OU/4HTp5s9wUnSeDb3
PEFSwkAJAgMBAAECggEABtJdEOsIZZcWvD5a3QESM4rB9JMkrcA49+XHn8z/8Lss
+1ovxu7S7pOw5jHFcLFKemZAjMDo2CCSAUNJSqil6TgHoI13Bz3CVcufd7rVkldU
XTi29hW423DnrKtjDZ29tEq8rhFkmztm+ja6vwaTNV4u/3IDRsP6cZsQz5yip0fp
sq1VRSUp26T76yJBwA17JoCqXUm9jt7KJsq8I9uDGx1BmWOERu5j7mhNTi91XPrV
Bh01qQITWaCE+EKhlLPxbY+PLf5tEMch1WRVzYpXKpHzKvqpZVb/1PRzkzqPPWNi
y54RDMbyHpxQcQroZg88qWrjz50NlmEqgy/PUlKU0QKBgQDgE+0PNhlOtsRxEdcz
49F2KWpyvfyiNGdrwRDjps4pweD3OszeNEnBQqkzT3yYveKv4U/YHlVqVjEK80IS
UJoHEQcTjKkRL6k5ysF/kkdlhWz4H01YOyjZgQGEsJtWL0RQpDXEpFLZGx6qFEL2
1Mx2V8HmmkOQ3r9oJ8YWDqi9/QKBgQDWhID+YXn6YaqCO9fkN8PymrRU/hKAznld
WaSdovZm/E89MdPeWonlNeGKp6VK5SnAn0GhuzJqVNZES0rJPku3JNQZ4ndec2D9
RGxG02gFz4eTdWg4SXKqG9mM0WRGa9qJlhnefImILB7VPe0mhmTbB9OCsjxUe92y
tdZzSeqB/QKBgHtJO1L1NvNiB68WW8tG+0YB/3lmIou0PXrB3OMEMcYzz+z2wyU2
q6XTYXjDsQ/w2bpfQyjrd59sEMuvj5i4FCbzLWuKJrM3/+m2LsRb3UB0KsJRpqJ2
2kDhg85XxP+kPfgIgTTSHGsrSrHVOArKhjxOiHayRZ59j95kk84q/piZAoGBAK+/
Bt9hhMl40nS4CnvSpBpSXIN1VDtq7UtpcdAj/rMI6vI7rFRy4J6Esi8ige0GKlrB
Hsgd0YQD1TdGaBLPksCMz6gVPa6H4GIeeIbeFE8OYwiQG75hjiuHfYg81GZNXlFy
Q+dfKF4Dp48UmQIDAQXhN4vP8lVU1aDgEL2LRTERAoGAei8j7HHdC57EgwQ85A6l
OHrOtRR0CE/R94rN+HQEAU48faZCG2MIeOau6qatVOoeGp80SyR/9HQhaQl6Z6gJ
qfecRV65g2z+nPzhJVvHsaBiXdvbp96bKfAqU01bIz9/77qtMestguGY+o5DdIe8
lGq+L+OKIfS2lwe3Z+zM1P4=
-----END PRIVATE KEY-----
`

var BAD_PRIVATEKEY = `-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQDKkl6fq7QoMdfx
5of1qfmPbj7RK++xP6criJwQRWOmiX+y9lwXVEkvoGoYJFmsnqscV1MvOLoUpO6Z
kqdMRHzW+yWqGmUqP49TF3YVgvt1ui6lmIK0yQ30lzirI+FUAyozcXByj9+c/fNy
pxnmLMH8umw08Foehpd7cS/1Pr6ItL8yn+qatkEbvKIw/HOILXYfvbVyOBf/zVvC
ri7Bi2gsxe7HgufdoOaYEKPyVTnU++k98tOpBnzHlZ7Vow3r8R3xnvH5Tk6tXrm/
hEqdWUgaQqN325CmZZVqsU+t8EazoNbtUWgq1kjaTd9bJYvABUKgzRLlMu13RPCD
IscWG2J/AgMBAAECggEARpzhKS2UXlKJoQQoLqVyneHjOczj/9hdcJptNGrLwti5
T+v6zBMQc+6qLQI21Cp3ISj7kUFn9BxOI/BwKvDQx6vCRFpxG1oOnvtVqUgAWdht
vEG+hkBzgehY06dtO3ji9A2+EeE/JJ2NiFDhgU/myy882vNRpsRp95jMC+Q0TLh9
XC6pCtIHBaidkiVy8zLL5tYtzdMAWcgMEUwe0OER//Gs0u0Ga4rwbTbAiF0/2H95
yXDorRKkvTdP4GfeqX2CAudGoT8LMYmHwoO+F5c2IFrkswwNQipdcJHFiM1axn3l
pS5gUyUMWlZjnseAeH3MKokmOl/R1qdoACHMl93gAQKBgQD6D04iZ3rz1AXvtOBq
Asp87OXqys86pYPQsbLp8erPtwcXMnxYIKiUcyrf2InkUN7ytg9yZIJawead8s2q
xH4hm1PGT5Ba4yWF7OKKlstlxekPCjut+jTznHTVdOUaoZkrsTsyAirNRWbW7vM7
hJiaHQbjC876CDrABslcH5MyfwKBgQDPYkY3CGbWuYOhDQ7s1nbrPXccVYeoGrve
OMtOWOmo40DyIi1xN84+LGRuA+w1wAFe6kqEqt4kJyTd3AMP4O2eNrNp32ZW2BO8
04XOjlVXj1C/t60goL3gVeeDQnU4BIfL1PsFLtnywK0CSoVylBU7tmBwg0toUVde
YRlBb//QAQKBgAGJpI5bmorzS9IMh7C/MaWRA1ztQFb4+5WF8ja0ESCT3IxM+CzG
jqLTDnlv6HEp+iT975xhd9e9B4EDJDafnLLyNJKsnJOif/GR4la91KRckjFQe8t3
FWpGFQXXAS2nvrxhC58kGkVG3voFYCOGjjWsZgVxZiVtdYcGw6g4XXxbAoGASexM
/Rb4mXfdbM4b0N6N20K4r5fpWEnXR9pU1iOpfrMrFmSKcD4lPVJTpketrmc31d6M
G4hQ0PBHGvJvAPz7lpcHEyk38KLrPjbkDoH79881SHGvu96wcEQO12IcKJCs20Kb
C/jsZbS6twNbWEFi5DsZW2HhwlikXRcdio7i0AECgYEAuxoCywoXSxB4uIFv5sey
B5Pq5jWuF+uf3AlfgFdyl0S5jbhmBm4Q/d/zNcOMUh2hlEJAyAobCZWIhNODkvM5
C6eEw7PjpxksDFGdryYPdtzIBPO+6Gj10HY3nWCK985NVGHNcLyXP0uNb6b34nu3
pN1O0ghjNObVjGaTcrVJUis=
-----END PRIVATE KEY-----
`

func TestPaylabsCallback(t *testing.T) {
	requestID := uuid.NewString()
	config := Config{
		BaseURL:    "https://sit-pay.paylabs.co.id",
		PrivateKey: RSAKEY,
		PublicKey:  PUBLIC_KEY,
		PartnerID:  "000001",
	}

	app := fiber.New()
	app.Post("/callback", func(c *fiber.Ctx) error {
		data, res, err := PaylabsCallbackWithConfig(config, c.Request())
		status := fiber.StatusOK
		if err != nil {
			status = fiber.StatusBadRequest
		}

		if data != nil {
			utils.AssertEqual(t, requestID, data.RequestID)
		}

		return c.Status(status).JSON(res)
	})

	body := fmt.Sprintf(`{
		"merchantId":"%s",
		"requestId":"%s",
		"errCode":"0",
		"paymentType":"MandiriVA",
		"amount":"150000.00",
		"createTime":"20230619221611",
		"successTime":"20230621094325",
		"merchantTradeNo":"673492076",
		"platformTradeNo":"2023061929000000001",
		"status":"02",
		"vaCode":"8959410619000001",
		"transFeeRate":"0",
		"transFeeAmount":"0",
		"totalTransFee":"0",
		"vatFee":"0"
	}`, config.PartnerID, requestID)
	timestamp := time.Now().Format(time.RFC3339Nano)

	req, err := http.NewRequest("POST", "/callback", strings.NewReader(body))
	utils.AssertEqual(t, nil, err)
	req.Header.Add("Content-type", "application/json;charset=utf-8")
	req.Header.Add("X-Request-ID", requestID)
	req.Header.Add("X-Partner-ID", config.PartnerID)
	req.Header.Add("X-Timestamp", timestamp)

	signature, err := internal.SHA256WithRSA(PRIVATEKEY, body)
	utils.AssertEqual(t, nil, err)
	req.Header.Add("X-Signature", signature)

	res, err := app.Test(req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 200, res.StatusCode)

	bodyRaw, err := io.ReadAll(res.Body)
	res.Body.Close()
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, true, regexp.MustCompile(`"errCode":"00"`).Match(bodyRaw))
	utils.AssertEqual(t, true, regexp.MustCompile(`"errCodeDes":"Success"`).Match(bodyRaw))

	// bad signature request
	req, err = http.NewRequest("POST", "/callback", strings.NewReader(body))
	utils.AssertEqual(t, nil, err)
	req.Header.Add("Content-type", "application/json;charset=utf-8")
	req.Header.Add("X-Request-ID", requestID)
	req.Header.Add("X-Partner-ID", config.PartnerID)
	req.Header.Add("X-Timestamp", timestamp)

	signature, err = internal.SHA256WithRSA(BAD_PRIVATEKEY, body)
	utils.AssertEqual(t, nil, err)
	req.Header.Add("X-Signature", signature)

	res, err = app.Test(req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 400, res.StatusCode)

	bodyRaw, err = io.ReadAll(res.Body)
	res.Body.Close()
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, true, regexp.MustCompile(`"errCode":"01"`).Match(bodyRaw))
	utils.AssertEqual(t, true, !regexp.MustCompile(`"errCodeDes":"Success"`).Match(bodyRaw))
}

func TestPaylabsCallbackNetHTTP(t *testing.T) {
	config := Config{
		BaseURL:    "https://sit-pay.paylabs.co.id",
		PrivateKey: RSAKEY,
		PublicKey:  PUBLIC_KEY,
		PartnerID:  "000001",
	}

	requestID := uuid.NewString()
	body := fmt.Sprintf(`{
		"merchantId":"%s",
		"requestId":"%s",
		"errCode":"0",
		"paymentType":"MandiriVA",
		"amount":"150000.00",
		"createTime":"20230619221611",
		"successTime":"20230621094325",
		"merchantTradeNo":"673492076",
		"platformTradeNo":"2023061929000000001",
		"status":"02",
		"vaCode":"8959410619000001",
		"transFeeRate":"0",
		"transFeeAmount":"0",
		"totalTransFee":"0",
		"vatFee":"0"
	}`, config.PartnerID, requestID)
	timestamp := time.Now().Format(time.RFC3339Nano)
	req := &http.Request{
		Method: http.MethodPost,
		URL:    &url.URL{Path: "/callback"},
		Header: http.Header{
			"Content-type": {"application/json;charset=utf-8"},
			"X-Request-ID": {requestID},
			"X-Partner-ID": {config.PartnerID},
			"X-Timestamp":  {timestamp},
		},
		Body: io.NopCloser(strings.NewReader(body)),
	}

	signature, err := internal.SHA256WithRSA(PRIVATEKEY, body)
	utils.AssertEqual(t, nil, err)
	req.Header.Add("X-Signature", signature)

	data, res, err := PaylabsCallbackWithConfig(config, req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, requestID, data.RequestID)
	utils.AssertEqual(t, "00", res.ErrCode)
	utils.AssertEqual(t, "Success", res.ErrCodeDes)
}

func TestCreateVAPayment(t *testing.T) {
	requestID := uuid.NewString()
	tradeNo := uuid.NewString()
	pl := New(Config{
		BaseURL:    "https://sit-pay.paylabs.co.id",
		PrivateKey: RSAKEY,
		PublicKey:  PUBLIC_KEY,
		PartnerID:  "000001",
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
							Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{
								"merchantId": "000001",
								"requestId": "%s",
								"errCode": "0",
								"paymentType": "MaybankVA",
								"amount": "15000.00",
								"merchantTradeNo": "%s",
								"createTime": "20250908140303",
								"platformTradeNo": "2025090853900000046",
								"expiredTime": "20250908140327",
								"status": "01",
								"productName": "Mouse",
								"transFeeRate": "0.000000",
								"transFeeAmount": "1500.00",
								"totalTransFee": "1500.00",
								"vatFee": "0",
								"vaCode": "9999991001652157"
							}`, requestID, tradeNo))),
						}, nil
					},
				}
			},
		},
	})

	payloadString := fmt.Sprintf(`{
		"merchantTradeNo": "%s",
		"paymentType": "MaybankVA",
		"amount": "15000",
		"productName": "Mouse",
		"payer": "Paylabs"
	}`, tradeNo)

	var va payload.VirtualAccountRequest
	err := json.Unmarshal([]byte(payloadString), &va)
	utils.AssertEqual(t, nil, err)

	res, err := pl.CreateVAPayment(va, requestID)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "01", res.Status)

	res, err = pl.InquiryVA(res.MerchantTradeNo, res.PaymentType, uuid.NewString())
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "0", res.ErrCode)
}

func TestCreateEMoneyPayment(t *testing.T) {
	requestID := uuid.NewString()
	tradeNo := uuid.NewString()
	pl := New(Config{
		BaseURL:    "https://sit-pay.paylabs.co.id",
		PrivateKey: RSAKEY,
		PublicKey:  PUBLIC_KEY,
		PartnerID:  "000001",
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
							Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{
								"merchantId": "010539",
								"requestId": "%s",
								"errCode": "0",
								"paymentType": "SHOPEEBALANCE",
								"amount": "15000.00",
								"merchantTradeNo": "%s",
								"createTime": "20250908141326",
								"platformTradeNo": "2025090853900000050",
								"expiredTime": "20250909141326",
								"status": "01",
								"productName": "Test",
								"redirectUrl": "http://google.com",
								"transFeeRate": "0.000000",
								"transFeeAmount": "3000.00",
								"totalTransFee": "3000.00",
								"vatFee": "0",
								"paymentActions": {
									"mobilePayUrl": "https://sit-payer.paylabs.co.id/payer-api/v1/callback/forward/NjAxLTYwMQ/ef7242476eeeadc61c70ca72991f61ac7e5c97e081d8faad642891a58a1640ed"
								}
							}`, requestID, tradeNo))),
						}, nil
					},
				}
			},
		},
	})

	payloadString := fmt.Sprintf(`{
		"merchantTradeNo": "%s",
		"paymentType": "SHOPEEBALANCE",
		"amount": "15000.00",
		"productName": "Test",
		"paymentParams": {
			"redirectUrl": "http://google.com"
		}
	}`, tradeNo)

	var emoney payload.EMoneyRequest
	err := json.Unmarshal([]byte(payloadString), &emoney)
	utils.AssertEqual(t, nil, err)

	res, err := pl.CreateEMoneyPayment(emoney, requestID)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "01", res.Status)

	res, err = pl.InquiryEMoney(res.MerchantTradeNo, res.PaymentType, uuid.NewString())
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, "0", res.ErrCode)
}
