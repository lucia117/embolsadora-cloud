package error

import "fmt"

// ErrorY represents a business error
type ErrorY struct {
	Code    string
	Message string
}

func (e ErrorY) Error() string {
	return fmt.Sprintf("Error %s: %s", e.Code, e.Message)
}
