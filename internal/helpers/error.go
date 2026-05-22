package helpers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type ErrorWithReason struct {
	Err     error
	Message string
	Code    int
}

func (e *ErrorWithReason) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Message, e.Err)
	}
	return e.Message
}

func (e *ErrorWithReason) Public() string {
	return e.Message
}

func (e *ErrorWithReason) StatusCode() int {
	return e.Code
}

func (e *ErrorWithReason) Unwrap() error {
	return e.Err
}

// not found

func NewNotFoundError(what string) *ErrorWithReason {
	errm := "not found"
	if what != "" {
		errm = what + " " + errm
	}
	return &ErrorWithReason{
		Err:     nil,
		Message: errm,
		Code:    http.StatusNotFound,
	}
}
func NewNotActiveError(what string) *ErrorWithReason {
	errm := "not active"
	if what != "" {
		errm = what + " " + errm
	}
	return &ErrorWithReason{
		Err:     nil,
		Message: errm,
		Code:    http.StatusGone,
	}
}

func NewBadRequestError(err error) *ErrorWithReason {
	msg := err.Error()
	if errors.Is(err, io.EOF) {
		msg = "empty"
	}
	return &ErrorWithReason{
		Err:     err,
		Message: msg,
		Code:    http.StatusBadRequest,
	}
}

func NewNotSpecifiedError(what string) *ErrorWithReason {
	return &ErrorWithReason{
		Err:     nil,
		Message: fmt.Sprintf("%s is not specified", what),
		Code:    http.StatusBadRequest,
	}
}

var (
	ErrPermissionRequired = &ErrorWithReason{Message: "permission required", Code: http.StatusForbidden}
	ErrUnauthorized       = &ErrorWithReason{Message: "unauthorized", Code: http.StatusUnauthorized}
	ErrAlreadyExists      = &ErrorWithReason{Message: "already exists", Code: http.StatusConflict}
)

func HideError(err error, message string, code int) *ErrorWithReason {
	return &ErrorWithReason{
		Err:     err,
		Message: message,
		Code:    code,
	}
}

func DeferError(f func() error, outErr *error) {
	if f == nil {
		return
	}
	if err := f(); err != nil && outErr != nil && *outErr == nil {
		*outErr = err
	}
}

func RecoverError(outErr *error) {
	if r := recover(); r != nil && outErr != nil && *outErr == nil {
		if rErr, ok := r.(error); ok {
			*outErr = fmt.Errorf("panic: %w", rErr)
		} else {
			*outErr = fmt.Errorf("panic: %v", r)
		}
	}
}

func RecoverErrorChannel(errCh chan<- error) {
	if r := recover(); r != nil {
		if cr, ok := r.(error); !ok {
			errCh <- fmt.Errorf("panic handled: %v", r)
		} else {
			errCh <- fmt.Errorf("recover: %w", cr)
		}
	}
}

var (
	ErrExpired = errors.New("expired")
)

func Wrap(prefix string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", prefix, err)
	}

	return nil
}
