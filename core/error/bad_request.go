package error

type BadRequest struct {
	msg string
}

func (e BadRequest) Error() string {
	return e.msg
}

func NewBadRequest(msg string) BadRequest {
	return BadRequest{msg: msg}
}
