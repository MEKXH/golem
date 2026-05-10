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

	var sb strings.Builder
	sb.Grow(len(content))

	currentIdx := 0

	for {
		sIdx := strings.Index(content[currentIdx:], "<think>")
		if sIdx == -1 {
			sb.WriteString(content[currentIdx:])
			break
		}
		sIdx += currentIdx

		eIdx := strings.Index(content[sIdx+7:], "</think>")
		if eIdx == -1 {
			sb.WriteString(content[currentIdx:])
			break
		}
		eIdx += sIdx + 7

		if !found {
			think = strings.TrimSpace(content[sIdx+7 : eIdx])
			found = true
		}

		sb.WriteString(content[currentIdx:sIdx])
		currentIdx = eIdx + 8
	}

	if found {
		response = strings.TrimSpace(sb.String())
	} else {
		response = content
	}

	return think, response, found
}
