package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Message struct {
	Msg string `json:"msg"`
}

func HomeHandel(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method is not Allowed", http.StatusMethodNotAllowed)
	}
	w.Header().Set("Content-Type", "application/json")
	data := Message{Msg: "Welcome to Home page"}
	json.NewEncoder(w).Encode(data)
}
func main() {
	fmt.Println("http server")
	http.HandleFunc("/home", HomeHandel)
	const url = `http://Localhost:8080/home`
	fmt.Printf("Server is Listening on url: %s\n", url)
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		log.Fatal("Server failed to start :", err)
	}
}
