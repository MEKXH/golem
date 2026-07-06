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
	if startIdx != -1 {
		endIdx := strings.Index(content[startIdx+7:], "</think>")
		if endIdx != -1 {
			endIdx += startIdx + 7
			think = strings.TrimSpace(content[startIdx+7 : endIdx])

			// Fast path for a single think block
			if strings.Index(content[endIdx+8:], "<think>") == -1 {
				return think, strings.TrimSpace(content[:startIdx] + content[endIdx+8:]), true
			}

			// Slow path for multiple think blocks
			var sb strings.Builder
			sb.Grow(len(content))

			curr := 0
			for {
				s := strings.Index(content[curr:], "<think>")
				if s == -1 {
					sb.WriteString(content[curr:])
					break
				}
				s += curr

				e := strings.Index(content[s+7:], "</think>")
				if e == -1 {
					sb.WriteString(content[curr:])
					break
				}
				e += s + 7

				sb.WriteString(content[curr:s])
				curr = e + 8
			}

			return think, strings.TrimSpace(sb.String()), true
		}
	}
	return "", content, false
}
