package models

type BaseServiceResponse struct {
	Success bool   `json:"success"`        // a boolean indicating if the operation was successful
	Message string `json:"message"`        // a string containing a message about the operation
	Code    string `json:"code"`           // a string representing the status code of the response
	Data    any    `json:"data,omitempty"` // an optional field containing any additional generic data related to the response
}

// SetBaseResponse sets the base response fields for the BaseServiceResponse struct.
// Parameters:
// - success: a boolean indicating if the operation was successful
// - message: a string containing a message about the operation
// - code: a string representing the status code of the response
// - data: an optional field containing any additional data related to the response
func (r *BaseServiceResponse) SetBaseResponse(success bool, message, code string, data any) {
	r.Success = success
	r.Message = message
	r.Code = code
	r.Data = data
}
