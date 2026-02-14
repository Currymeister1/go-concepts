package notification

import (
	"fmt"
)

type NotificationService interface {
	SendNotification(userId int, text string) error
}

type SimpleNotificationService struct {
	NotificationRepo NotificationRepo
}

func (sns SimpleNotificationService) SendNotification(userId int, text string) error {
	e, err := sns.NotificationRepo.GetEmail(userId)
	if err != nil {
		fmt.Printf("Something went wrong fetching the email %s\nTrying send a SMS instead\n", err)

		pn, err := sns.NotificationRepo.GetPhoneNumber(userId)
		if err != nil {
			return ErrCantSendNotifcation
		}
		fmt.Printf("Sending a sms to the user=%d with phoneNumber=%s\n", userId, pn)
		return nil
	}

	fmt.Printf("Sending an email to userId=%d with email=%s\n", userId, e)

	return nil
}
