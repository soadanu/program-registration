package functions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

// ShowRegisterForm renders the registration page..............nnn
func ShowRegisterForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	templates.ExecuteTemplate(w, "register.html", nil)
}

// HandleRegister processes the form, saves the registration, and redirects to Paystack.
func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	phone := r.FormValue("phone")

	if name == "" || email == "" || phone == "" {
		http.Error(w, "all fields are required", http.StatusBadRequest)
		return
	}

	ticketNumber, seatNumber := GenerateTicket()

	reg := &Registration{
		TicketNumber:  ticketNumber,
		Name:          name,
		Email:         email,
		Phone:         phone,
		Amount:        RegistrationFeeKobo, // fixed server-side, never from the form
		SeatNumber:    seatNumber,
		PaymentStatus: StatusPending,
	}
	SaveRegistration(reg)

	authURL, reference, err := initializePaystackTransaction(reg)
	if err != nil {
		http.Error(w, "could not start payment, please try again", http.StatusInternalServerError)
		return
	}

	reg.PaystackReference = reference
	http.Redirect(w, r, authURL, http.StatusSeeOther)
}

// --- Paystack integration ---

type paystackInitResponse struct {
	Status bool `json:"status"`
	Data   struct {
		AuthorizationURL string `json:"authorization_url"`
		Reference        string `json:"reference"`
	} `json:"data"`
}

func initializePaystackTransaction(reg *Registration) (authURL string, reference string, err error) {
	payload := map[string]interface{}{
		"email":        reg.Email,
		"amount":       reg.Amount,
		"callback_url": os.Getenv("APP_BASE_URL") + "/payment/callback?ticket=" + reg.TicketNumber,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "https://api.paystack.co/transaction/initialize", bytes.NewBuffer(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("PAYSTACK_SECRET_KEY"))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var result paystackInitResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", err
	}
	if !result.Status {
		return "", "", fmt.Errorf("paystack did not return success")
	}

	return result.Data.AuthorizationURL, result.Data.Reference, nil
}

// HandlePaymentCallback verifies the transaction after Paystack redirects back.
func HandlePaymentCallback(w http.ResponseWriter, r *http.Request) {
	ticketNumber := r.URL.Query().Get("ticket")
	reference := r.URL.Query().Get("reference")

	if ticketNumber == "" || reference == "" {
		http.Error(w, "missing ticket or reference", http.StatusBadRequest)
		return
	}

	verified, err := verifyPaystackTransaction(reference)
	if err != nil {
		http.Error(w, "could not verify payment", http.StatusInternalServerError)
		return
	}

	if verified {
		UpdateStatus(ticketNumber, StatusPaid)
	} else {
		UpdateStatus(ticketNumber, StatusFailed)
	}

	reg, err := GetRegistration(ticketNumber)
	if err != nil {
		http.Error(w, "registration not found", http.StatusNotFound)
		return
	}

	templates.ExecuteTemplate(w, "status.html", reg)
}

type paystackVerifyResponse struct {
	Status bool `json:"status"`
	Data   struct {
		Status string `json:"status"` // "success", "failed", "abandoned"
	} `json:"data"`
}

func verifyPaystackTransaction(reference string) (bool, error) {
	req, err := http.NewRequest("GET", "https://api.paystack.co/transaction/verify/"+reference, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("PAYSTACK_SECRET_KEY"))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result paystackVerifyResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return false, err
	}

	return result.Status && result.Data.Status == "success", nil
}
