package mdb_test

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mdb "github.com/carmel/mdbook-go"
)

func createSampleEPUB(t *testing.T, epubPath string) {
	t.Helper()
	f, err := os.Create(epubPath)
	if err != nil {
		t.Fatalf("create epub: %v", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	writeEntry := func(name, content string, method uint16) {
		t.Helper()
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatalf("create entry %s: %v", name, err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			t.Fatalf("write entry %s: %v", name, err)
		}
	}

	writeEntry("mimetype", "application/epub+zip", zip.Store)
	writeEntry("META-INF/container.xml", `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>`, zip.Deflate)

	writeEntry("OEBPS/content.opf", `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier>urn:isbn:9780000000001</dc:identifier>
    <dc:title>Sample EPUB Book</dc:title>
    <dc:creator>Alice Author</dc:creator>
    <dc:language>en</dc:language>
    <dc:description>&lt;p&gt;A sample EPUB for testing.&lt;/p&gt;</dc:description>
    <dc:date>2026-05-01T00:00:00Z</dc:date>
    <meta name="cover" content="cover-img"/>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="blank" href="blank.xhtml" media-type="application/xhtml+xml"/>
    <item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
    <item id="empty" href="empty.xhtml" media-type="application/xhtml+xml"/>
    <item id="cover-img" href="images/cover.jpg" media-type="image/jpeg"/>
    <item id="fig1" href="images/fig.png" media-type="image/png"/>
  </manifest>
  <spine>
    <itemref idref="nav"/>
    <itemref idref="blank"/>
    <itemref idref="ch1"/>
    <itemref idref="empty"/>
  </spine>
</package>`, zip.Deflate)

	writeEntry("OEBPS/nav.xhtml", `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
<body>
  <nav epub:type="toc">
    <ol>
      <li><a href="blank.xhtml">Blank Page</a></li>
      <li>
        <span>Part One</span>
        <ol>
          <li><a href="ch1.xhtml#sec1">Chapter One</a></li>
        </ol>
      </li>
    </ol>
  </nav>
</body>
</html>`, zip.Deflate)

	writeEntry("OEBPS/blank.xhtml", `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>Blank</title></head><body><p>&#160;</p></body></html>`, zip.Deflate)
	writeEntry("OEBPS/empty.xhtml", `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>Empty</title></head><body></body></html>`, zip.Deflate)
	writeEntry("OEBPS/ch1.xhtml", `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml">
<head><title>Chapter One</title></head>
<body>
  <h1 id="sec1">Chapter One</h1>
  <p>Hello <strong>MDB</strong> and <em>EPUB</em>!</p>
  <ul>
    <li>Item A</li>
    <li>Item B</li>
  </ul>
  <p><img src="images/fig.png" alt="Figure 1"/></p>
</body>
</html>`, zip.Deflate)

	writeEntry("OEBPS/images/cover.jpg", "fake-jpg", zip.Store)
	writeEntry("OEBPS/images/fig.png", "fake-png", zip.Store)

	if err := zw.Close(); err != nil {
		t.Fatalf("close epub zip: %v", err)
	}
}

func TestUnpackEPUB_AndPackToMDB(t *testing.T) {
	tmp := t.TempDir()
	epubPath := filepath.Join(tmp, "sample.epub")
	outDir := filepath.Join(tmp, "mdb_dir")
	mdbPath := filepath.Join(tmp, "sample.mdb")

	createSampleEPUB(t, epubPath)

	if err := mdb.UnpackEPUB(epubPath, outDir); err != nil {
		t.Fatalf("UnpackEPUB: %v", err)
	}

	manifestBytes, err := os.ReadFile(filepath.Join(outDir, "manifest.yaml"))
	if err != nil {
		t.Fatalf("read manifest.yaml: %v", err)
	}
	m, err := mdb.ParseManifest(manifestBytes)
	if err != nil {
		t.Fatalf("ParseManifest: %v\n%s", err, string(manifestBytes))
	}
	if m.Metadata.Title != "Sample EPUB Book" || m.Metadata.PublishedAt != "2026-05-01" {
		t.Fatalf("unexpected metadata: %+v", m.Metadata)
	}
	if m.Metadata.Cover != "assets/images/cover.jpg" {
		t.Fatalf("expected cover assets/images/cover.jpg, got %q", m.Metadata.Cover)
	}
	if len(m.Catalog) != 1 || m.Catalog[0].Title != "Part One" || len(m.Catalog[0].Catalog) != 1 {
		t.Fatalf("unexpected catalog: %+v", m.Catalog)
	}
	if m.Catalog[0].Catalog[0].Title != "Chapter One" || m.Catalog[0].Catalog[0].File != "chapters/0001.md" {
		t.Fatalf("unexpected chapter node: %+v", m.Catalog[0].Catalog[0])
	}

	chapterEntries, err := os.ReadDir(filepath.Join(outDir, "chapters"))
	if err != nil {
		t.Fatalf("readdir chapters: %v", err)
	}
	if len(chapterEntries) != 1 {
		t.Fatalf("expected only 1 non-blank chapter file, got %d", len(chapterEntries))
	}

	chBytes, err := os.ReadFile(filepath.Join(outDir, "chapters", "0001.md"))
	if err != nil {
		t.Fatalf("read chapter: %v", err)
	}
	chStr := string(chBytes)
	for _, want := range []string{"# Chapter One", "**MDB**", "*EPUB*", "- Item A", "![Figure 1](../assets/images/fig.png)"} {
		if !strings.Contains(chStr, want) {
			t.Fatalf("chapter markdown missing %q:\n%s", want, chStr)
		}
	}

	// Verify the unpacked directory can be packed into a valid .mdb archive and reopened.
	if err := mdb.Pack(os.DirFS(outDir), mdbPath, mdb.WithPackChecksums(true)); err != nil {
		t.Fatalf("Pack unpacked EPUB dir: %v", err)
	}
	book, err := mdb.Open(mdbPath, mdb.WithVerifyChecksums(true))
	if err != nil {
		t.Fatalf("Open packed MDB: %v", err)
	}
	book.Close()
}
