package epub

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// AssetResolver maps an img src attribute (relative to the HTML document) to a target Markdown path.
type AssetResolver func(src string) string

// HTMLToMarkdown converts an XHTML/HTML document to clean GitHub Flavored Markdown.
// It also returns the first heading or <title> text found, if any.
func HTMLToMarkdown(data []byte, resolveAsset AssetResolver) (markdown string, title string) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return strings.TrimSpace(string(data)), ""
	}

	var docTitle string
	var firstHeading string

	var findTitle func(*html.Node)
	findTitle = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "title":
				if docTitle == "" {
					docTitle = strings.TrimSpace(collectText(n))
				}
			case "h1", "h2":
				if firstHeading == "" {
					firstHeading = strings.TrimSpace(collectText(n))
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findTitle(c)
		}
	}
	findTitle(doc)

	body := findElement(doc, "body")
	if body == nil {
		body = doc
	}

	conv := &mdConverter{
		resolveAsset: resolveAsset,
	}
	conv.renderChildren(body)

	out := normalizeBlankLines(conv.buf.String())
	if firstHeading != "" {
		return out, firstHeading
	}
	return out, docTitle
}

// StripHTML extracts plain text from an HTML snippet (e.g., dc:description).
func StripHTML(s string) string {
	if !strings.ContainsRune(s, '<') {
		return strings.TrimSpace(s)
	}
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(strings.Join(strings.Fields(collectText(doc)), " "))
}

type mdConverter struct {
	buf          strings.Builder
	resolveAsset AssetResolver
	listDepth    int
	inPre        bool
}

func (c *mdConverter) renderChildren(n *html.Node) {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		c.renderNode(child)
	}
}

func (c *mdConverter) renderNode(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		text := n.Data
		if c.inPre {
			c.buf.WriteString(text)
			return
		}
		// Collapse internal whitespace like HTML does.
		collapsed := collapseWhitespace(text)
		if collapsed == "" {
			return
		}
		c.buf.WriteString(collapsed)
		return

	case html.ElementNode:
		switch n.Data {
		case "head", "script", "style", "noscript", "svg":
			return

		case "h1", "h2", "h3", "h4", "h5", "h6":
			level := int(n.Data[1] - '0')
			c.ensureBlankLine()
			c.buf.WriteString(strings.Repeat("#", level))
			c.buf.WriteByte(' ')
			c.renderChildren(n)
			c.ensureBlankLine()

		case "p", "div", "section", "article", "header", "footer":
			if n.Data == "p" {
				c.ensureBlankLine()
				c.renderChildren(n)
				c.ensureBlankLine()
			} else {
				c.renderChildren(n)
			}

		case "br":
			c.buf.WriteString("  \n")

		case "hr":
			c.ensureBlankLine()
			c.buf.WriteString("---\n\n")

		case "strong", "b":
			inner := c.renderToString(n)
			if strings.TrimSpace(inner) != "" {
				c.buf.WriteString("**")
				c.buf.WriteString(strings.TrimSpace(inner))
				c.buf.WriteString("**")
			}

		case "em", "i":
			inner := c.renderToString(n)
			if strings.TrimSpace(inner) != "" {
				c.buf.WriteString("*")
				c.buf.WriteString(strings.TrimSpace(inner))
				c.buf.WriteString("*")
			}

		case "del", "s", "strike":
			inner := c.renderToString(n)
			if strings.TrimSpace(inner) != "" {
				c.buf.WriteString("~~")
				c.buf.WriteString(strings.TrimSpace(inner))
				c.buf.WriteString("~~")
			}

		case "code":
			if c.inPre {
				c.renderChildren(n)
				return
			}
			text := collectText(n)
			if text != "" {
				c.buf.WriteByte('`')
				c.buf.WriteString(text)
				c.buf.WriteByte('`')
			}

		case "pre":
			c.ensureBlankLine()
			c.inPre = true
			code := strings.Trim(collectText(n), "\r\n")
			c.inPre = false
			c.buf.WriteString("```\n")
			c.buf.WriteString(code)
			c.buf.WriteString("\n```\n\n")

		case "blockquote":
			c.ensureBlankLine()
			inner := strings.TrimSpace(c.renderToString(n))
			for _, line := range strings.Split(inner, "\n") {
				c.buf.WriteString("> ")
				c.buf.WriteString(line)
				c.buf.WriteByte('\n')
			}
			c.buf.WriteByte('\n')

		case "ul":
			if c.listDepth == 0 {
				c.ensureBlankLine()
			}
			c.listDepth++
			for li := n.FirstChild; li != nil; li = li.NextSibling {
				if li.Type == html.ElementNode && li.Data == "li" {
					c.renderListItem(li, "- ")
				}
			}
			c.listDepth--
			if c.listDepth == 0 {
				c.buf.WriteByte('\n')
			}

		case "ol":
			if c.listDepth == 0 {
				c.ensureBlankLine()
			}
			c.listDepth++
			idx := 1
			for li := n.FirstChild; li != nil; li = li.NextSibling {
				if li.Type == html.ElementNode && li.Data == "li" {
					c.renderListItem(li, fmtInt(idx)+". ")
					idx++
				}
			}
			c.listDepth--
			if c.listDepth == 0 {
				c.buf.WriteByte('\n')
			}

		case "a":
			href := getAttr(n, "href")
			text := strings.TrimSpace(c.renderToString(n))
			if text == "" {
				text = href
			}
			if href == "" || isDangerousURL(href) {
				c.buf.WriteString(text)
			} else {
				c.buf.WriteString("[")
				c.buf.WriteString(text)
				c.buf.WriteString("](")
				c.buf.WriteString(href)
				c.buf.WriteString(")")
			}

		case "img":
			src := getAttr(n, "src")
			alt := getAttr(n, "alt")
			if src == "" || isDangerousURL(src) {
				return
			}
			if c.resolveAsset != nil {
				if mapped := c.resolveAsset(src); mapped != "" {
					src = mapped
				}
			}
			c.buf.WriteString("![")
			c.buf.WriteString(alt)
			c.buf.WriteString("](")
			c.buf.WriteString(src)
			c.buf.WriteString(")")

		case "table":
			c.ensureBlankLine()
			c.renderTable(n)
			c.buf.WriteByte('\n')

		default:
			c.renderChildren(n)
		}
	}
}

