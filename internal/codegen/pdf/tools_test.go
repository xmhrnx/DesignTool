package pdf

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeSample writes the sample PDF to a temporary file.
func writeSample(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.pdf")
	if err := os.WriteFile(path, generateSample(t, Options{Title: "Sample"}), 0o644); err != nil {
		t.Fatalf("write sample: %v", err)
	}
	return path
}

// run runs a tool and returns its stdout, failing on errors or on any
// complaint written to stderr.
func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v\n%s%s", name, err, stdout.String(), stderr.String())
	}
	if s := strings.TrimSpace(stderr.String()); s != "" {
		t.Errorf("%s reported problems:\n%s", name, s)
	}
	return stdout.String()
}

func TestPdftotext(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	out := run(t, "pdftotext", writeSample(t), "-")
	if !strings.Contains(out, titleText) {
		t.Errorf("pdftotext lacks %q:\n%s", titleText, out)
	}
	if got := strings.Join(strings.Fields(out), " "); !strings.Contains(got, bodyText) {
		t.Errorf("pdftotext lacks %q:\n%s", bodyText, got)
	}
}

func TestQpdfCheck(t *testing.T) {
	if _, err := exec.LookPath("qpdf"); err != nil {
		t.Skip("qpdf not installed")
	}
	out := run(t, "qpdf", "--check", writeSample(t))
	if !strings.Contains(out, "No syntax or stream encoding errors") {
		t.Errorf("qpdf --check:\n%s", out)
	}
}

func TestMutool(t *testing.T) {
	if _, err := exec.LookPath("mutool"); err != nil {
		t.Skip("mutool not installed")
	}
	run(t, "mutool", "draw", "-o", filepath.Join(t.TempDir(), "page%d.png"), writeSample(t))
}
