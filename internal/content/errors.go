package content

import (
	"fmt"
	"strings"
)

// FieldError pinpoints a validation problem: which file, which field, what's wrong.
type FieldError struct {
	File  string
	Field string
	Msg   string
}

func (e FieldError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("%s: %s", e.File, e.Msg)
	}
	return fmt.Sprintf("%s: %s: %s", e.File, e.Field, e.Msg)
}

// Errors collects every problem found, so authors can fix them all in one pass.
type Errors []FieldError

func (es Errors) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "content validation failed with %d error(s):", len(es))
	for _, e := range es {
		b.WriteString("\n  - ")
		b.WriteString(e.Error())
	}
	return b.String()
}

func (es *Errors) add(file, field, format string, args ...any) {
	*es = append(*es, FieldError{File: file, Field: field, Msg: fmt.Sprintf(format, args...)})
}

func (es Errors) orNil() error {
	if len(es) == 0 {
		return nil
	}
	return es
}
