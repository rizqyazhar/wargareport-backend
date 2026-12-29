package apierror

import "errors"

var(
	ErrDuplicate = errors.New("email already used")
	ErrFailedRegister = errors.New("register failed")
	ErrDuplicateNik = errors.New("nik already used")
)