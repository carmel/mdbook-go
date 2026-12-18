package epub

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"
)

// Container represents META-INF/container.xml.
type Container struct {
	Rootfiles []Rootfile `xml:"rootfiles>rootfile"`
}

// Rootfile points to the OPF package document.
type Rootfile struct {
	FullPath  string `xml:"full-path,attr"`
	MediaType string `xml:"media-type,attr"`
}

// Package represents the OPF package document.
type Package struct {
	Metadata Metadata       `xml:"metadata"`
	Manifest []ManifestItem `xml:"manifest>item"`
	Spine    Spine          `xml:"spine"`
}

// Metadata represents OPF metadata elements.
type Metadata struct {
	Titles      []string  `xml:"title"`
	Creators    []string  `xml:"creator"`
	Languages   []string  `xml:"language"`
	Identifiers []string  `xml:"identifier"`
	Description []string  `xml:"description"`
	Publishers  []string  `xml:"publisher"`
	Dates       []string  `xml:"date"`
	Rights      []string  `xml:"rights"`
	Subjects    []string  `xml:"subject"`
	Metas       []MetaTag `xml:"meta"`
}

// MetaTag represents an OPF <meta> element.
type MetaTag struct {
	Name    string `xml:"name,attr"`
	Content string `xml:"content,attr"`
}

// ManifestItem represents an OPF <manifest><item> element.
type ManifestItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

// Spine represents an OPF <spine> element.
type Spine struct {
	TOC      string    `xml:"toc,attr"`
	Itemrefs []Itemref `xml:"itemref"`
}

// Itemref represents an OPF <spine><itemref> element.
type Itemref struct {
	IDRef  string `xml:"idref,attr"`
	Linear string `xml:"linear,attr"`
}

// NavPoint represents a hierarchical TOC entry from NCX or EPUB 3 Nav.
type NavPoint struct {
	Title    string
	Href     string
	Children []NavPoint
}

// ParseContainer parses META-INF/container.xml and returns the first rootfile path.
func ParseContainer(data []byte) (string, error) {
	var c Container
	if err := xml.Unmarshal(data, &c); err != nil {
		return "", fmt.Errorf("parse container.xml: %w", err)
	}
	for _, rf := range c.Rootfiles {
		if strings.TrimSpace(rf.FullPath) != "" {
			return strings.TrimSpace(rf.FullPath), nil
		}
	}
	return "", fmt.Errorf("no rootfile found in container.xml")
}

// ParseOPF parses an OPF package XML document.
func ParseOPF(data []byte) (*Package, error) {
	var pkg Package
	if err := xml.Unmarshal(data, &pkg); err != nil {
		return nil, fmt.Errorf("parse OPF: %w", err)
	}
	return &pkg, nil
}

// ResolveOPFHref resolves an href relative to opfDir (which may be ".").
// It strips URL fragments/queries and decodes percent-encoding.
func ResolveOPFHref(baseDir, href string) string {
	raw := href
	if idx := strings.IndexByte(raw, '#'); idx >= 0 {
		raw = raw[:idx]
	}
	if idx := strings.IndexByte(raw, '?'); idx >= 0 {
		raw = raw[:idx]
	}
	if unescaped, err := url.PathUnescape(raw); err == nil {
		raw = unescaped
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if baseDir == "" || baseDir == "." {
		return path.Clean(raw)
	}
	return path.Clean(baseDir + "/" + raw)
}

type ncxDoc struct {
	NavMap []ncxNavPoint `xml:"navMap>navPoint"`
}

type ncxNavPoint struct {
	Label    string        `xml:"navLabel>text"`
	Content  ncxContent    `xml:"content"`
	Children []ncxNavPoint `xml:"navPoint"`
}

type ncxContent struct {
	Src string `xml:"src,attr"`
}

// ParseNCX parses an EPUB 2 toc.ncx document into a slice of NavPoint.
func ParseNCX(data []byte, ncxDir string) ([]NavPoint, error) {
	var doc ncxDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse NCX: %w", err)
	}
	return convertNCXPoints(doc.NavMap, ncxDir), nil
}

func convertNCXPoints(pts []ncxNavPoint, ncxDir string) []NavPoint {
	out := make([]NavPoint, 0, len(pts))
	for _, pt := range pts {
		np := NavPoint{
			Title:    strings.TrimSpace(pt.Label),
			Href:     ResolveOPFHref(ncxDir, pt.Content.Src),
			Children: convertNCXPoints(pt.Children, ncxDir),
		}
		if np.Title == "" {
			np.Title = "Untitled"
		}
		out = append(out, np)
	}
	return out
}

// ParseNavXHTML parses an EPUB 3 navigation document (<nav epub:type="toc"> or first <nav>).
func ParseNavXHTML(data []byte, navDir string) ([]NavPoint, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse nav xhtml: %w", err)
	}

	var tocNav *html.Node
	var firstNav *html.Node
	var findNav func(*html.Node)
	findNav = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "nav" {
			if firstNav == nil {
				firstNav = n
			}
			for _, a := range n.Attr {
				if (a.Key == "epub:type" || a.Key == "type" || a.Key == "role") && strings.Contains(a.Val, "toc") {
					tocNav = n
					return
				}
			}
		}
		for c := n.FirstChild; c != nil && tocNav == nil; c = c.NextSibling {
			findNav(c)
		}
	}
	findNav(doc)

	target := tocNav
	if target == nil {
		target = firstNav
	}
	if target == nil {
		return nil, nil
	}

	ol := findDirectOrDescendant(target, "ol")
	if ol == nil {
		return nil, nil
	}
	return parseNavOL(ol, navDir), nil
}

func findDirectOrDescendant(n *html.Node, tag string) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == tag {
			return c
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findDirectOrDescendant(c, tag); found != nil {
			return found
		}
	}
	return nil
}

func parseNavOL(ol *html.Node, navDir string) []NavPoint {
	var out []NavPoint
	for li := ol.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.Data != "li" {
			continue
		}
		var title, href string
		var childOL *html.Node
		for c := li.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.Data {
			case "a":
				title = strings.TrimSpace(collectText(c))
				href = ResolveOPFHref(navDir, getAttr(c, "href"))
			case "span":
				if title == "" {
					title = strings.TrimSpace(collectText(c))
				}
			case "ol":
				childOL = c
			}
		}
		var children []NavPoint
		if childOL != nil {
			children = parseNavOL(childOL, navDir)
		}
		if title == "" && len(children) == 0 && href == "" {
			continue
		}
		if title == "" {
			title = "Untitled"
		}
		out = append(out, NavPoint{
			Title:    title,
			Href:     href,
			Children: children,
		})
	}
	return out
}
