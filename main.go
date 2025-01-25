package main

import (
	"archive/zip"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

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

	fLog, err := os.OpenFile("/var/tmp/sem1d.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)

	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}

	// defer fLog.Close()
	log.SetOutput(fLog)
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

	if err := r.ParseMultipartForm(0); err != nil { // max file size
		log.Println("Parsing Form failed:", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	POSTfile, POSTinfo, err := r.FormFile("file")
	if err != nil {
		log.Println("FormFile failed:", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	defer POSTfile.Close()
	log.Println("POST recieved file:", POSTinfo.Filename)

	buf := new(bytes.Buffer)
	io.Copy(buf, POSTfile)

	zipReader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		log.Println("zip.NewReader failed", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	dataCSV, err := zipReader.Open(zipReader.File[0].Name)
	if err != nil {
		log.Printf("no file '%s' in zip\n", zipReader.File[0].Name)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	csvBuf, err := io.ReadAll(dataCSV)
	if err != nil {
		log.Println("io.ReadAll zip:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	for i, CSVline := range strings.Split(string(csvBuf), "\n") {
		if i == 0 { // CSV header
			continue
		}

		re := regexp.MustCompile(`^(\d+),(.*),(.*),(.*),(.*)$`)
		match := re.FindStringSubmatch(CSVline)
		if re.NumSubexp() != 5 || len(match) != 5+1 {
			log.Printf("parse CVS line '%s' failed: %v", CSVline, err)
			continue
		}

		var id uint64
		var name, category string
		var price float64
		var create_date string

		id, _ = strconv.ParseUint(match[1], 10, 64)
		name = match[2]
		category = match[3]
		price, _ = strconv.ParseFloat(match[4], 64)
		create_date = match[5]

		if _, err := dbPG.Exec(context.Background(), `insert into prices(id,name,category,price,create_date) values ($1, $2, $3, $4, $5) on conflict (id) do nothing`, id, name, category, price, create_date); err != nil {
			log.Println("PG insert failed:", err)
			continue
		}
	}
	var json string
	if err := dbPG.QueryRow(context.Background(), `select row_to_json(j) v_total from (select total_items,total_categories,total_price from v_total) j`).Scan(&json); err != nil {
		log.Println("PG select failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
}

// GET /api/v0/prices
func HandleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("HandleGET")
	var CSV string
	// chr(10) == '\n'
	if err := dbPG.QueryRow(context.Background(), `SELECT 'id,name,category,price,create_date' ||chr(10)|| STRING_AGG(CONCAT_WS(',', id, name, category, price, create_date), chr(10) ORDER by id) as cvs_file FROM prices`).Scan(&CSV); err != nil {
		log.Println("PG select CVS failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	/*
		rows, err := dbPG.Query(context.Background(), `select * from prices where id is not null`)
		if err != nil {
			log.Println("PG select failed:", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	*/
	// Сжатие данных
	buff := new(bytes.Buffer)
	zipW := zip.NewWriter(buff)
	f, err := zipW.Create("data.csv")
	if err != nil {
		log.Println(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// write csv at once
	if _, err := f.Write([]byte(CSV)); err != nil {
		log.Println("write CSV to zip failed:", err)
	}

	/*
		// write csv header
		if _, err := f.Write([]byte("id,name,category,price,create_date\n")); err != nil {
			log.Println("write csv header failed:", err)
		}

		for rows.Next() {
			var id uint64
			var name, category string
			var price float64
			var create_date string

			if err := rows.Scan(&id, &name, &category, &price, &create_date); err != nil {
				log.Println("rows.Scan failed:", err)
				continue
			}
			// write csv data line
			if _, err := f.Write([]byte(fmt.Sprintf("%d,%s,%s,%.2f,%s\n", id, name, category, price, create_date))); err != nil {
				log.Println("write csv data failed:", err)
			}
		}
	*/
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
