package handle

type SuccessResponseData struct {
	Data            interface{} `json:"data",omitempty`
	Message         string      `json:"message,omitempty"`
	ResponseCode    string      `json:"response_code"`
	ResponseMessage string      `json:"response_message"`
}
