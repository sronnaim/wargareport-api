package apierror

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var ErrInternalError = errors.New("internal server error")

var ErrAccNotFound = errors.New("account does not exist")

var ErrCitizenNotFound = errors.New("citizen does not exist")
var ErrDuplicateEmail = errors.New("email already used")
var ErrDuplicateNIK = errors.New("NIK already used")
var ErrDuplicatePhone = errors.New("phone already used")

var ErrInvalidValidation validator.ValidationErrors

var ErrInvalidCred = errors.New("invalid credential")
var ErrUnauthenticated = errors.New("unauthenticated")
