package meter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	unitRatePence       = 25
	standingChargePence = 60
)

type reading struct {
	date time.Time
	kwh  int
}

func Statement(r io.Reader, format string) (string, error) {
	var readings []reading
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), ",")
		if len(fields) != 3 {
			return "", fmt.Errorf("bad reading line %q", scanner.Text())
		}
		date, err := time.Parse(time.DateOnly, fields[1])
		if err != nil {
			return "", fmt.Errorf("reading date: %w", err)
		}
		kwh, err := strconv.Atoi(fields[2])
		if err != nil {
			return "", fmt.Errorf("reading value: %w", err)
		}
		readings = append(readings, reading{date: date, kwh: kwh})
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if len(readings) < 2 {
		return "", errors.New("need at least two readings")
	}

	first, last := readings[0], readings[len(readings)-1]
	units := last.kwh - first.kwh
	days := int(last.date.Sub(first.date).Hours() / 24)
	energy := units * unitRatePence
	standing := days * standingChargePence
	total := energy + standing

	switch format {
	case "text":
		return fmt.Sprintf("Energy: %d kWh  £%s\nStanding charge: %d days  £%s\nTotal: £%s\n",
			units, pounds(energy), days, pounds(standing), pounds(total)), nil
	case "csv":
		return fmt.Sprintf("kwh,energy,days,standing,total\n%d,%s,%d,%s,%s\n",
			units, pounds(energy), days, pounds(standing), pounds(total)), nil
	}
	return "", fmt.Errorf("unknown statement format %q", format)
}

func pounds(pence int) string {
	return fmt.Sprintf("%d.%02d", pence/100, pence%100)
}
