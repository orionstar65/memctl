package main

import (
	"errors"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/auth"
)

func mapAPIErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, auth.ErrNotLoggedIn) {
		return exitAuth(err)
	}
	var se *api.StatusError
	if errors.As(err, &se) {
		if se.IsAuthFailure() {
			return exitAuth(err)
		}
		return exitAPI(err)
	}
	return err
}
