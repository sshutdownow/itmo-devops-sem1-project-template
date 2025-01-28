package main

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"time"
)

func generateRequestPGCopyTo(getRequest *url.URL) (string, bool) {
	dateStart, dateEnd, strMin, strMax := getRequest.Query().Get("start"), getRequest.Query().Get("end"), getRequest.Query().Get("min"), getRequest.Query().Get("max")

	if len(dateStart)+len(dateEnd)+len(strMin)+len(strMax) > 0 {
		// HardLevel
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
