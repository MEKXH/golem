package render

import (
	"testing"
)

var sampleThink = `<think>
This is a relatively long thought process.
It spans multiple lines.
We are thinking about the answer.
Still thinking...
Done thinking.
</think>
Here is the final response that is also quite long and has multiple sentences.`

func BenchmarkSplitThink(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SplitThink(sampleThink)
	}
}
