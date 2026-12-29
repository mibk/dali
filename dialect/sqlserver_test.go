package dialect

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestSQLServer(t *testing.T) {
	tests := []struct {
		name  string
		write func(io.Writer)
		want  string
	}{
		{"identifier", func(w io.Writer) { SQLServer.EscapeIdent(w, "order") }, "[order]"},
		{"brackets", func(w io.Writer) { SQLServer.EscapeIdent(w, "a[b]]c") }, "[a[b]]]]c]"},
		{"false", func(w io.Writer) { SQLServer.EscapeBool(w, false) }, "0"},
		{"true", func(w io.Writer) { SQLServer.EscapeBool(w, true) }, "1"},
		{"empty string", func(w io.Writer) { SQLServer.EscapeString(w, "") }, "N''"},
		{"unicode", func(w io.Writer) { SQLServer.EscapeString(w, "東京 O'Brien\\") }, "N'東京 O''Brien\\'"},
		{"empty binary", func(w io.Writer) { SQLServer.EscapeBytes(w, nil) }, "0x"},
		{"binary", func(w io.Writer) { SQLServer.EscapeBytes(w, []byte{0, 39, 255}) }, "0x0027ff"},
		{"whole seconds", func(w io.Writer) { SQLServer.EscapeTime(w, time.Time{}) }, "'0001-01-01T00:00:00'"},
		{
			"fractional seconds",
			func(w io.Writer) {
				SQLServer.EscapeTime(w, time.Date(2024, 2, 29, 9, 8, 7, 123456789, time.FixedZone("CET", 3600)))
			},
			"'2024-02-29T09:08:07.1234567'",
		},
		{"parameter", func(w io.Writer) { SQLServer.WritePlaceholder(w, 12) }, "@p12"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			tt.write(&b)
			if got := b.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
