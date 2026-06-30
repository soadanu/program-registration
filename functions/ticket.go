package functions

import (
	"fmt"
	"sync/atomic"
)

// seatCounter increments atomically for every new registration,
// so concurrent registrations never receive duplicate seat numbers.
var seatCounter int64 = 0

// GenerateTicket creates a new unique ticket number and seat number.
func GenerateTicket() (ticketNumber string, seatNumber int) {
	next := atomic.AddInt64(&seatCounter, 1)
	seatNumber = int(next)
	ticketNumber = fmt.Sprintf("TICKET-%04d", seatNumber)
	return ticketNumber, seatNumber
}
