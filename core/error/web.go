package error

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func ToWeb(err error) error {
	switch err.(type) {
	case NotFound:
		return NewWebError(http.StatusNotFound, err.Error())
	case BadRequest:
		return NewWebError(http.StatusBadRequest, err.Error())
	default:
		return NewWebError(http.StatusInternalServerError, err.Error())
	}
}

type WebError struct {
	Status      int          `json:"status"`
	Code        string       `json:"code"`
	Message     string       `json:"message"`
	Validations []Validation `json:"api_message_validation"`
}

type Validation struct {
	Id          int    `json:"id"`
	Description string `json:"description"`
}

func NewValidation(id int, description string) Validation {
	return Validation{Id: id, Description: description}
}

func (e *WebError) MarshalJSON() ([]byte, error) {
	return json.Marshal(e)
}

func (e *WebError) StatusCode() int {
	return e.Status
}

func (e *WebError) Error() string {
	return fmt.Sprintf("Error %s: %s", e.Code, e.Message)
}

func NewWebError(statusCode int, message string, validations ...Validation) *WebError {
	return &WebError{
		Code:        strings.ReplaceAll(strings.ToLower(http.StatusText(statusCode)), " ", "_"),
		Message:     message,
		Status:      statusCode,
		Validations: validations,
	}
}
