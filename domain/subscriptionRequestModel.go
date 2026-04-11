package domain

import (
	"errors"
	"regexp"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
var repoRegex = regexp.MustCompile(`^[a-zA-Z0-9]+(?:-[a-zA-Z0-9]+)*/[a-zA-Z0-9_.-]{1,100}$`)

type SubscriptionRequestModel struct {
	Email string
	Repo  string
}

func (model *SubscriptionRequestModel) Validate() error {
	if len(model.Email) == 0 {
		return errors.New("email cannot be empty")
	}

	if len(model.Email) > 255 {
		return errors.New("maximum length of email is 255 characters")
	}

	if len(model.Repo) == 0 {
		return errors.New("repo cannot be empty")
	}

	if !emailRegex.Match([]byte(model.Email)) {
		return errors.New("invalid email format")
	}

	if !repoRegex.Match([]byte(model.Repo)) {
		return errors.New("invalid repo format")
	}

	return nil
}
