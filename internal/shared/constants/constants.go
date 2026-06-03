package constants

import "net/textproto"

const (
	UserLogin = "user_login"
	Token     = "token"
)

const (
	Success = "success"
	Error   = "error"
)

const (
	Admin    = "admin"
	Customer = "customer"
)

var (
	XServiceName  = textproto.CanonicalMIMEHeaderKey("x-service-name")
	XApiKey       = textproto.CanonicalMIMEHeaderKey("x-apikey")
	XRequestAt    = textproto.CanonicalMIMEHeaderKey("x-request-at")
	Authorization = textproto.CanonicalMIMEHeaderKey("Authorization")
)
