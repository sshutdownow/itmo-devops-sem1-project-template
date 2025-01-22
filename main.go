package main

// super simple server based on exec (zip, psql)

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

var (
	port = flag.Int("port", 8080, "port for http server")
	host = flag.String("host", "localhost", "host for http server")
)

func init() {
	flag.Usage = func() {
		fmt.Printf("Usage: %s [host='localhost'] [port=8080]\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(0)
	}
	flag.Parse()
}

func main() {
	log.Println("Starting http server.")

	HTTPRouter := http.NewServeMux()

	HTTPRouter.HandleFunc("/api/v0/prices", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			HandleGET(w, r)
		case http.MethodPost:
			HandlePOST(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", *host, *port), HTTPRouter); err != nil {
		log.Fatal(err)
	}

}

// POST /api/v0/prices
func HandlePOST(w http.ResponseWriter, r *http.Request) {
	log.Println("HandlePOST")

}

// GET /api/v0/prices
func HandleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("HandleGET")

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")

	http.ServeFile(w, r, "/wwwroot/response.zip")

}
