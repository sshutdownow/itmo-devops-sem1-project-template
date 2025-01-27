package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DefaultZipFileName = "/wwwroot/response.zip"
	SQLInsertCVS       = `insert into prices(id,name,category,price,create_date) values ($1, $2, $3, $4, $5) on conflict (id) do nothing returning 1`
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

	HTTPRouter := http.NewServeMux()

	HTTPRouter.HandleFunc("/api/v0/prices", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			HandleGET(w, r)
		case http.MethodPost:
			HandlePOST(w, r)
		default:
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	})

	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", *host, *port), HTTPRouter); err != nil {
		log.Fatal(err)
	}

}

// POST /api/v0/prices
func HandlePOST(w http.ResponseWriter, r *http.Request) {
	log.Println("HandlePOST remote IP:", r.RemoteAddr)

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
	if _, err = io.Copy(buf, POSTfile); err != nil {
		log.Println("Copy from POST file failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var csvBuf []byte
	if r.Form.Get("type") == "tar" {
		tarReader := tar.NewReader(bytes.NewReader(buf.Bytes()))
		for {
			tarHeader, err := tarReader.Next()
			switch {
			case err == io.EOF: // no more files
				goto TAR_END
			case err != nil:
				log.Println("tarReader.Next failed:", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			case tarHeader == nil:
				continue
			case tarHeader.Typeflag == tar.TypeDir: // dir
				continue
			case tarHeader.Typeflag == tar.TypeReg: // file
				if csvBuf, err = io.ReadAll(tarReader); err != nil {
					log.Println("io.ReadAll tar:", err)
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					return
				}
			}
		}
	TAR_END:
	} else { // zip
		zipReader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil {
			log.Println("zip.NewReader failed", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		zipCSV, err := zipReader.Open(zipReader.File[0].Name)
		if err != nil {
			log.Printf("no file '%s' in zip\n", zipReader.File[0].Name)
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}

		if csvBuf, err = io.ReadAll(zipCSV); err != nil {
			log.Println("io.ReadAll zip:", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	reCSVline := regexp.MustCompile(`^(\d+),(.*),(.*),(\d+\.?\d{0,2}),(\d{4}-\d{2}-\d{2})$`)
	CSVLines := strings.FieldsFunc(string(csvBuf), func(c rune) bool { return c == '\n' })
	total_count, duplicates_count := len(CSVLines), 0
	for i, CSVline := range CSVLines {
		match := reCSVline.FindStringSubmatch(CSVline)
		if reCSVline.NumSubexp()+1 != len(match) { // match[0] - вся строка целиком
			if i > 0 {
				log.Printf("parse by regexp failed, CSV line: '%s'\n", CSVline)
			} else { // by rfc4180 CSV header is optional
				total_count--
			}
			continue
		}

		id, _ := strconv.ParseUint(match[1], 10, 64)
		name := match[2]
		category := match[3]
		price, _ := strconv.ParseFloat(match[4], 64)
		create_date := match[5]

		if err := dbPG.QueryRow(context.Background(), SQLInsertCVS, id, name, category, price, create_date).Scan(&id); err != nil {
			if err == pgx.ErrNoRows {
				duplicates_count++
			}
			log.Println("PG insert CSV line failed:", err)
			continue
		}
	}

	var total_items, total_categories, total_price int
	if err := dbPG.QueryRow(context.Background(), `SELECT total_items,total_categories,total_price FROM v_total`).Scan(&total_items, &total_categories, &total_price); err != nil {
		log.Println("PG select totals failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	jsonRes, err := json.Marshal(
		struct {
			TotalCount      int `json:"total_count"`
			DuplicatesCount int `json:"duplicates_count"`
			TotalItems      int `json:"total_items"`
			TotalCategories int `json:"total_categories"`
			TotalPrice      int `json:"total_price"`
		}{
			total_count,
			duplicates_count,
			total_items,
			total_categories,
			total_price,
		},
	)
	if err != nil {
		log.Println("json.Marshal failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(jsonRes))
}

// GET /api/v0/prices
func HandleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("HandleGET remote IP:", r.RemoteAddr)
	var dateStart, dateEnd string = r.URL.Query().Get("start"), r.URL.Query().Get("end")
	if _, err := time.Parse("2006-01-02", dateStart); err != nil {
		dateStart = "1900-01-01"
	}
	if _, err := time.Parse("2006-01-02", dateEnd); err != nil {
		dateEnd = "3000-01-01"
	}
	priceMin, err := strconv.ParseFloat(r.URL.Query().Get("min"), 64)
	if err != nil || priceMin < 0 {
		priceMin = 0
	}
	priceMax, err := strconv.ParseFloat(r.URL.Query().Get("max"), 64)
	if err != nil || priceMax < 0 {
		priceMax = math.MaxFloat64
	}

	buff := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buff)
	zipIOWriter, err := zipWriter.Create("data.csv")
	if err != nil {
		log.Println("zipWriter.Create('data.csv') failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	conn, err := dbPG.Acquire(context.Background())
	if err != nil {
		log.Println("Error acquiring a connection from the pool:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer conn.Release()
	//dateStart, _ = conn.Conn().PgConn().EscapeString(dateStart)
	//dateEnd, _ = conn.Conn().PgConn().EscapeString(dateEnd)
	// получаем CSV-файл из PostgreSQL максимально эффективным способом
	res, err := conn.Conn().PgConn().CopyTo(context.Background(), zipIOWriter, //`COPY prices TO STDOUT DELIMITER ',' CSV HEADER`)
		fmt.Sprintf("COPY (SELECT * FROM prices WHERE %f >= price AND price <= %f AND '%s'::date >= create_date AND create_date <= '%s'::date) TO STDOUT DELIMITER ',' CSV HEADER",
			priceMin, priceMax, dateStart, dateEnd))
	if err != nil {
		log.Println("CopyTo failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	log.Printf("PostgreSQL exported %d rows to CSV\n", res.RowsAffected())

	if err := zipWriter.Close(); err != nil {
		log.Println("zipWriter.Close failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if err := os.WriteFile(DefaultZipFileName, buff.Bytes(), 0600); err != nil {
		log.Println("os.WriteFile failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
	http.ServeFile(w, r, DefaultZipFileName)
}
