package main

import (
	"bytes"
	"testing"
)

func TestPrinter(t *testing.T) {
	buffer := bytes.Buffer{}
	Print(&buffer, "Golang")

	got := buffer.String()
	want := "Using Golang"

	if got != want {
		t.Errorf("got %q, want %q",got,want)
	}
}