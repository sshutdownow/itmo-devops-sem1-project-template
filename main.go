package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DefaultCacheDir    = "/wwwroot"
	DefaultZipFileName = "response*.zip"
	maxPOSTFileSize    = (1 << 24)
)

var (
	port  = flag.Int("port", 8080, "port for http server")
	host  = flag.String("host", "localhost", "host for http server")
	dbURL = flag.String("dburl", "postgres://", "url example postgres://username:password@localhost:5432/database_name")
	dbPG  *pgxpool.Pool
)

func init() {
	flag.Usage = func() {
		fmt.Printf("Usage: %s [host='localhost'] [port=8080] [dburl='postgres://']\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(0)
	}
	flag.Parse()
}

func main() {
	log.Println("Starting http server.")

	poolConfig, err := pgxpool.ParseConfig(*dbURL)
	if err != nil {
		log.Fatalln("Unable to parse dburl:", err)
	}

	dbPG, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		log.Fatalln("Unable to create connection pool:", err)
	}
	defer dbPG.Close()

	HTTPRouter := http.NewServeMux()

	HTTPRouter.HandleFunc("/api/v0/prices", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleGET(w, r)
		case http.MethodPost:
			handlePOST(w, r)
		default:
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	})

	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", *host, *port), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Handle remote IP:", r.RemoteAddr)
		HTTPRouter.ServeHTTP(w, r)
	})); err != nil {
		log.Fatal(err)
	}
}
