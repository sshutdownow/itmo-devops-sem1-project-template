package main

// super simple server based on exec (zip, psql)

import (
	"archive/zip"
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	port = flag.Int("port", 8080, "port for http server")
	host = flag.String("host", "localhost", "host for http server")
	dbPG *pgxpool.Pool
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

	// urlExample := "postgres://username:password@localhost:5432/database_name"
	poolConfig, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalln("Unable to parse DATABASE_URL:", err)
	}

	dbPG, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		log.Fatalln("Unable to create connection pool:", err)
	}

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

	rows, err := dbPG.Query(context.Background(), `select * from prices where id is not null`)
	if err != nil {
		log.Println("Error sending notification:", err)
	}
	// Сжатие данных
	buff := new(bytes.Buffer)
	zipW := zip.NewWriter(buff)
	f, err := zipW.Create("data.csv")
	if err != nil {
		log.Println(err)
	}

	// write csv header
	_, err = f.Write([]byte("id,name,category,price,create_date\n"))
	if err != nil {
		log.Println("write csv header:", err)
	}

	for rows.Next() {
		// id,name,category,price,create_date
		var id uint64
		var name, category string
		var price float64
		var create_date string

		if err := rows.Scan(&id, &name, &category, &price, &create_date); err != nil {
			log.Println("rows.Scan failed:", err)
		}

		if _, err := f.Write([]byte(fmt.Sprintf("%d,%s,%s,%.2f,%s\n", id, name, category, price, create_date))); err != nil {
			log.Println("write csv data:", err)
		}
	}

	// Запись данных в архив
	if err := zipW.Close(); err != nil {
		log.Println("zip close failed:", err)
	}
	zipFileName := "/wwwroot/response.zip"
	if err := os.MkdirAll(filepath.Dir(zipFileName), 0700); err != nil {
		log.Println("os.MkdirAll failed:", err)
	}
	if err := os.WriteFile(zipFileName, buff.Bytes(), 0600); err != nil {
		log.Println("os.WriteFile failed:", err)
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
	http.ServeFile(w, r, zipFileName)
}
