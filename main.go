package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DefaultZipFileName = "/wwwroot/response.zip"
	SQLInsertCVS       = `insert into prices(id,name,category,price,create_date) values ($1, $2, $3, $4, $5) on conflict (id) do nothing`
	SQLSelectJSON      = `SELECT row_to_json(j) as JSONResponse FROM (SELECT total_items,total_categories,total_price FROM v_total) j`
	SQLSelectCVS       = `SELECT 'id,name,category,price,create_date' || chr(10) || -- chr(10) == '\n'
									STRING_AGG (CONCAT_WS(',', id, name, category, price, create_date),
												chr(10) ORDER by id) || chr(10) as CVSFile FROM prices`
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
	for i, CSVline := range strings.FieldsFunc(string(csvBuf), func(c rune) bool { return c == '\n' } ) {
		if i == 0 { // CSV header
			continue
		}

		match := reCSVline.FindStringSubmatch(CSVline)
		if reCSVline.NumSubexp()+1 != len(match) { // match[0] - вся строка целиком
			log.Printf("parse by regexp failed, CSV line: '%s'\n", CSVline)
			continue
		}

		id, _ := strconv.ParseUint(match[1], 10, 64)
		name := match[2]
		category := match[3]
		price, _ := strconv.ParseFloat(match[4], 64)
		create_date := match[5]

		if _, err := dbPG.Exec(context.Background(), SQLInsertCVS, id, name, category, price, create_date); err != nil {
			log.Println("PG insert CSV line failed:", err)
			continue
		}
	}
	var json string
	if err := dbPG.QueryRow(context.Background(), SQLSelectJSON).Scan(&json); err != nil {
		log.Println("PG select JSON failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
}

// GET /api/v0/prices
func HandleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("HandleGET remote IP:", r.RemoteAddr)
/*
	var CSV string
	// получаем готовый CSV целиком
	if err := dbPG.QueryRow(context.Background(), SQLSelectCVS).Scan(&CSV); err != nil {
		log.Println("PG select CVS failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
*/
	// Сжатие данных
	buff := new(bytes.Buffer)
	zipW := zip.NewWriter(buff)
	f, err := zipW.Create("data.csv")
	if err != nil {
		log.Println("zipW.Create('data.csv') failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// получаем готовый CSV целиком и отправляем в zip
	resCopy, err := dbPG.CopyToWriter(f, `COPY prices TO STDOUT WITH (DELIMITER ',', FORMAT CSV, HEADER)`)
	if err != nil {
		log.Errorf("COPY CSV to STDOUT: %+v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
    	} 
	log.Printf("COPY CSV exported %d rows\n", resCopy.RowsAffected())
/*
	// отправляем CSV в zip
	if _, err := f.Write([]byte(CSV)); err != nil {
		log.Println("write CSV to zip failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
*/
	// Запись данных в архив
	if err := zipW.Close(); err != nil {
		log.Println("zip close failed:", err)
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
