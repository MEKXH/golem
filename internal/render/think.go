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
	startIdx := strings.Index(content, "<think>")
	if startIdx == -1 {
		return "", content, false
	}

	endIdx := strings.Index(content[startIdx+7:], "</think>")
	if endIdx == -1 {
		return "", content, false
	}

	think = strings.TrimSpace(content[startIdx+7 : startIdx+7+endIdx])

	var sb strings.Builder
	sb.Grow(len(content))

	currIdx := 0
	for {
		sIdx := strings.Index(content[currIdx:], "<think>")
		if sIdx == -1 {
			sb.WriteString(content[currIdx:])
			break
		}
		sIdx += currIdx

		eIdx := strings.Index(content[sIdx+7:], "</think>")
		if eIdx == -1 {
			sb.WriteString(content[currIdx:])
			break
		}
		eIdx += sIdx + 7 + 8 // 8 is len("</think>")

		sb.WriteString(content[currIdx:sIdx])
		currIdx = eIdx
	}

	response = strings.TrimSpace(sb.String())
	return think, response, true
}
