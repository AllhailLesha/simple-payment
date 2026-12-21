package core_http_response

type ErrorResponse struct {
	Error string `json:"error" example:"Full error text"`
	Msg   string `json:"message" example:"Full error message"`
}
