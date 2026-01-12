package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func DetailedHandler(w http.ResponseWriter, r *http.Request) {
	var method string = r.Method
	var path string = r.URL.Path
	var ClientIp string = r.RemoteAddr
	var UserAgent string = r.Header.Get("User-Agent")
	var Contenttype string = r.Header.Get("Content-Type")
	q := r.URL.Query()
	for key, values := range q {
		fmt.Fprintf(w, "QueryKey: %s\n", key)
		fmt.Fprintf(w, "QueryValue  %s\n", values)
	}

	fmt.Fprintf(w, "Methods %s\n", method)
	fmt.Fprintf(w, "Path %s\n", path)
	fmt.Fprintf(w, "ClientIp %s\n", ClientIp)
	fmt.Fprintf(w, "userAgent %s\n", UserAgent)
	fmt.Fprintf(w, "ContentType %s\n", Contenttype)

}

func UserHandel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, "Welcome to the User page")

}

func Homehandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, "Welcome to the Home page")

}
func main() {
	//creating the custom server
	var mux *http.ServeMux = http.NewServeMux()
	mux.HandleFunc("/api/user", UserHandel)
	mux.HandleFunc("/", Homehandler)
	mux.HandleFunc("/api/details", DetailedHandler)
	server := &http.Server{
		Addr:         "localhost:8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Server is  Listening on url: http://localhost:8080/api/user")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start :", err)
	}
}
