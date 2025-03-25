package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"project_sem/internal/extract"
	"project_sem/internal/mycsv"
)

// POST /api/v0/prices
func handlePOST(w http.ResponseWriter, r *http.Request) {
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

	csvBuf, err := extract.Extract(r.Form.Get("type"), buf) // untar or unzip
	if err != nil {
		log.Println("extract POST file failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	buf.Reset()
	total_count := mycsv.FilterCSV(csvBuf, buf)

	counts, err := exportCSVtoPG(buf)
	if err != nil {
		log.Println("exportCSVtoPG:", err)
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
			counts[0],
			counts[1],
			counts[2],
			counts[3],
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
func handleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("handleGET remote IP:", r.RemoteAddr)

	// проверяем можем ли мы использовать последний response.zip
	strSQLCopy, isHardLevel := generateRequestPGCopyTo(r.URL)
	if !isHardLevel {
		var isValid bool
		if err := dbPG.QueryRow(context.Background(), `SELECT is_valid FROM v_price_cachefile`).Scan(&isValid); err != nil {
			log.Println("PG select is_valid failed:", err)
		} else if isValid {
			sendCachedZipFile(w, r)
			return
		}
	}

	buff := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buff)
	zipIOWriter, err := zipWriter.Create("data.csv")
	if err != nil {
		log.Println("zipWriter.Create('data.csv') failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// получаем CSV-файл из PostgreSQL максимально эффективным способом (COPY)
	conn, err := dbPG.Acquire(context.Background())
	if err != nil {
		log.Println("Error acquiring a connection from the pool:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer conn.Release()

	res, err := conn.Conn().PgConn().CopyTo(context.Background(), zipIOWriter, strSQLCopy)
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
	if !isHardLevel {
		if err := os.WriteFile(DefaultZipFileName, buff.Bytes(), 0600); err != nil {
			log.Println("os.WriteFile failed:", err)
			sendUncachedZipFile(w, buff) // пробуем из буфера
			return
		}
		if _, err := dbPG.Exec(context.Background(), `INSERT INTO price_cachefile(is_valid,op) VALUES (true,'CACHE')`); err != nil {
			log.Println("PG set is_valid failed:", err)
		}
		sendCachedZipFile(w, r)
		return
	}
	sendUncachedZipFile(w, buff)
}

func sendUncachedZipFile(w http.ResponseWriter, buff *bytes.Buffer) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response_hard.zip'")
	w.Write(buff.Bytes())
}

func sendCachedZipFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
	http.ServeFile(w, r, DefaultZipFileName)
}
