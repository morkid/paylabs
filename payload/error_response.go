package payload

type ErrorResponse struct {
	ErrCode    string `json:"errCode,omitempty" example:"0"`
	ErrCodeDes string `json:"errCodeDes,omitempty" example:""`
}
