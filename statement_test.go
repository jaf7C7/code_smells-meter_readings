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

func TestTextStatementChargesForUnitsUsedAndDaysCovered(t *testing.T) {
	got, err := meter.Statement(strings.NewReader(readings), "text")
	if err != nil {
		t.Fatal(err)
	}
	want := "Energy: 340 kWh  £88.40\n" +
		"Standing charge: 30 days  £18.00\n" +
		"Total: £106.40\n"
	if got != want {
		t.Errorf("Statement = %q, want %q", got, want)
	}
}

func TestStatementNeedsAtLeastTwoReadings(t *testing.T) {
	if _, err := meter.Statement(strings.NewReader("E10K04417,2025-01-01,10250\n"), "text"); err == nil {
		t.Error("Statement with one reading succeeded, want an error")
	}
}

func TestCSVStatementHasTheSameFigures(t *testing.T) {
	got, err := meter.Statement(strings.NewReader(readings), "csv")
	if err != nil {
		t.Fatal(err)
	}
	want := "kwh,energy,days,standing,total\n" +
		"340,88.40,30,18.00,106.40\n"
	if got != want {
		t.Errorf("Statement = %q, want %q", got, want)
	}
}

func TestRejectsUnknownFormats(t *testing.T) {
	if _, err := meter.Statement(strings.NewReader(readings), "pdf"); err == nil {
		t.Error("Statement(pdf) succeeded, want an error")
	}
}