func (c *mdConverter) renderListItem(li *html.Node, prefix string) {
	indent := strings.Repeat("  ", c.listDepth-1)
	c.buf.WriteString(indent)
	c.buf.WriteString(prefix)

	for child := li.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && (child.Data == "ul" || child.Data == "ol") {
			c.buf.WriteByte('\n')
			c.renderNode(child)
		} else {
			c.renderNode(child)
		}
	}
	if !strings.HasSuffix(c.buf.String(), "\n") {
		c.buf.WriteByte('\n')
	}
}

func (c *mdConverter) renderTable(table *html.Node) {
	var rows [][]string
	var walkRows func(*html.Node)
	walkRows = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			var cells []string
			for cell := n.FirstChild; cell != nil; cell = cell.NextSibling {
				if cell.Type == html.ElementNode && (cell.Data == "th" || cell.Data == "td") {
					txt := strings.TrimSpace(c.renderToString(cell))
					txt = strings.ReplaceAll(txt, "\n", " ")
					txt = strings.ReplaceAll(txt, "|", "\\|")
					cells = append(cells, txt)
				}
			}
			if len(cells) > 0 {
				rows = append(rows, cells)
			}
			return
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walkRows(ch)
		}
	}
	walkRows(table)

	if len(rows) == 0 {
		return
	}
	cols := len(rows[0])
	for i, row := range rows {
		c.buf.WriteByte('|')
		for j := 0; j < cols; j++ {
			val := ""
			if j < len(row) {
				val = row[j]
			}
			c.buf.WriteString(" ")
			c.buf.WriteString(val)
			c.buf.WriteString(" |")
		}
		c.buf.WriteByte('\n')
		if i == 0 {
			c.buf.WriteByte('|')
			for j := 0; j < cols; j++ {
				c.buf.WriteString(" --- |")
			}
			c.buf.WriteByte('\n')
		}
	}
}

func (c *mdConverter) renderToString(n *html.Node) string {
	sub := &mdConverter{
		resolveAsset: c.resolveAsset,
		listDepth:    c.listDepth,
		inPre:        c.inPre,
	}
	sub.renderChildren(n)
	return sub.buf.String()
}

func (c *mdConverter) ensureBlankLine() {
	s := c.buf.String()
	if s == "" || strings.HasSuffix(s, "\n\n") {
		return
	}
	if strings.HasSuffix(s, "\n") {
		c.buf.WriteByte('\n')
	} else {
		c.buf.WriteString("\n\n")
	}
}

func findElement(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findElement(c, tag); found != nil {
			return found
		}
	}
	return nil
}

func collectText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(collectText(c))
	}
	return b.String()
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func collapseWhitespace(s string) string {
	var b strings.Builder
	inSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
		} else {
			b.WriteRune(r)
			inSpace = false
		}
	}
	return b.String()
}

func normalizeBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	blankCount := 0
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "" {
			blankCount++
			if blankCount <= 1 {
				out = append(out, "")
			}
		} else {
			blankCount = 0
			out = append(out, trimmed)
		}
	}
	res := strings.TrimSpace(strings.Join(out, "\n"))
	if res == "" {
		return ""
	}
	return res + "\n"
}

func isDangerousURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return true
	}
	switch strings.ToLower(u.Scheme) {
	case "javascript", "vbscript", "data":
		return true
	default:
		return false
	}
}

func fmtInt(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
