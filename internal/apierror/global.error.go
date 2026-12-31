package apierror

import "errors"

var (
	InternalServerErrMsg = "internal server error"
	InternalServerErr    = errors.New("internal server error")
)