package render

import (
	"strings"
	"testing"
)

var benchmarkInput = strings.Repeat("A regular text without think tag.", 10) + "<think>" + strings.Repeat("Some thinking process inside the tag. ", 20) + "</think>" + strings.Repeat("More text after think tag.", 10)

func BenchmarkSplitThink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SplitThink(benchmarkInput)
	}
}

func BenchmarkSplitThink_NoThink(b *testing.B) {
	input := strings.Repeat("A regular text without think tag. ", 50)
	for i := 0; i < b.N; i++ {
		SplitThink(input)
	}
}
