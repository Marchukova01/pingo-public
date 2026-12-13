package models

import "time"

type Notifications struct {
	EnableAny     bool `json:"notifsEnableAny"`
	EnableDefault bool `json:"notifsEnableDefault"`
	DaysInAdvance int  `json:"notifsDaysInAdvance"`
}

// Optional request fields use pointers so omitted values can receive defaults.
type NotificationsInput struct {
	EnableAny     *bool `json:"notifsEnableAny"`
	EnableDefault *bool `json:"notifsEnableDefault"`
	DaysInAdvance *int  `json:"notifsDaysInAdvance" validate:"omitnil,gte=0"`
}

// User is the JSON representation returned to the client.
// UserSalary is an optional integer number of kopecks for RUB.
type User struct {
	ID                string        `json:"id,omitempty"`
	UserName          string        `json:"userName"`
	PasswordEnabled   bool          `json:"passwordEnabled"`
	NotificationEmail *string       `json:"notificationEmail"`
	EmailVerified     bool          `json:"notificationEmailVerified"`
	UserCurrency      string        `json:"userCurrency"`
	UserSalary        *int64        `json:"userSalary"`
	UserNotifications Notifications `json:"userNotifications"`
	CreateDate        string        `json:"createDate"`
	UpdateDate        string        `json:"updateDate"`
	LastSeenAt        *time.Time    `json:"lastSeenAt"`
}

// CreateUserRequest contains only fields accepted by POST /users.
type CreateUserRequest struct {
	UserName          string              `json:"userName" validate:"required,max=20"`
	UserCurrency      string              `json:"userCurrency" validate:"eq=RUB"`
	UserSalary        *int64              `json:"userSalary" validate:"omitempty,gt=0"`
	UserNotifications *NotificationsInput `json:"userNotifications"`
}

// PatchUserRequest contains fields accepted by PATCH /users/{id}.
type PatchUserRequest struct {
	UserName          PatchField[string]             `json:"userName"`
	UserCurrency      PatchField[string]             `json:"userCurrency"`
	UserSalary        PatchField[int64]              `json:"userSalary"`
	UserNotifications PatchField[PatchNotifications] `json:"userNotifications"`
}

type PatchNotifications struct {
	EnableAny     PatchField[bool] `json:"notifsEnableAny"`
	EnableDefault PatchField[bool] `json:"notifsEnableDefault"`
	DaysInAdvance PatchField[int]  `json:"notifsDaysInAdvance"`
}
