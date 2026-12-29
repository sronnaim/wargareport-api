package apierror

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var ErrInvalidValidation validator.ValidationErrors

var ErrInternalError = errors.New("internal server error")
var ErrResourceNotFound = errors.New("resource does not exist")

var ErrAccNotFound = errors.New("account does not exist")

var ErrDuplicateEmail = errors.New("email already used")
var ErrDuplicatePhone = errors.New("phone already used")

var ErrCitizenNotFound = errors.New("citizen does not exist")
var ErrDuplicateCitizenNIK = errors.New("NIK already used")

var ErrInvalidCred = errors.New("invalid credential")
var ErrUnauthenticated = errors.New("unauthenticated")

var ErrAgencyNotFound = errors.New("agency does not exist")
var ErrDuplicateAgencyName = errors.New("agency name already used")

var ErrCategoryNotFound = errors.New("report category does not exist")
var ErrDuplicateCategoryName = errors.New("category name already exists")
var ErrDuplicateCategoryLabel = errors.New("category label already exists")

var ErrDuplicateOfficerBadge = errors.New("officer badge already exists")
