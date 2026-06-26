package testbench

import (
	"strings"
	"testing"
)

func BenchmarkReplaceAll(b *testing.B) {
	template := "SELECT * FROM users WHERE id = {{id}} AND name = '{{name}}' AND role = '{{role}}' AND status = '{{status}}' AND created_at > '{{created_at}}';"
	resolved := map[string]string{
		"id": "123",
		"name": "john_doe",
		"role": "admin",
		"status": "active",
		"created_at": "2023-01-01",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sql := template
		for key, value := range resolved {
			sql = strings.ReplaceAll(sql, "{{"+key+"}}", value)
		}
	}
}

func BenchmarkStringBuilder(b *testing.B) {
	template := "SELECT * FROM users WHERE id = {{id}} AND name = '{{name}}' AND role = '{{role}}' AND status = '{{status}}' AND created_at > '{{created_at}}';"
	resolved := map[string]string{
		"id": "123",
		"name": "john_doe",
		"role": "admin",
		"status": "active",
		"created_at": "2023-01-01",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sql := template
		var sb strings.Builder
		sb.Grow(len(sql) + 50) // Estimate growth

		remaining := sql
		for {
			start := strings.Index(remaining, "{{")
			if start == -1 {
				sb.WriteString(remaining)
				break
			}

			sb.WriteString(remaining[:start])

			end := strings.Index(remaining[start:], "}}")
			if end == -1 {
				sb.WriteString(remaining[start:])
				break
			}
			end += start

			key := remaining[start+2 : end]
			if val, ok := resolved[key]; ok {
				sb.WriteString(val)
			} else {
				sb.WriteString(remaining[start : end+2])
			}

			remaining = remaining[end+2:]
		}
		_ = sb.String()
	}
}
