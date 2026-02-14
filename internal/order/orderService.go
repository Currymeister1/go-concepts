package order

import (
	"fmt"

	"github.com/Currymeister1/go-concepts/internal/notification"
)

type OrderServoce struct {
	NotificationService notification.NotificationService
}

func (oService OrderServoce) ProccesOrder(userId int) {
	fmt.Printf("Processing order for customer %d started\n", userId)

	if err := oService.NotificationService.SendNotification(userId, "Your order was successful"); err != nil {
		fmt.Printf("Some error occured: %s", err)
		fmt.Println("Stopping processing will retry again")
		return
	}

	fmt.Printf("Processing order for customer %d finished\n", userId)
}
