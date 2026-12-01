package entity

import "time"

const (
	QRStatusPending  = "pending"
	QRStatusApproved = "approved"
	QRStatusRejected = "rejected"
	QRStatusExpired  = "expired"
)

type QR struct {
	Code       int64  `json:"code"`
	DeviceCode string `json:"deviceCode"`
}
type QRSession struct {
	DeviceId   string    `json:"deviceId"`
	DeviceName string    `json:"deviceName"`
	Code       int64     `json:"code"`
	DeviceCode string    `json:"deviceCode"`
	UserId     string    `json:"userId"`
	ApproveUrl string    `json:"approveUrl"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Status     string    `json:"status"`
}

type QRPollResult struct {
	Status        string        `json:"status"`
	LoginResponse LoginResponse `json:"loginResponse"`
}

type QRPollResponse struct {
	Status string  `json:"status"`
	User   *MeUser `json:"user,omitempty"`
}
