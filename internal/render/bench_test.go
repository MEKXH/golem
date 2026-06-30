package render

import (
	"testing"
)

var benchInput = "some prefix <think>\nI am thinking about the best solution.\nThis might take a while.\n</think> The final answer is 42."
var benchInputNoThink = "Just a regular response with no thinking."

func BenchmarkSplitThink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SplitThink(benchInput)
	}
}

func BenchmarkSplitThinkNoThink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SplitThink(benchInputNoThink)
	}
}
