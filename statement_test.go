package meter_test

import (
	"strings"
	"testing"

	meter "meter_readings"
)

const readings = `E10K04417,2025-01-01,10250
E10K04417,2025-01-15,10400
E10K04417,2025-01-31,10590
`

func TestStatementChargesForUnitsUsedAndDaysCovered(t *testing.T) {
	got, err := meter.Statement(strings.NewReader(readings))
	if err != nil {
		t.Fatal(err)
	}
	want := "Energy: 340 kWh  £85.00\n" +
		"Standing charge: 30 days  £18.00\n" +
		"Total: £103.00\n"
	if got != want {
		t.Errorf("Statement = %q, want %q", got, want)
	}
}

func TestStatementNeedsAtLeastTwoReadings(t *testing.T) {
	if _, err := meter.Statement(strings.NewReader("E10K04417,2025-01-01,10250\n")); err == nil {
		t.Error("Statement with one reading succeeded, want an error")
	}
}
