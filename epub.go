package mdb

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/carmel/mdbook-go/internal/epub"
	"github.com/carmel/mdbook-go/internal/pathutil"
)

var epubDateRegex = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})`)

// UnpackEPUB extracts an EPUB archive at source into an MDB-structured directory at destination
// containing manifest.yaml, chapters/*.md, and assets/*.
func UnpackEPUB(source string, destination string, opts ...UnpackOption) error {
	if source == "" {
		return fmt.Errorf("%w: source path must not be empty", ErrInvalidPath)
	}
	if destination == "" {
		return fmt.Errorf("%w: destination path must not be empty", ErrInvalidPath)
	}

	cfg := defaultUnpackOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	zr, err := zip.OpenReader(source)
	if err != nil {
		return fmt.Errorf("open epub %q: %w", source, err)
	}
	defer zr.Close()

	if cfg.Open.MaxEntries > 0 && len(zr.File) > cfg.Open.MaxEntries {
		return fmt.Errorf("%w: epub entry count %d exceeds limit %d", ErrUnsafeArchive, len(zr.File), cfg.Open.MaxEntries)
	}

	entries := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: symbolic link entry %q is not allowed", ErrUnsafeArchive, f.Name)
		}
		clean, isDir, err := pathutil.ValidateDirOrFileEntry(f.Name)
		if err != nil {
			return fmt.Errorf("%w: %w: %q: %v", ErrUnsafeArchive, ErrInvalidPath, f.Name, err)
		}
		if isDir {
			continue
		}
		if _, dup := entries[clean]; dup {
			return fmt.Errorf("%w: %w: %q", ErrUnsafeArchive, ErrDuplicateEntry, clean)
		}
		if cfg.Open.MaxFileSize > 0 && f.UncompressedSize64 > uint64(cfg.Open.MaxFileSize) {
			return fmt.Errorf("%w: entry %q declared size %d exceeds max file size %d",
				ErrUnsafeArchive, clean, f.UncompressedSize64, cfg.Open.MaxFileSize)
		}
		entries[clean] = f
	}

	var totalRead int64
	readEntry := func(entryPath string) ([]byte, error) {
		f, ok := entries[entryPath]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrFileNotFound, entryPath)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open epub entry %q: %w", entryPath, err)
		}
		defer rc.Close()

		var r io.Reader = rc
		if cfg.Open.MaxFileSize > 0 {
			r = io.LimitReader(rc, cfg.Open.MaxFileSize+1)
		}
		data, err := io.ReadAll(r)
		if err != nil {
			return nil, fmt.Errorf("read epub entry %q: %w", entryPath, err)
		}
		if cfg.Open.MaxFileSize > 0 && int64(len(data)) > cfg.Open.MaxFileSize {
			return nil, fmt.Errorf("%w: entry %q exceeds max file size %d", ErrUnsafeArchive, entryPath, cfg.Open.MaxFileSize)
		}
		totalRead += int64(len(data))
		if cfg.Open.MaxTotalSize > 0 && totalRead > cfg.Open.MaxTotalSize {
			return nil, fmt.Errorf("%w: total decompressed size %d exceeds limit %d", ErrUnsafeArchive, totalRead, cfg.Open.MaxTotalSize)
		}
		return data, nil
	}

	containerData, err := readEntry("META-INF/container.xml")
	if err != nil {
		return fmt.Errorf("read META-INF/container.xml: %w", err)
	}
	opfRawPath, err := epub.ParseContainer(containerData)
	if err != nil {
		return err
	}
	opfPath, err := pathutil.ValidateEntryPath(path.Clean(opfRawPath))
	if err != nil {
		return fmt.Errorf("%w: invalid OPF path %q: %v", ErrInvalidPath, opfRawPath, err)
	}
	opfDir := path.Dir(opfPath)

	opfData, err := readEntry(opfPath)
	if err != nil {
		return fmt.Errorf("read OPF %q: %w", opfPath, err)
	}
	pkg, err := epub.ParseOPF(opfData)
	if err != nil {
		return err
	}

	itemsByID := make(map[string]epub.ManifestItem, len(pkg.Manifest))
	itemPaths := make(map[string]string, len(pkg.Manifest))
	var navItemPath, ncxItemPath, coverItemID string

	for _, meta := range pkg.Metadata.Metas {
		if strings.EqualFold(meta.Name, "cover") && meta.Content != "" {
			coverItemID = meta.Content
		}
	}

	for _, item := range pkg.Manifest {
		resolved := epub.ResolveOPFHref(opfDir, item.Href)
		if resolved == "" {
			continue
		}
		clean, err := pathutil.ValidateEntryPath(resolved)
		if err != nil {
			continue
		}
		itemsByID[item.ID] = item
		itemPaths[item.ID] = clean

		if hasProperty(item.Properties, "nav") && navItemPath == "" {
			navItemPath = clean
		}
		if hasProperty(item.Properties, "cover-image") && coverItemID == "" {
			coverItemID = item.ID
		}
		if item.MediaType == "application/x-dtbncx+xml" && ncxItemPath == "" {
			ncxItemPath = clean
		}
	}
	if ncxItemPath == "" && pkg.Spine.TOC != "" {
		ncxItemPath = itemPaths[pkg.Spine.TOC]
	}

	// Map EPUB asset paths to MDB assets/... paths.
	assetMap := make(map[string]string)
	outFiles := make(map[string][]byte)

	for _, item := range pkg.Manifest {
		srcPath := itemPaths[item.ID]
		if srcPath == "" {
			continue
		}
		if !isAssetMediaType(item.MediaType) && item.ID != coverItemID {
			continue
		}
		if _, ok := entries[srcPath]; !ok {
			continue
		}
		data, err := readEntry(srcPath)
		if err != nil {
			return err
		}
		relToOPF := srcPath
		if opfDir != "." && strings.HasPrefix(srcPath, opfDir+"/") {
			relToOPF = strings.TrimPrefix(srcPath, opfDir+"/")
		}
		mdbAssetPath := "assets/" + relToOPF
		if strings.HasPrefix(relToOPF, "assets/") {
			mdbAssetPath = relToOPF
		}
		cleanAsset, err := pathutil.ValidateEntryPath(mdbAssetPath)
		if err != nil {
			cleanAsset = "assets/" + path.Base(srcPath)
		}
		assetMap[srcPath] = cleanAsset
		outFiles[cleanAsset] = data
	}

	// Convert spine XHTML items to Markdown chapters.
	chapterMap := make(map[string]string)
	chapterTitles := make(map[string]string)
	var spineOrder []string
	chapterIdx := 0

	for _, ref := range pkg.Spine.Itemrefs {
		item, ok := itemsByID[ref.IDRef]
		if !ok {
			continue
		}
		if item.MediaType != "" && !strings.Contains(strings.ToLower(item.MediaType), "html") {
			continue
		}
		srcPath := itemPaths[ref.IDRef]
		if srcPath == "" || srcPath == navItemPath {
			continue
		}
		if _, ok := entries[srcPath]; !ok {
			continue
		}
		if _, already := chapterMap[srcPath]; already {
			continue
		}

		rawHTML, err := readEntry(srcPath)
		if err != nil {
			return err
		}

		srcDir := path.Dir(srcPath)
		mdText, detectedTitle := epub.HTMLToMarkdown(rawHTML, func(imgSrc string) string {
			resolved := epub.ResolveOPFHref(srcDir, imgSrc)
			if mdbAsset, ok := assetMap[resolved]; ok {
				return "../" + mdbAsset
			}
			return ""
		})

		if isBlankMarkdown(mdText) {
			continue
		}

		chapterIdx++
		chPath := fmt.Sprintf("chapters/%04d.md", chapterIdx)
		if !utf8.ValidString(mdText) {
			mdText = strings.ToValidUTF8(mdText, "")
		}

		chapterMap[srcPath] = chPath
		if detectedTitle == "" {
			detectedTitle = fmt.Sprintf("Chapter %d", chapterIdx)
		}
		chapterTitles[srcPath] = detectedTitle
		spineOrder = append(spineOrder, srcPath)
		outFiles[chPath] = []byte(mdText)
	}

	if len(spineOrder) == 0 {
		return fmt.Errorf("%w: no readable content chapters found in EPUB spine", ErrInvalidManifest)
	}

	// Build catalog from EPUB 3 nav, EPUB 2 NCX, or fallback to spine order.
	var navPoints []epub.NavPoint
	if navItemPath != "" {
		if navData, err := readEntry(navItemPath); err == nil {
			navPoints, _ = epub.ParseNavXHTML(navData, path.Dir(navItemPath))
		}
	}
	if len(navPoints) == 0 && ncxItemPath != "" {
		if ncxData, err := readEntry(ncxItemPath); err == nil {
			navPoints, _ = epub.ParseNCX(ncxData, path.Dir(ncxItemPath))
		}
	}

	catalog := buildCatalogFromNav(navPoints, chapterMap)
	if len(catalog) == 0 {
		for _, srcPath := range spineOrder {
			catalog = append(catalog, CatalogNode{
				Title: chapterTitles[srcPath],
				File:  chapterMap[srcPath],
			})
		}
	} else {
		// Remove unreferenced spine chapters (e.g. inline HTML TOC or cover pages not in NCX/Nav)
		// and renumber referenced chapters contiguously starting from 0001.md.
		remap := make(map[string]string)
		newIdx := 0
		var renumber func([]CatalogNode)
		renumber = func(nodes []CatalogNode) {
			for i := range nodes {
				if nodes[i].File != "" {
					newPath, ok := remap[nodes[i].File]
					if !ok {
						newIdx++
						newPath = fmt.Sprintf("chapters/%04d.md", newIdx)
						remap[nodes[i].File] = newPath
					}
					nodes[i].File = newPath
				}
				if len(nodes[i].Catalog) > 0 {
					renumber(nodes[i].Catalog)
				}
			}
		}
		renumber(catalog)

		for oldPath := range outFiles {
			if strings.HasPrefix(oldPath, "chapters/") {
				if _, keep := remap[oldPath]; !keep {
					delete(outFiles, oldPath)
				}
			}
		}
		remappedData := make(map[string][]byte, len(remap))
		for oldPath, newPath := range remap {
			remappedData[newPath] = outFiles[oldPath]
			delete(outFiles, oldPath)
		}
		for newPath, data := range remappedData {
			outFiles[newPath] = data
		}
	}

	meta := buildMDBMetadata(pkg.Metadata, assetMap[itemPaths[coverItemID]])
	manifest := &Manifest{
		Version:  "1.0.0",
		Encoding: SupportedEncoding,
		Markdown: SupportedMarkdown,
		Metadata: meta,
		Catalog:  catalog,
	}

	manifestBytes, err := MarshalManifest(manifest)
	if err != nil {
		return err
	}
	outFiles[ManifestFileName] = manifestBytes

	// Write output directory safely.
	absDest, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve destination path: %w", err)
	}
	if err := os.MkdirAll(absDest, 0o755); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}
	destPrefix := absDest + string(filepath.Separator)

	for rel, data := range outFiles {
		clean, err := pathutil.ValidateEntryPath(rel)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPath, err)
		}
		target := filepath.Join(absDest, filepath.FromSlash(clean))
		if !strings.HasPrefix(target, destPrefix) {
			return fmt.Errorf("%w: %q escapes destination directory", ErrUnsafeArchive, clean)
		}
		if !cfg.Overwrite {
			if _, err := os.Lstat(target); err == nil {
				return fmt.Errorf("destination file %q already exists", target)
			}
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create directory for %q: %w", target, err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write %q: %w", target, err)
		}
	}

	return nil
}

func buildCatalogFromNav(points []epub.NavPoint, chapterMap map[string]string) []CatalogNode {
	var out []CatalogNode
	for _, pt := range points {
		node := CatalogNode{
			Title: strings.TrimSpace(pt.Title),
		}
		if node.Title == "" {
			node.Title = "Untitled"
		}
		if chFile, ok := chapterMap[pt.Href]; ok {
			node.File = chFile
		}
		if len(pt.Children) > 0 {
			node.Catalog = buildCatalogFromNav(pt.Children, chapterMap)
		}
		if node.File == "" && len(node.Catalog) == 0 {
			continue
		}
		out = append(out, node)
	}
	return out
}

func buildMDBMetadata(m epub.Metadata, coverPath string) Metadata {
	title := firstNonEmpty(m.Titles)
	if title == "" {
		title = "Untitled"
	}

	summary := epub.StripHTML(firstNonEmpty(m.Description))
	if summary == "" {
		summary = title
	}

	var publishedAt string
	if d := firstNonEmpty(m.Dates); d != "" {
		if match := epubDateRegex.FindStringSubmatch(d); len(match) == 2 {
			publishedAt = match[1]
		}
	}

	var authors []string
	for _, a := range m.Creators {
		if s := strings.TrimSpace(a); s != "" {
			authors = append(authors, s)
		}
	}

	var tags []string
	for _, t := range m.Subjects {
		if s := strings.TrimSpace(t); s != "" {
			tags = append(tags, s)
		}
	}

	return Metadata{
		ID:          firstNonEmpty(m.Identifiers),
		Title:       title,
		Author:      authors,
		Publisher:   firstNonEmpty(m.Publishers),
		Language:    firstNonEmpty(m.Languages),
		Tags:        tags,
		Cover:       coverPath,
		Summary:     summary,
		PublishedAt: publishedAt,
		Rights:      firstNonEmpty(m.Rights),
	}
}

func firstNonEmpty(vals []string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func hasProperty(props, target string) bool {
	for _, p := range strings.Fields(props) {
		if p == target {
			return true
		}
	}
	return false
}

func isBlankMarkdown(s string) bool {
	cleaned := strings.Trim(s, " \t\r\n\u00a0\u200b\ufeff")
	return strings.TrimSpace(cleaned) == ""
}

func isAssetMediaType(mt string) bool {
	mt = strings.ToLower(strings.TrimSpace(mt))
	return strings.HasPrefix(mt, "image/") ||
		strings.HasPrefix(mt, "font/") ||
		strings.HasPrefix(mt, "audio/") ||
		strings.HasPrefix(mt, "video/") ||
		strings.HasPrefix(mt, "application/font") ||
		mt == "application/vnd.ms-opentype"
}
