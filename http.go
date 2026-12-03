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
	"path/filepath"
	"project_sem/internal/extract"
	"project_sem/internal/mycsv"
	"time"
)

// POST /api/v0/prices
func handlePOST(w http.ResponseWriter, r *http.Request) {
	log.Println("HandlePOST remote IP:", r.RemoteAddr)

	if err := r.ParseMultipartForm(maxPOSTFileSize); err != nil {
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
	totalCount := mycsv.FilterCSV(csvBuf, buf)

	counts, err := exportCSVtoPG(buf)
	if err != nil {
		log.Println("exportCSVtoPG:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	counts.TotalCount = totalCount

	jsonRes, err := json.Marshal(counts)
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
	var changed time.Time
	if !isHardLevel {
		var isValid bool
		var cacheFilename string
		if err := dbPG.QueryRow(context.Background(),
			`SELECT is_valid, changed, COALESCE(cache_filename, '') FROM price_cachefile`).
			Scan(&isValid, &changed, &cacheFilename); err != nil {
			log.Println("PG select is_valid failed:", err)
		} else if isValid && cacheFilename != "" {
			safePath := filepath.Join(DefaultCacheDir, filepath.Base(cacheFilename))
			if _, err := os.Stat(safePath); err == nil {
				sendCachedZipFile(w, r, safePath)
				return
			}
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
		saveZipCache(buff.Bytes(), changed)
	}
	sendUncachedZipFile(w, buff)
}

func sendZipHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
}

func sendUncachedZipFile(w http.ResponseWriter, buff *bytes.Buffer) { // из буфера
	sendZipHeader(w)
	w.Write(buff.Bytes())
}

func sendCachedZipFile(w http.ResponseWriter, r *http.Request, filename string) {
	sendZipHeader(w)
	http.ServeFile(w, r, filename)
}

func saveZipCache(data []byte, changed time.Time) {
	if changed.IsZero() {
		return
	}

	tmpFile, err := os.CreateTemp(DefaultCacheDir, DefaultZipFileName)
	if err != nil {
		log.Println("os.CreateTemp failed:", err)
		return
	}

	fullPath := tmpFile.Name()
	ok := false
	defer func() {
		if !ok {
			_ = tmpFile.Close()
			_ = os.Remove(fullPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		log.Println("Write cache file failed:", err)
		return
	}
	if err := tmpFile.Close(); err != nil {
		log.Println("Close cache file failed:", err)
		return
	}

	res, err := dbPG.Exec(context.Background(),
		`UPDATE price_cachefile SET cache_filename = $1, op = 'CACHE' WHERE id = 1 AND changed = $2 AND is_valid = false`,
		filepath.Base(fullPath), changed)
	if err != nil {
		log.Println("PG update cache_filename failed:", err)
		return
	}
	if res.RowsAffected() == 0 {
		return // данные успели обновиться или параллельный запрос уже сохранил кэш
	}

	ok = true
}
