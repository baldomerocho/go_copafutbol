package notifications

var GlobalService *NotificationService

func Init() {
	GlobalService = NewNotificationService()
}
