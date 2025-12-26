package erroring

type ErrorResponse struct {
	ErrorType  string                 `json:"errorType" example:"validation"`
	Message    string                 `json:"message" example:"Please make sure you've entered the required information correctly and try again."`
	Metadata   map[string]interface{} `json:"metadata"`
	StatusCode int                    `json:"-"`
}
