package handlers

import (
	"github.com/gin-gonic/gin"
)

// ListNotifications — список уведомлений текущего пользователя.
func ListNotifications(c *gin.Context) {
	notImplementedAction(c, "получить уведомления")
}

// UnreadNotificationsCount — количество непрочитанных уведомлений.
func UnreadNotificationsCount(c *gin.Context) {
	notImplementedAction(c, "получить количество непрочитанных уведомлений")
}

// MarkNotificationRead — отметить уведомление прочитанным.
func MarkNotificationRead(c *gin.Context) {
	notImplementedAction(c, "отметить уведомление прочитанным")
}

// MarkAllNotificationsRead — отметить все уведомления прочитанными.
func MarkAllNotificationsRead(c *gin.Context) {
	notImplementedAction(c, "отметить все уведомления прочитанными")
}
