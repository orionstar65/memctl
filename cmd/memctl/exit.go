package main

import (
	"errors"
	"fmt"
)

// exitError carries a process exit code for Cobra commands.
type exitError struct {
	Code int
	err  error
}

func (e *exitError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return fmt.Sprintf("exit %d", e.Code)
}

func (e *exitError) Unwrap() error {
	return e.err
}

func exitAuth(err error) error {
	return &exitError{Code: 2, err: err}
}

func exitAPI(err error) error {
	return &exitError{Code: 5, err: err}
}

func exitFailure(err error) error {
	return &exitError{Code: 1, err: err}
}

func exitPartial(err error) error {
	return &exitError{Code: 3, err: err}
}

func exitValidation(err error) error {
	return &exitError{Code: 4, err: err}
}

func exitCodeFor(err error) int {
	var xe *exitError
	if errors.As(err, &xe) {
		return xe.Code
	}
	return 1
}
