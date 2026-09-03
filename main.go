package main

import (
	"log"
	"net/http"

	"program-registration/functions"
)

func main() {
	http.HandleFunc("/", functions.ShowRegisterForm)
	http.HandleFunc("/register", functions.HandleRegister)
	http.HandleFunc("/payment/callback", functions.HandlePaymentCallback)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
//.........