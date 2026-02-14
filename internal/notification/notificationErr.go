package notification

import (
	"errors"
)

var (
	ErrEmailNotFound            = errors.New("Email Not Found")
	ErrPhoneNumberNotFound      = errors.New("Phone number Not Found")
	ErrCantSendNotifcation      = errors.New("Cant send a notifcation rn")
	ErrMissingRepoImplemenation = errors.New("Implementation of the repo hasn't be done yet")
)
