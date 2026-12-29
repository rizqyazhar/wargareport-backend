package apierror

import "errors"

var(
	ErrDuplicate = errors.New("email already used")
	ErrFailedRegister = errors.New("register failed")
	ErrDuplicateNik = errors.New("nik already used")

	ErrInvalidFormat = errors.New("invalid hash format")
	ErrWrongAlgorithm = errors.New("wrong algorithm used")
	ErrMismatchedVersion = errors.New("mismatched argon2id version")
	ErrInvalidConfig = errors.New("invalid config")
	ErrInvalidEncoding = errors.New("invalid encoding")
	ErrMismatchedHash = errors.New("mismatched hash")

	ErrInvalidCredentials = errors.New("email or password is incorrect")

	ErrUnauthorized       = errors.New("unauthorized")
)

