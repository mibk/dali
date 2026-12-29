package dialect

import (
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"
)

// SQLServer implements Escaper for Microsoft SQL Server drivers that
// accept @p1, @p2, ... as parameter names.
//
// EscapeTime writes the local date and time as a datetime2 literal,
// without a time zone offset. Convert to the desired location first.
var SQLServer Escaper = sqlServer{}

type sqlServer struct{}

func (sqlServer) EscapeIdent(w io.Writer, ident string) {
	writeByte(w, '[')
	io.WriteString(w, strings.ReplaceAll(ident, "]", "]]"))
	writeByte(w, ']')
}

func (sqlServer) EscapeBool(w io.Writer, v bool) {
	if v {
		writeByte(w, '1')
	} else {
		writeByte(w, '0')
	}
}

func (sqlServer) EscapeString(w io.Writer, s string) {
	// Use a Unicode literal to avoid conversion through the database code page.
	io.WriteString(w, "N'")
	io.WriteString(w, strings.ReplaceAll(s, "'", "''"))
	writeByte(w, '\'')
}

func (sqlServer) EscapeBytes(w io.Writer, b []byte) {
	io.WriteString(w, "0x")
	hex.NewEncoder(w).Write(b)
}

func (sqlServer) EscapeTime(w io.Writer, t time.Time) {
	// ISO 8601 is independent of SET DATEFORMAT. datetime2 has 100 ns precision.
	io.WriteString(w, t.Format("'2006-01-02T15:04:05.9999999'"))
}

func (sqlServer) WritePlaceholder(w io.Writer, n int) {
	fmt.Fprintf(w, "@p%d", n)
}
