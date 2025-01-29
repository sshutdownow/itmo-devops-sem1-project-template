package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func generateRequestPGCopyTo(getRequest *url.URL) (string, bool) {
	dateStart, dateEnd, strMin, strMax := getRequest.Query().Get("start"), getRequest.Query().Get("end"), getRequest.Query().Get("min"), getRequest.Query().Get("max")

	if len(dateStart)+len(dateEnd)+len(strMin)+len(strMax) > 0 {
		// сложный уровнь
		var err error
		var priceMin, priceMax float64
		if _, err = time.Parse("2006-01-02", dateStart); err != nil {
			dateStart = `1900-01-01`
		}
		if _, err = time.Parse("2006-01-02", dateEnd); err != nil {
			dateEnd = `3000-01-01`
		}
		priceMin, err = strconv.ParseFloat(strMin, 64)
		if err != nil || priceMin < 0 {
			priceMin = 0
		}
		priceMax, err = strconv.ParseFloat(strMax, 64)
		if err != nil || priceMax < 0 {
			priceMax = math.MaxFloat64
		}
		return fmt.Sprintf(
				"COPY (SELECT * FROM prices WHERE %f <= price AND price <= %f AND '%s'::date <= create_date AND create_date <= '%s'::date) TO STDOUT DELIMITER ',' CSV HEADER",
				priceMin, priceMax, dateStart, dateEnd),
			true
	}
	// простой и продвинутый
	return `COPY prices TO STDOUT DELIMITER ',' CSV HEADER`, false
}

func exportCSVtoPG(buf *bytes.Buffer) (counts []int, err error) {

	conn, err := dbPG.Acquire(context.Background())
	if err != nil {
		log.Println("Error acquiring a connection from the pool:", err)
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(context.Background())
	if err != nil {
		log.Println("BEGIN failed:", err)
		return nil, err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(),
		`CREATE TEMPORARY TABLE _temp_prices
		("name" varchar(255) NOT NULL, category varchar(255) NOT NULL, price numeric(8, 2) NOT NULL, create_date date NOT NULL)
		ON COMMIT DROP`)
	if err != nil {
		log.Println("CREATE TEMPORARY TABLE failed:", err)
		return nil, err
	}
	// импортируем CSV-файл на сервер PostgreSQL максимально эффективным способом (COPY)
	res, err := tx.Conn().PgConn().CopyFrom(
		context.Background(),
		strings.NewReader(buf.String()), // ON_ERROR 'ignore' поддерживается PG только с v17
		`COPY _temp_prices (name,category,price,create_date) FROM STDIN WITH (FORMAT CSV, HEADER, DELIMITER ',');--, ON_ERROR 'ignore')`)
	if err != nil {
		log.Println("CopyFrom failed:", err)
		return nil, err
	}
	log.Printf("PostgreSQL imported %d rows from CSV\n", res.RowsAffected())

	res, err = tx.Exec(context.Background(), `DELETE FROM _temp_prices WHERE EXISTS (SELECT 1 FROM prices WHERE
			_temp_prices.name = prices.name AND prices.category = _temp_prices.category AND prices.price = _temp_prices.price)`)
	if err != nil {
		log.Println("DELETE FROM _temp_prices... failed:", err)
		return nil, err
	}
	log.Printf("PostgreSQL deleted %d dup rows from TEMP table\n", res.RowsAffected())
	duplicates_count := int(res.RowsAffected())

	res, err = tx.Exec(context.Background(), `INSERT INTO prices (name,category,price,create_date)
											SELECT name,category,price,create_date FROM _temp_prices ON CONFLICT DO NOTHING`)
	if err != nil {
		log.Println("INSERT INTO prices... failed:", err)
		return nil, err
	}
	log.Printf("PostgreSQL copied %d rows from TMP to prices\n", res.RowsAffected())
	total_items := int(res.RowsAffected())

	var total_categories, total_price int
	if err := tx.QueryRow(context.Background(), `SELECT total_categories,total_price FROM v_total`).Scan(&total_categories, &total_price); err != nil {
		log.Println("PG select totals failed:", err)
		return nil, err
	}

	err = tx.Commit(context.Background())
	if err != nil {
		log.Println("COMMIT failed:", err)
		return nil, err
	}

	counts = []int{
		duplicates_count,
		total_items,
		total_categories,
		total_price,
	}

	return counts, nil
}
