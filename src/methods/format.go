package methods

import (
	"fmt"
	"monkey-go/src/types"
	"regexp"
	"strconv"
)

// Only this bounded subset may reach the host formatter.
var formatPattern = regexp.MustCompile(`^(?:(0?)([1-9][0-9]{0,3}))?(?:\.([0-9]{1,3}))?([dboxXfs])$`)

// CheckFormat applies to primitive receivers, never to a user-defined method.
func CheckFormat(receiver *types.Type, spec string) error {
	if spec == "" {
		switch receiver.Kind() {
		case types.Integer, types.Float, types.Boolean, types.String:
			return nil
		}
		return fmt.Errorf("format requires a primitive scalar receiver")
	}
	parts := formatPattern.FindStringSubmatch(spec)
	if parts == nil {
		return fmt.Errorf("invalid format specifier %q", spec)
	}
	width, _ := strconv.Atoi(parts[2])
	precision, _ := strconv.Atoi(parts[3])
	if width > 4096 || precision > 100 {
		return fmt.Errorf("format width exceeds 4096 or precision exceeds 100")
	}
	return checkFormatVerb(receiver, parts)
}

func checkFormatVerb(receiver *types.Type, parts []string) error {
	verb := parts[4]
	if parts[3] != "" && verb != "f" {
		return fmt.Errorf("format precision requires f")
	}
	if verb == "s" && parts[1] != "" {
		return fmt.Errorf("zero padding requires a numeric format")
	}
	want := types.Integer
	switch verb {
	case "s":
		want = types.String
	case "f":
		want = types.Float
	}
	if receiver.Kind() != want {
		return fmt.Errorf("format %q does not match receiver type %s", verb, receiver)
	}
	return nil
}
