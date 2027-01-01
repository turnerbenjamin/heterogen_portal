package writer

import (
	"fmt"
	"strings"
)

type Writer struct {
	sb *strings.Builder
}

func New() *Writer {
	return &Writer{sb: &strings.Builder{}}
}

func (w *Writer) Write(statement string, args ...any) {
	if w.sb == nil {
		w.sb = &strings.Builder{}
	}
	fmt.Fprintf(w.sb, statement, args...)
}

func (w *Writer) NewLine() {
	w.Write("\n")
}

func (w *Writer) WriteLine(statement string, args ...any) {
	w.Write(statement, args...)
	w.NewLine()
}

func (w *Writer) String() string {
	return w.sb.String()
}

func StrLit(str string) string {
	return fmt.Sprintf("\"%s\"", str)
}

func SnakeToPascal(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})

	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}

	return strings.Join(parts, "")
}

func SnakeToDisplay(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-'
	})

	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}

	return strings.Join(parts, " ")
}

func SnakeToCamel(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})

	for i, part := range parts {
		if part == "" {
			continue
		}
		if i == 0 {
			parts[i] = strings.ToLower(part)
		} else {
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		}
	}

	return strings.Join(parts, "")
}
