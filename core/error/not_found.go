package error

type NotFound struct {
	msg string
}

func (e NotFound) Error() string {
	return e.msg
}

func NewNotFound(msg string) NotFound {
	return NotFound{msg: msg}
}
