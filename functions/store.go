package functions

import (
	"errors"
	"sync"
)

// store holds all registrations, keyed by TicketNumber.
// Wrapped with sync.Mutex so concurrent requests can't corrupt the map.
var store = struct {
	sync.Mutex
	data map[string]*Registration
}{
	data: make(map[string]*Registration),
}

// SaveRegistration adds a new registration to the store.
func SaveRegistration(r *Registration) {
	store.Lock()
	defer store.Unlock()
	store.data[r.TicketNumber] = r
}

// GetRegistration looks up a registration by ticket number.
func GetRegistration(ticketNumber string) (*Registration, error) {
	store.Lock()
	defer store.Unlock()

	r, ok := store.data[ticketNumber]
	if !ok {
		return nil, errors.New("registration not found")
	}
	return r, nil
}

// UpdateStatus changes the payment status of an existing registration.
func UpdateStatus(ticketNumber string, status PaymentStatus) error {
	store.Lock()
	defer store.Unlock()

	r, ok := store.data[ticketNumber]
	if !ok {
		return errors.New("registration not found")
	}
	r.PaymentStatus = status
	return nil
}
