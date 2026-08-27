package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOutputFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(path, []byte("1\n3\n5\n7\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}

	want := "Linear Regression Line: y = 2.000000x + 1.000000\n" +
		"Pearson Correlation Coefficient: 1.0000000000\n"
	if got := stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestReadValuesSupportsWindowsLineEndings(t *testing.T) {
	values, err := readValues(strings.NewReader("10\r\n20\r\n30\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 3 || values[0] != 10 || values[1] != 20 || values[2] != 30 {
		t.Fatalf("readValues() = %v, want [10 20 30]", values)
	}
}

func TestRunReportsBadInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.txt")
	if err := os.WriteFile(path, []byte("10\nnot-a-number\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "line 2") {
		t.Errorf("stderr = %q, want line number", stderr.String())
	}
}

func TestRunDoesNotPrintNaNForConstantMaxFloat64(t *testing.T) {
	path := filepath.Join(t.TempDir(), "max-float.txt")
	data := "1.7976931348623157e308\n1.7976931348623157e308\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{path}, &stdout, &stderr); code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want no statistical output", stdout.String())
	}
	if !strings.Contains(stderr.String(), "zero variance") {
		t.Errorf("stderr = %q, want zero-variance error", stderr.String())
	}
}
