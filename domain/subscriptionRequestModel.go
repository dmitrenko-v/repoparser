package domain

import (
	"errors"
	"regexp"
)

var repoRegex = regexp.MustCompile(`^[a-zA-Z0-9]+(?:-[a-zA-Z0-9]+)*/[a-zA-Z0-9_.-]{1,100}$`)

type SubscriptionRequestModel struct {
	Email string
	Repo  string
}

func (model *SubscriptionRequestModel) Validate() error {
	if !IsValidEmail(model.Email) {
		return errors.New("invalid email")
	}

	if len(model.Repo) == 0 {
		return errors.New("repo cannot be empty")
	}

	if !repoRegex.Match([]byte(model.Repo)) {
		return errors.New("invalid repo format")
	}

	return nil
}
