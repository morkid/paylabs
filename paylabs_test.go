package paylabs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"paylabs/lib"
	"paylabs/payload"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2/utils"
)

func TestPaylabsQRIS(t *testing.T) {
	payloadString := `{
		"merchantId":"0010001",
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
		BaseURL:    "https://example.com",
		PrivateKey: PRIVATEKEY,
		PartnerID:  "000001",
		HttpConfig: lib.HttpConfig{
			Timeout:    20,
			LogEnabled: true,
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

	res, err := pl.request("/hello", qris)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 200, res.StatusCode)
}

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
