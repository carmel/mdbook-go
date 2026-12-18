package mdb_test

import (
	"errors"
	"reflect"
	"testing"
	"testing/fstest"

	mdb "github.com/carmel/mdbook-go"
)

func TestCatalogTraversalOrder(t *testing.T) {
	manifest := &mdb.Manifest{
		Version:  "1.0.0",
		Encoding: "UTF-8",
		Markdown: "GFM",
		Metadata: mdb.Metadata{
			Title:   "Traversal Book",
			Summary: "Testing reading order",
		},
		Frontmatter: []mdb.CatalogNode{
			{Title: "Reader Note", File: "frontmatter/note.md"},
		},
		Catalog: []mdb.CatalogNode{
			{
				Title: "Part One",
				File:  "chapters/part1.md",
				Catalog: []mdb.CatalogNode{
					{Title: "Chapter 1", File: "chapters/01.md"},
					{Title: "Chapter 2", File: "chapters/02.md"},
				},
			},
			{
				Title: "Part Two (Container Only)",
				Catalog: []mdb.CatalogNode{
					{Title: "Chapter 3", File: "chapters/03.md"},
				},
			},
		},
		Backmatter: []mdb.CatalogNode{
			{Title: "Afterword", File: "backmatter/afterword.md"},
		},
	}

	fsys := fstest.MapFS{
		"frontmatter/note.md":     {Data: []byte("note")},
		"chapters/part1.md":       {Data: []byte("part1")},
		"chapters/01.md":          {Data: []byte("ch1")},
		"chapters/02.md":          {Data: []byte("ch2")},
		"chapters/03.md":          {Data: []byte("ch3")},
		"backmatter/afterword.md": {Data: []byte("afterword")},
	}

	// 1. WalkCatalog (Main Content only, includes container-only node)
	var catalogTitles []string
	var catalogDepths []int
	err := mdb.WalkCatalog(manifest.Catalog, func(node *mdb.CatalogNode, depth int) error {
		catalogTitles = append(catalogTitles, node.Title)
		catalogDepths = append(catalogDepths, depth)
		return nil
	})
	if err != nil {
		t.Fatalf("WalkCatalog error: %v", err)
	}
	wantTitles := []string{"Part One", "Chapter 1", "Chapter 2", "Part Two (Container Only)", "Chapter 3"}
	wantDepths := []int{0, 1, 1, 0, 1}
	if !reflect.DeepEqual(catalogTitles, wantTitles) || !reflect.DeepEqual(catalogDepths, wantDepths) {
		t.Fatalf("WalkCatalog got titles=%v depths=%v, want titles=%v depths=%v", catalogTitles, catalogDepths, wantTitles, wantDepths)
	}

	// 2. WalkBookContent (Frontmatter -> Catalog -> Backmatter, skipping container-only node)
	var contents []string
	err = mdb.WalkBookContent(fsys, manifest, func(node *mdb.CatalogNode, content []byte, depth int) error {
		contents = append(contents, node.Title+":"+string(content))
		return nil
	})
	if err != nil {
		t.Fatalf("WalkBookContent error: %v", err)
	}
	wantContents := []string{
		"Reader Note:note",
		"Part One:part1",
		"Chapter 1:ch1",
		"Chapter 2:ch2",
		"Chapter 3:ch3",
		"Afterword:afterword",
	}
	if !reflect.DeepEqual(contents, wantContents) {
		t.Fatalf("WalkBookContent got %v, want %v", contents, wantContents)
	}

	// 3. WalkBookContentWithSection
	var sections []mdb.ContentSection
	err = mdb.WalkBookContentWithSection(fsys, manifest, func(sec mdb.ContentSection, _ *mdb.CatalogNode, _ []byte, _ int) error {
		sections = append(sections, sec)
		return nil
	})
	if err != nil {
		t.Fatalf("WalkBookContentWithSection error: %v", err)
	}
	wantSections := []mdb.ContentSection{
		mdb.SectionFrontmatter,
		mdb.SectionCatalog,
		mdb.SectionCatalog,
		mdb.SectionCatalog,
		mdb.SectionCatalog,
		mdb.SectionBackmatter,
	}
	if !reflect.DeepEqual(sections, wantSections) {
		t.Fatalf("WalkBookContentWithSection got %v, want %v", sections, wantSections)
	}
}

func TestWalkContent_InvalidUTF8(t *testing.T) {
	nodes := []mdb.CatalogNode{{Title: "Bad", File: "bad.md"}}
	fsys := fstest.MapFS{
		"bad.md": {Data: []byte{0xff, 0xfe, 0xfd}},
	}
	err := mdb.WalkContent(fsys, nodes, func(_ *mdb.CatalogNode, _ []byte, _ int) error {
		return nil
	})
	if !errors.Is(err, mdb.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for invalid UTF-8 content, got: %v", err)
	}
}
