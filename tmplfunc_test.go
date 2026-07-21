package tmplfunc_test

import (
	"bytes"
	"testing"
	"text/template"

	"github.com/shelepuginivan/tmplfunc"
)

type testCase struct {
	tmpl    string
	data    any
	want    string
	wantErr bool
}

func assert(t *testing.T, tt *testCase) {
	tmpl, err := template.New("test").Funcs(tmplfunc.FuncMap).Parse(tt.tmpl)
	if err != nil {
		t.Fatal("failed to compile template")
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, tt.data)

	if tt.wantErr && err == nil {
		t.Fatal("expected error, got nil")
	}
	if !tt.wantErr && err != nil {
		t.Fatal("unexpected error:", err)
	}

	got := buf.String()
	if tt.want != got {
		t.Fatalf("expected '%s', got '%s'", tt.want, got)
	}
}
