package render

import (
	"strings"
	"testing"
)

var benchInput string

func init() {
	var builder strings.Builder
	builder.WriteString("Some prefix text.\n")
	for i := 0; i < 100; i++ {
		builder.WriteString("This is some regular text that just goes on and on.\n")
	}
	builder.WriteString("<think>\nThis is a long thinking block.\n")
	for i := 0; i < 50; i++ {
		builder.WriteString("Thinking... ")
	}
	builder.WriteString("\n</think>\n")
	for i := 0; i < 100; i++ {
		builder.WriteString("This is the response text.\n")
	}
	benchInput = builder.String()
}

func BenchmarkSplitThink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SplitThink(benchInput)
	}
}
