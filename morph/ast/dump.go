package ast

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/morphaion/core/morph/token"
)

// Dump writes a node as indented text without positions, for golden
// tests and debugging.
func Dump(n any) string {
	var b strings.Builder
	dump(&b, reflect.ValueOf(n), 0)
	return b.String()
}

var posType = reflect.TypeOf(token.Pos{})

func dump(b *strings.Builder, v reflect.Value, depth int) {
	indent := strings.Repeat("  ", depth)
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			b.WriteString("nil\n")
			return
		}
		dump(b, v.Elem(), depth)
	case reflect.Slice:
		if v.Len() == 0 {
			b.WriteString("[]\n")
			return
		}
		b.WriteString("[\n")
		for i := range v.Len() {
			b.WriteString(indent + "  ")
			dump(b, v.Index(i), depth+1)
		}
		b.WriteString(indent + "]\n")
	case reflect.Struct:
		t := v.Type()
		if t == reflect.TypeOf(token.Token{}) {
			tk := v.Interface().(token.Token)
			fmt.Fprintf(b, "%s %q\n", tk.Kind, tk.Text)
			return
		}
		if t == reflect.TypeOf(Ident{}) {
			fmt.Fprintf(b, "%q\n", v.Interface().(Ident).Name)
			return
		}
		if t == reflect.TypeOf(QName{}) {
			parts := v.Interface().(QName).Parts
			names := make([]string, len(parts))
			for i, p := range parts {
				names[i] = p.Name
			}
			fmt.Fprintf(b, "%s\n", strings.Join(names, "."))
			return
		}
		b.WriteString(t.Name() + "\n")
		for i := range t.NumField() {
			f := v.Field(i)
			if t.Field(i).Type == posType || f.IsZero() {
				continue
			}
			b.WriteString(indent + "  " + t.Field(i).Name + ": ")
			dump(b, f, depth+1)
		}
	default:
		fmt.Fprintf(b, "%v\n", v.Interface())
	}
}
