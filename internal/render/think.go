// Package render 提供用于处理和美化模型输出内容的渲染辅助工具。
package render

import (
	"strings"
)

// SplitThink 将原始文本内容拆分为“思考过程”和“最终回复”两部分。
// 返回值:
// - think: 提取出的思考过程内容（不含标签）
// - response: 移除思考标签后的回复内容
// - found: 是否在文本中找到了思考标签
func SplitThink(content string) (think, response string, found bool) {
	startTag := "<think>"
	endTag := "</think>"

	startIdx := strings.Index(content, startTag)
	if startIdx == -1 {
		return "", content, false
	}

	endIdx := strings.Index(content[startIdx+len(startTag):], endTag)
	if endIdx == -1 {
		return "", content, false
	}

	found = true
	firstThinkStart := startIdx + len(startTag)
	firstThinkEnd := firstThinkStart + endIdx
	think = strings.TrimSpace(content[firstThinkStart:firstThinkEnd])

	var b strings.Builder
	b.Grow(len(content) - (endIdx + len(startTag) + len(endTag)))
	b.WriteString(content[:startIdx])

	curr := firstThinkEnd + len(endTag)
	for {
		nextStart := strings.Index(content[curr:], startTag)
		if nextStart == -1 {
			b.WriteString(content[curr:])
			break
		}

		nextStart += curr
		nextEnd := strings.Index(content[nextStart+len(startTag):], endTag)
		if nextEnd == -1 {
			b.WriteString(content[curr:])
			break
		}

		b.WriteString(content[curr:nextStart])
		curr = nextStart + len(startTag) + nextEnd + len(endTag)
	}

	response = strings.TrimSpace(b.String())
	return think, response, true
}
