package core_http_response

type ErrorResponse struct {
	Error error  `json:"error"`
	Msg   string `json:"message"`
}
