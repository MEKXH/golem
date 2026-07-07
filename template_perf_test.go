package main

import (
	"strings"
	"testing"
)

var templateStr = "SELECT * FROM {{table}} WHERE {{column}} = '{{value}}' AND {{status}} = 'active' AND {{table}}.id > 10"
var resolvedMap = map[string]string{
	"table":  "users",
	"column": "email",
	"value":  "test@example.com",
	"status": "user_status",
}

func RenderSequentialReplace(template string, resolved map[string]string) string {
	sql := template
	for key, value := range resolved {
		sql = strings.ReplaceAll(sql, "{{"+key+"}}", value)
	}
	return sql
}

func RenderSinglePass(template string, resolved map[string]string) string {
	var builder strings.Builder
	// Pre-allocate slightly larger buffer to reduce growth allocations
	builder.Grow(len(template) + len(template)/2)

	remaining := template
	for {
		startIdx := strings.Index(remaining, "{{")
		if startIdx == -1 {
			builder.WriteString(remaining)
			break
		}

		builder.WriteString(remaining[:startIdx])
		remaining = remaining[startIdx+2:]

		endIdx := strings.Index(remaining, "}}")
		if endIdx == -1 {
			builder.WriteString("{{")
			builder.WriteString(remaining)
			break
		}

		key := remaining[:endIdx]
		if val, ok := resolved[key]; ok {
			builder.WriteString(val)
		} else {
			builder.WriteString("{{")
			builder.WriteString(key)
			builder.WriteString("}}")
		}

		remaining = remaining[endIdx+2:]
	}

	return builder.String()
}

func BenchmarkRenderSequentialReplace(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RenderSequentialReplace(templateStr, resolvedMap)
	}
}

func BenchmarkRenderSinglePass(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RenderSinglePass(templateStr, resolvedMap)
	}
}
