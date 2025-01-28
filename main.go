/*
На простом уровне вы:

	вернёте весь список без фильтрации;
	загрузите zip-архив через POST-запрос к вашему серверу;
	развернёте СУБД вручную через терминал.

На продвинутом уровне вы:

	вернёте весь список без фильтрации;
	загрузите zip- или tar-архив через POST-запрос к вашему серверу;
	развернёте СУБД автоматически bash-скриптом.

На сложном уровне вы:

	отфильтруете данные по двум параметрам (дате и стоимости);
	загрузите zip- или tar-архив автоматически и проверите на дубликаты в существующей базе данных;
	соберёте решение через Docker.

Задание для продвинутого уровня:
Для успешного выполнения проекта реализуйте два эндпоинта (POST и GET) и разработайте три скрипта.
Эндпоинт POST /api/v0/prices?type=zip

	Входные данные:
	    Параметр запроса: тип архива (zip или tar). Если его нет, то тип архива по умолчанию — zip.
	    Тело запроса: архив с данными.
	Логика работы: разархивация архива, построчная запись в базу данных, возврат JSON с информацией о внесённых данных. Данные всегда корректны, поэтому проверять их на дубликаты, корректность и полноту не нужно.
	Выходные данные: JSON-объект, пример:

	{
	  "total_items": 100,
	  "total_categories": 15,
	  "total_price": 100000
	}

	Описание полей JSON:
	    total_items — общее количество добавленных элементов.
	    total_categories — общее количество категорий.
	    total_price — суммарная стоимость всех объектов в базе данных.

Эндпоинт GET /api/v0/prices

	Входные данные: отсутствуют.
	Логика работы: вытащить все записи из базы данных, сделать zip-архив с файлом data.csv, вернуть zip-архив.
	Выходные данные: zip-архив с файлом data.csv, в котором находятся данные из базы данных.

Скрипты

	prepare.sh — устанавливает зависимости приложения и подготавливает базу данных.
	run.sh — разворачивает приложение и базу данных на удалённом сервере через ssh. В качестве результата надо вернуть IP-адрес созданного сервера.
	tests.sh — запускает тесты API-запросов.

Задание для сложного уровня:
Для успешного выполнения проекта реализуйте два эндпоинта (POST и GET), разработайте три скрипта, создайте Dockerfile и обновите CI/CD-пайплайн.
Эндпоинт POST /api/v0/prices?type=zip

	Входные данные:
	    Параметр запроса: тип архива (zip или tar). Если его нет, то тип архива по умолчанию — zip.
	    Тело запроса: архив с данными.
	Логика работы: разархивация архива, проверка данных, построчная запись в базу данных, возврат JSON с информацией о внесённых данных. Данные не всегда корректны, поэтому их нужно проверить на дубликаты, корректность (соответствие формату) и полноту (наличие всех данных).
	Выходные данные: JSON-объект, пример:

	{
	  "total_count": 123,
	  "duplicates_count": 20,
	  "total_items": 100,
	  "total_categories": 15,
	  "total_price": 100000
	}

Описание полей JSON:

	total_count — общее количество строк в исходном файле.
	duplicates_count — количество дубликатов во входных данных и в СУБД.
	total_items — общее количество добавленных элементов.
	total_categories — общее количество категорий.
	total_price — суммарная стоимость всех объектов в базе данных.

Эндпоинт GET /api/v0/prices?start=2024-01-01&end=2024-01-31&min=300&max=1000

	Входные данные:
	    start — самая ранняя дата создания объектов. Формат: ГОД-МЕСЯЦ-ДЕНЬ.
	    end — самая поздняя дата объектов. Формат: ГОД-МЕСЯЦ-ДЕНЬ.
	    min — минимальная цена продукта. Формат: натуральное число (>0).
	    max — максимальная цена продукта. Формат: натуральное число (>0).
	Логика работы: вытащить все записи из базы данных в соответствии с фильтрами, сделать zip-архив с файлом data.csv, вернуть zip-архив.
	Выходные данные: zip-архив с файлом data.csv, в котором находятся данные из базы данных.

Скрипты

	prepare.sh — собирает Docker-образ.
	run.sh — создаёт сервер через Yandex Cloud API/CLI и разворачивает приложение и базу данных через Docker на удалённом сервере через ssh. В качестве результата надо вернуть IP-адрес созданного сервера.
	tests.sh — запускает тесты API-запросов.

Дополнительные задачи для сложного уровня

	Создать Dockerfile для сборки образа сервиса.
	Обновить CI/CD-пайплайн (GitHub Actions) — добавить job для:
	    сборки Docker-образа;
	    запуска Docker-контейнера с сервисом;
	    запуска скриптов.
*/
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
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
	SQLInsertCVS       = `insert into prices(name,category,price,create_date) values ($1, $2, $3, $4) on conflict (id) do nothing returning 1`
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

	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", *host, *port), HTTPRouter); err != nil {
		log.Fatal(err)
	}

}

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

	csvBuf, err := extract(r.Form.Get("type"), buf)
	if err != nil {
		log.Println("extract POST file failed:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	reCSVline := regexp.MustCompile(`^(\d+),(\w+),(\w+),(\d+\.?\d{0,2}),(\d{4}-\d{2}-\d{2})$`)
	wholeCSV := strings.FieldsFunc(string(csvBuf), func(c rune) bool { return c == '\n' })
	total_count, duplicates_count := len(wholeCSV), 0
	for i, lineCSV := range wholeCSV {
		match := reCSVline.FindStringSubmatch(lineCSV)
		if reCSVline.NumSubexp()+1 != len(match) { // match[0] - вся строка целиком
			if i > 0 {
				log.Printf("parse by regexp failed, CSV line: '%s'\n", lineCSV)
			} else { // by rfc4180 CSV header is optional
				total_count--
			}
			continue
		}

		id, err := strconv.ParseUint(match[1], 10, 64)
		if err != nil {
			continue
		}
		name := match[2]
		category := match[3]
		price, err := strconv.ParseFloat(match[4], 64)
		if err != nil {
			continue
		}
		if _, err = time.Parse("2006-01-02", match[5]); err != nil {
			continue
		}
		create_date := match[5]

		if err := dbPG.QueryRow(context.Background(), SQLInsertCVS, name, category, price, create_date).Scan(&id); err != nil {
			if err == pgx.ErrNoRows {
				duplicates_count++
			}
			log.Println("PG insert CSV line failed:", err)
			continue
		}
	}

	var total_items, total_categories, total_price int
	if err := dbPG.QueryRow(context.Background(), `SELECT total_categories,total_price FROM v_total`).Scan(&total_categories, &total_price); err != nil {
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
func handleGET(w http.ResponseWriter, r *http.Request) {
	log.Println("handleGET remote IP:", r.RemoteAddr)

	conn, err := dbPG.Acquire(context.Background())
	if err != nil {
		log.Println("Error acquiring a connection from the pool:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer conn.Release()

	// проверяем можем ли мы использовать последний response.zip
	strSQL, isHardLevel := generateRequestPGCopyTo(r.URL)
	if !isHardLevel {
		var isValid bool
		if err := dbPG.QueryRow(context.Background(), `SELECT is_valid FROM v_price_cachefile`).Scan(&isValid); err != nil {
			log.Println("PG select is_valid failed:", err)
		} else if isValid {
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
			http.ServeFile(w, r, DefaultZipFileName)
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
	res, err := conn.Conn().PgConn().CopyTo(context.Background(), zipIOWriter, strSQL)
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
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if err := dbPG.QueryRow(context.Background(), `INSERT INTO price_cachefile(is_valid,op) VALUES (true,'CACHE')`); err != nil {
			log.Println("PG set is_valid failed:", err)
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename='response.zip'")
		http.ServeFile(w, r, DefaultZipFileName)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename='response_hard.zip'")
	w.Write(buff.Bytes())
}
