package functions

// PaymentStatus is a typed string so only the constants below are valid values.
type PaymentStatus string

const (
	StatusPending PaymentStatus = "pending"
	StatusPaid    PaymentStatus = "paid"
	StatusFailed  PaymentStatus = "failed"
)

// RegistrationFeeKobo is the fixed registration fee: ₦5,000 in kobo
// (Paystack requires amounts in the smallest currency unit).
const RegistrationFeeKobo = 500000

// Registration represents a single person's registration for the program.
type Registration struct {
	TicketNumber      string
	Name              string
	Email             string
	Phone             string
	Amount            int // always RegistrationFeeKobo, set by the server, never by user input
	SeatNumber        int
	PaymentStatus     PaymentStatus
	PaystackReference string
}
