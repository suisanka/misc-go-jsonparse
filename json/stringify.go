package json

import (
	"fmt"
	"sort"
	"strings"
)

func Stringify(val JSONValue) string {
	var sb strings.Builder
	stringify(&sb, val, false, "", "")
	return sb.String()
}

func PrettyStringify(val JSONValue, indent string) string {
	var sb strings.Builder
	stringify(&sb, val, true, "", indent)
	return sb.String()
}

func stringify(sb *strings.Builder, val JSONValue, pretty bool, currentIndent string, indentStep string) {
	switch v := val.(type) {
	case *JSONObject:
		if len(*v) == 0 {
			sb.WriteString("{}")
			return
		}
		sb.WriteString("{")
		if pretty {
			sb.WriteString("\n")
		}

		keys := make([]string, 0, len(*v))
		for k := range *v {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		newIndent := currentIndent + indentStep
		for i, k := range keys {
			if i > 0 {
				sb.WriteString(",")
				if pretty {
					sb.WriteString("\n")
				}
			}
			if pretty {
				sb.WriteString(newIndent)
			}
			fmt.Fprintf(sb, "%q", k)
			sb.WriteString(":")
			if pretty {
				sb.WriteString(" ")
			}
			stringify(sb, (*v)[k], pretty, newIndent, indentStep)
		}

		if pretty {
			sb.WriteString("\n")
			sb.WriteString(currentIndent)
		}
		sb.WriteString("}")

	case *JSONArray:
		if len(*v) == 0 {
			sb.WriteString("[]")
			return
		}
		sb.WriteString("[")
		if pretty {
			sb.WriteString("\n")
		}

		newIndent := currentIndent + indentStep
		for i, elem := range *v {
			if i > 0 {
				sb.WriteString(",")
				if pretty {
					sb.WriteString("\n")
				}
			}
			if pretty {
				sb.WriteString(newIndent)
			}
			stringify(sb, elem, pretty, newIndent, indentStep)
		}

		if pretty {
			sb.WriteString("\n")
			sb.WriteString(currentIndent)
		}
		sb.WriteString("]")

	case *JSONString:
		fmt.Fprintf(sb, "%q", string(*v))
	case *JSONNumber:
		fmt.Fprintf(sb, "%v", float64(*v))
	case *JSONBoolean:
		fmt.Fprintf(sb, "%t", bool(*v))
	case *JSONNull:
		sb.WriteString("null")
	default:
		sb.WriteString("null")
	}
}
