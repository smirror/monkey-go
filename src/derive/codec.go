package derive

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
)

//go:embed codec.mk
var codecProgram string

// Codec generates encode and decode for a flat struct of u8 and Bool fields.
// Wire version 1 stores one byte per field in declaration order.
func (s Schema) Codec(name string) (string, []diagnostic.Diagnostic) {
	return s.generate(name, "codec", monkeyCodec)
}

func codecHeader(info Info) string {
	return fmt.Sprintf("// codec-v1 schema.mk sha256=%x codec.mk sha256=%x\n", sha256.Sum256([]byte(info.Definition.Source.Text)), sha256.Sum256([]byte(codecProgram)))
}

func monkeyCodec(name string, info Info) (string, []diagnostic.Diagnostic) {
	fields := info.Root.Fields()
	if len(fields) == 0 || len(fields) > maxFields {
		return "", reject(info.Definition, "codec requires 1 to 32 fields")
	}
	// Only checked, bounded ASCII identifiers and Boolean tags cross into
	// this session, as literals. Do not install the schema or its macros.
	var args []string
	for _, f := range fields {
		flag := types.Equal(f.Type, types.Bool)
		if !flag && !types.Equal(f.Type, types.U8) {
			return "", reject(info.Definition, "codec expects u8 or Bool for "+f.Name)
		}
		args = append(args, fmt.Sprintf("(%q, %t)", f.Name, flag))
	}
	call := fmt.Sprintf("\ncodec(%q, [%s])", name, strings.Join(args, ", "))
	session := engine.NewSession(engine.Options{Typed: true})
	r := session.Execute("codec.mk", codecProgram+call)
	if len(r.Diagnostics) != 0 {
		return "", r.Diagnostics
	}
	text, ok := r.Value.(*object.String)
	if !ok {
		return "", reject(info.Definition, "codec generator must produce String")
	}
	return codecHeader(info) + text.Value, nil
}
