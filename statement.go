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

const unitRatePence = 25

type reading struct {
	date time.Time
	kwh  int
}

func Statement(r io.Reader) (string, error) {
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
	total := units * unitRatePence

	return fmt.Sprintf("Energy: %d kWh  £%s\n", units, pounds(total)), nil
}

func pounds(pence int) string {
	return fmt.Sprintf("%d.%02d", pence/100, pence%100)
}
