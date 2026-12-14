package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeRejectsInvalidOptions(t *testing.T) {
	for _, tc := range []struct{ flag, want string }{
		{"-save-every=0s", "-save-every"},
		{"-save-every=-1s", "-save-every"},
		{"-tls-key=key.pem", "-tls-cert"},
		{"-tls-cert=cert.pem", "-tls-key"},
	} {
		// Invalid address keeps the test from starting a listener even
		// if option validation regresses.
		err := runServe([]string{"-addr=invalid", tc.flag, filepath.Join(t.TempDir(), "design.dtool")})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("serve %s returned %v, want error mentioning %s", tc.flag, err, tc.want)
		}
	}
}

func TestSharedEditorOpensNativeDesign(t *testing.T) {
	path := filepath.Join(t.TempDir(), "design.dtool")
	ed, err := sharedEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	ed.Doc.Name = "Reopened"
	if err := save(ed, ""); err != nil {
		t.Fatal(err)
	}
	reopened, err := sharedEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Doc.Name != "Reopened" || reopened.Path != path {
		t.Fatalf("got %q at %q", reopened.Doc.Name, reopened.Path)
	}
}

func TestSharedEditorRejectsImportedDesign(t *testing.T) {
	path := filepath.Join(t.TempDir(), "image.svg")
	const data = `<svg width="100" height="100"><rect width="100" height="100"/></svg>`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sharedEditor(path); err == nil || !strings.Contains(err.Error(), ".dtool") {
		t.Fatalf("expected native format warning, got %v", err)
	}
}
