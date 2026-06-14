package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

const (
	defaultBraveSearchEndpoint = "https://api.search.brave.com/res/v1/web/search"
	defaultDuckSearchEndpoint  = "https://duckduckgo.com/html/"
	defaultWebTimeout          = 15 * time.Second
	defaultWebFetchMaxBytes    = 256 * 1024
	maxWebFetchBytes           = 1024 * 1024
	maxWebSearchResults        = 20
)

var (
	ddgResultLinkRe = regexp.MustCompile(`(?is)<a[^>]*class="[^"]*result__a[^"]*"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
)

// WebSearchInput 定义了 web_search 工具的输入参数。
type WebSearchInput struct {
	Query      string `json:"query" jsonschema:"required,description=The search query"`
	MaxResults int    `json:"max_results" jsonschema:"description=Optional per-request result limit"`
}

// WebSearchResult 表示单条搜索结果。
type WebSearchResult struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

// WebSearchOutput 定义了 web_search 工具的执行结果。
type WebSearchOutput struct {
	Query   string            `json:"query"`
	Results []WebSearchResult `json:"results"`
}

type webSearchToolImpl struct {
	apiKey        string
	maxResults    int
	braveEndpoint string
	duckEndpoint  string
	client        *http.Client
}

func (w *webSearchToolImpl) execute(ctx context.Context, input *WebSearchInput) (*WebSearchOutput, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return nil, fmt.Errorf("query is required")
	}

	limit := resolveWebSearchLimit(input.MaxResults, w.maxResults)
	apiKey := strings.TrimSpace(w.apiKey)

	// 优先尝试 Brave Search API（如果已配置 API Key）
	if apiKey != "" {
		out, err := w.searchWithBrave(ctx, query, limit)
		if err == nil {
			return out, nil
		}
	}

	// 回退到 DuckDuckGo HTML 搜索
	return w.searchWithDuckDuckGo(ctx, query, limit)
}

func resolveWebSearchLimit(requested, defaultLimit int) int {
	limit := requested
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit <= 0 {
		limit = 5
	}
	if limit > maxWebSearchResults {
		limit = maxWebSearchResults
	}
	return limit
}

func (w *webSearchToolImpl) searchWithBrave(ctx context.Context, query string, limit int) (*WebSearchOutput, error) {
	u, err := url.Parse(w.braveEndpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid search endpoint: %w", err)
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("count", fmt.Sprintf("%d", limit))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", strings.TrimSpace(w.apiKey))

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("web search failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var brave struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&brave); err != nil {
		return nil, fmt.Errorf("failed to parse search response: %w", err)
	}

	out := &WebSearchOutput{
		Query:   query,
		Results: make([]WebSearchResult, 0, len(brave.Web.Results)),
	}
	for _, item := range brave.Web.Results {
		out.Results = append(out.Results, WebSearchResult{
			Title:       item.Title,
			URL:         item.URL,
			Description: item.Description,
		})
	}
	return out, nil
}

func (w *webSearchToolImpl) searchWithDuckDuckGo(ctx context.Context, query string, limit int) (*WebSearchOutput, error) {
	u, err := url.Parse(w.duckEndpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid duck search endpoint: %w", err)
	}
	q := u.Query()
	q.Set("q", query)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", "golem-web-search/1.0")

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("duckduckgo search failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWebFetchBytes))
	if err != nil {
		return nil, err
	}
	htmlBody := string(body)

	matches := ddgResultLinkRe.FindAllStringSubmatch(htmlBody, limit)
	results := make([]WebSearchResult, 0, len(matches))
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		rawURL := strings.TrimSpace(html.UnescapeString(m[1]))
		title := strings.TrimSpace(htmlToText(html.UnescapeString(m[2])))
		if rawURL == "" || title == "" {
			continue
		}
		finalURL := decodeDuckRedirect(rawURL, u)
		results = append(results, WebSearchResult{
			Title:       title,
			URL:         finalURL,
			Description: "",
		})
	}

	return &WebSearchOutput{
		Query:   query,
		Results: results,
	}, nil
}

func decodeDuckRedirect(rawURL string, base *url.URL) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	if parsed.IsAbs() {
		return parsed.String()
	}
	if strings.HasPrefix(parsed.Path, "/l/") {
		uddg := parsed.Query().Get("uddg")
		if decoded, err := url.QueryUnescape(uddg); err == nil && strings.TrimSpace(decoded) != "" {
			return decoded
		}
	}
	if base != nil {
		return base.ResolveReference(parsed).String()
	}
	return rawURL
}

// NewWebSearchTool 创建 web_search 工具实例，用于在互联网上搜索最新信息。
func NewWebSearchTool(apiKey string, maxResults int) (tool.InvokableTool, error) {
	if maxResults <= 0 {
		maxResults = 5
	}
	impl := &webSearchToolImpl{
		apiKey:        apiKey,
		maxResults:    maxResults,
		braveEndpoint: defaultBraveSearchEndpoint,
		duckEndpoint:  defaultDuckSearchEndpoint,
		client: &http.Client{
			Timeout: defaultWebTimeout,
		},
	}
	return utils.InferTool("web_search", "Search the web for up-to-date information", impl.execute)
}

// WebFetchInput 定义了 web_fetch 工具的输入参数。
type WebFetchInput struct {
	URL      string `json:"url" jsonschema:"required,description=The target URL to fetch"`
	MaxBytes int    `json:"max_bytes" jsonschema:"description=Optional maximum response bytes to keep"`
}

// WebFetchOutput 定义了 web_fetch 工具的执行结果。
type WebFetchOutput struct {
	URL         string `json:"url"`
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	Truncated   bool   `json:"truncated"`
}

type webFetchToolImpl struct {
	client   *http.Client
	maxBytes int
}

func (w *webFetchToolImpl) execute(ctx context.Context, input *WebFetchInput) (*WebFetchOutput, error) {
	rawURL := strings.TrimSpace(input.URL)
	if rawURL == "" {
		return nil, fmt.Errorf("url is required")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme: %s", parsed.Scheme)
	}

	maxBytes := input.MaxBytes
	if maxBytes <= 0 {
		maxBytes = w.maxBytes
	}
	if maxBytes <= 0 {
		maxBytes = defaultWebFetchMaxBytes
	}
	if maxBytes > maxWebFetchBytes {
		maxBytes = maxWebFetchBytes
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "golem-web-fetch/1.0")

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxBytes+1)))
	if err != nil {
		return nil, err
	}

	truncated := false
	if len(body) > maxBytes {
		body = body[:maxBytes]
		truncated = true
	}

	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	content := string(body)
	// 如果是 HTML 页面，则尝试剥离标签提取纯文本
	if strings.Contains(contentType, "text/html") {
		content = htmlToText(content)
	}

	out := &WebFetchOutput{
		URL:         rawURL,
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Content:     strings.TrimSpace(content),
		Truncated:   truncated,
	}

	if resp.StatusCode >= 400 {
		return out, fmt.Errorf("web fetch failed with status %d", resp.StatusCode)
	}
	return out, nil
}

// NewWebFetchTool 创建 web_fetch 工具实例，用于抓取并提取指定 URL 的文本内容。
func NewWebFetchTool() (tool.InvokableTool, error) {
	impl := &webFetchToolImpl{
		client: &http.Client{
			Timeout: defaultWebTimeout,
		},
		maxBytes: defaultWebFetchMaxBytes,
	}
	return utils.InferTool("web_fetch", "Fetch content from a URL", impl.execute)
}

func indexIgnoreCaseZeroAlloc(s string, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(s) < len(substr) {
		return -1
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			c1 := s[i+j]
			c2 := substr[j]
			if c1 >= 'A' && c1 <= 'Z' {
				c1 += 'a' - 'A'
			}
			if c2 >= 'A' && c2 <= 'Z' {
				c2 += 'a' - 'A'
			}
			if c1 != c2 {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func htmlToText(input string) string {
	var builder strings.Builder
	builder.Grow(len(input))
	i := 0
	for i < len(input) {
		idx := strings.IndexByte(input[i:], '<')
		if idx == -1 {
			builder.WriteString(input[i:])
			break
		}
		builder.WriteString(input[i : i+idx])
		i += idx
		endIdx := strings.IndexByte(input[i:], '>')
		if endIdx == -1 {
			builder.WriteString(input[i:])
			break
		}
		tagContent := input[i : i+endIdx+1]
		// ⚡ Bolt Optimization: Manually stripping <script> and <style> tags using strings.Index
		// and strings.Builder avoids the high allocation and CPU cost of regexp.MustCompile
		// for hot paths like htmlToText.
		isScript := len(tagContent) >= 7 && strings.EqualFold(tagContent[1:7], "script") &&
			(len(tagContent) == 7 || tagContent[7] == ' ' || tagContent[7] == '>' || tagContent[7] == '\n' || tagContent[7] == '\t' || tagContent[7] == '\r')
		isStyle := len(tagContent) >= 6 && strings.EqualFold(tagContent[1:6], "style") &&
			(len(tagContent) == 6 || tagContent[6] == ' ' || tagContent[6] == '>' || tagContent[6] == '\n' || tagContent[6] == '\t' || tagContent[6] == '\r')

		if isScript {
			closingIdx := indexIgnoreCaseZeroAlloc(input[i+endIdx+1:], "</script>")
			if closingIdx != -1 {
				builder.WriteByte(' ')
				i += endIdx + 1 + closingIdx + 9
			} else {
				i += endIdx + 1
			}
		} else if isStyle {
			closingIdx := indexIgnoreCaseZeroAlloc(input[i+endIdx+1:], "</style>")
			if closingIdx != -1 {
				builder.WriteByte(' ')
				i += endIdx + 1 + closingIdx + 8
			} else {
				i += endIdx + 1
			}
		} else {
			builder.WriteByte(' ')
			i += endIdx + 1
		}
	}
	s := html.UnescapeString(builder.String())
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}
