package tools

import (
	"testing"
)

var sampleHTML = `<html>
<head>
  <title>Test Page</title>
  <style>
    body { font-size: 12px; }
  </style>
  <script>
    console.log("hello");
  </script>
</head>
<body>
  <h1>Hello <b>World</b>!</h1>
  <p>This is a <a href="https://example.com">test</a> page.</p>
</body>
</html>`

func BenchmarkHtmlToText(b *testing.B) {
	for i := 0; i < b.N; i++ {
		htmlToText(sampleHTML)
	}
}
