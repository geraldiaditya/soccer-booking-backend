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
	System   = "system"

	AdminRoleID    uint = 1
	CustomerRoleID uint = 2
)

var (
	XServiceName  = textproto.CanonicalMIMEHeaderKey("x-service-name")
	XApiKey       = textproto.CanonicalMIMEHeaderKey("x-api-key")
	XRequestAt    = textproto.CanonicalMIMEHeaderKey("x-request-at")
	Authorization = textproto.CanonicalMIMEHeaderKey("Authorization")
)

type FieldScheduleStatusName string
type FieldScheduleStatus int

const (
	Available FieldScheduleStatus = 100
	Booked    FieldScheduleStatus = 200

	AvailableString FieldScheduleStatusName = "Available"
	BookedString    FieldScheduleStatusName = "Booked"
)

var mapFieldScheduleStatusIntToString = map[FieldScheduleStatus]FieldScheduleStatusName{
	Available: AvailableString,
	Booked:    BookedString,
}

var mapFieldScheduleStatusStringToInt = map[FieldScheduleStatusName]FieldScheduleStatus{
	AvailableString: Available,
	BookedString:    Booked,
}

func (f FieldScheduleStatus) GetStatusString() FieldScheduleStatusName {
	return mapFieldScheduleStatusIntToString[f]
}

func (f FieldScheduleStatusName) GetStatusInt() FieldScheduleStatus {
	return mapFieldScheduleStatusStringToInt[f]
}

type PaymentStatus int
type PaymentStatusString string

const (
	Initial    PaymentStatus = 0
	Pending    PaymentStatus = 100
	Settlement PaymentStatus = 200
	Expire     PaymentStatus = 300

	InitialString    PaymentStatusString = "initial"
	PendingString    PaymentStatusString = "pending"
	SettlementString PaymentStatusString = "settlement"
	ExpireString     PaymentStatusString = "expire"
)

var mapPaymentStatusStringToInt = map[PaymentStatusString]PaymentStatus{
	InitialString:    Initial,
	PendingString:    Pending,
	SettlementString: Settlement,
	ExpireString:     Expire,
}

var mapPaymentStatusIntToString = map[PaymentStatus]PaymentStatusString{
	Initial:    InitialString,
	Pending:    PendingString,
	Settlement: SettlementString,
	Expire:     ExpireString,
}

func (p PaymentStatusString) String() string { return string(p) }
func (p PaymentStatus) Int() int             { return int(p) }
func (p PaymentStatus) GetStatusString() PaymentStatusString {
	return mapPaymentStatusIntToString[p]
}
func (p PaymentStatusString) GetStatusInt() PaymentStatus {
	return mapPaymentStatusStringToInt[p]
}
