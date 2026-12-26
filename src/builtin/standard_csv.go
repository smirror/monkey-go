package builtin

import (
	"encoding/csv"
	"errors"
	"io"
	"monkey-go/src/object"
	"strings"
)

func decodeCSV(args ...object.Object) object.Object {
	text, failure := inputText(args[0])
	if failure != nil {
		return failure
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.ReuseRecord = true
	var rows []object.Object
	remaining := maxDataItems
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if errors.Is(err, csv.ErrFieldCount) {
			return dataError("row_width")
		}
		if err != nil {
			return dataError("invalid_csv")
		}
		remaining -= len(row)
		if remaining < 0 {
			return dataError("too_large")
		}
		rows = append(rows, stringArray(row))
	}
	return Ok(&object.Array{Elements: rows})
}

func csvFields(table *object.Array, index, width, remaining int) ([]string, object.Object) {
	item, _ := table.At(int64(index))
	row, ok := item.(*object.Array)
	if !ok {
		return nil, runtimeError("expected Array<String>")
	}
	if index == 0 {
		width = row.Len()
	}
	if width == 0 || row.Len() != width {
		return nil, dataError("row_width")
	}
	if row.Len() > maxDataItems/table.Len() {
		return nil, dataError("too_large")
	}
	return csvStrings(row, remaining)
}

func csvStrings(row *object.Array, remaining int) ([]string, object.Object) {
	fields := make([]string, row.Len())
	for i := range fields {
		v, _ := row.At(int64(i))
		s, failure := inputText(v)
		if failure != nil {
			return nil, failure
		}
		remaining -= len(s)
		if remaining < 0 {
			return nil, dataError("too_large")
		}
		fields[i] = s
	}
	return fields, nil
}

func encodeCSV(args ...object.Object) object.Object {
	table, ok := args[0].(*object.Array)
	if !ok {
		return runtimeError("expected Array<Array<String>>")
	}
	var out strings.Builder
	writer := csv.NewWriter(&out)
	width := 0
	for i := range table.Len() {
		fields, failure := csvFields(table, i, width, maxDataBytes-out.Len())
		if failure != nil {
			return failure
		}
		width = len(fields)
		if err := writeCSVRow(writer, &out, fields); err != nil {
			return dataError("invalid_csv")
		}
		if out.Len() > maxDataBytes {
			return dataError("too_large")
		}
	}
	return Ok(&object.String{Value: out.String()})
}

func writeCSVRow(writer *csv.Writer, out *strings.Builder, fields []string) error {
	// A blank line would be skipped by encoding/csv on the next read.
	if len(fields) == 1 && fields[0] == "" {
		_, err := out.WriteString("\"\"\n")
		return err
	}
	if err := writer.Write(fields); err != nil {
		return err
	}
	writer.Flush()
	return writer.Error()
}
