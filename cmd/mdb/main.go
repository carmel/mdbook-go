package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	mdb "github.com/carmel/mdbook-go"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	cmd := args[0]
	rest := args[1:]

	var err error
	switch cmd {
	case "info":
		err = cmdInfo(rest, stdout, stderr)
	case "validate":
		err = cmdValidate(rest, stdout, stderr)
	case "unpack":
		err = cmdUnpack(rest, stdout, stderr)
	case "unpack_epub":
		err = cmdUnpackEPUB(rest, stdout, stderr)
	case "pack":
		err = cmdPack(rest, stdout, stderr)
	case "toc":
		err = cmdToc(rest, stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		printUsage(stderr)
		return 2
	}

	if err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `mdb - Markdown Book (MDB) CLI tool

Usage:
  mdb <command> [options] <arguments>

Commands:
  info      <file.mdb>               View book metadata and structure summary
  validate  <file.mdb>               Validate an MDB archive
  unpack      <file.mdb> [dest]        Unpack an MDB archive to a directory
  unpack_epub <file.epub> [dest]       Unpack an EPUB archive into an MDB directory
  pack        <dir> [output.mdb]       Create an MDB archive from a directory
  toc       <file.mdb>               View chapter table of contents
  help                               Show this help message
`)
}

func cmdInfo(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: mdb info <file.mdb>")
	}

	book, err := mdb.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer book.Close()

	m := book.Manifest
	meta := m.Metadata

	fmt.Fprintf(stdout, "Title:      %s\n", meta.Title)
	if meta.ID != "" {
		fmt.Fprintf(stdout, "ID:         %s\n", meta.ID)
	}
	if len(meta.Author) > 0 {
		fmt.Fprintf(stdout, "Author:     %s\n", strings.Join(meta.Author, ", "))
	}
	if len(meta.Translator) > 0 {
		fmt.Fprintf(stdout, "Translator: %s\n", strings.Join(meta.Translator, ", "))
	}
	if len(meta.Editor) > 0 {
		fmt.Fprintf(stdout, "Editor:     %s\n", strings.Join(meta.Editor, ", "))
	}
	if meta.Publisher != "" {
		fmt.Fprintf(stdout, "Publisher:  %s\n", meta.Publisher)
	}
	if meta.Language != "" {
		fmt.Fprintf(stdout, "Language:   %s\n", meta.Language)
	}
	if meta.Category != "" {
		fmt.Fprintf(stdout, "Category:   %s\n", meta.Category)
	}
	if len(meta.Tags) > 0 {
		fmt.Fprintf(stdout, "Tags:       %s\n", strings.Join(meta.Tags, ", "))
	}
	if meta.Cover != "" {
		fmt.Fprintf(stdout, "Cover:      %s\n", meta.Cover)
	}
	if meta.PublishedAt != "" {
		fmt.Fprintf(stdout, "Published:  %s\n", meta.PublishedAt)
	}
	if meta.UpdatedAt != "" {
		fmt.Fprintf(stdout, "Updated:    %s\n", meta.UpdatedAt)
	}
	if meta.License != "" {
		fmt.Fprintf(stdout, "License:    %s\n", meta.License)
	}
	if meta.Rights != "" {
		fmt.Fprintf(stdout, "Rights:     %s\n", meta.Rights)
	}
	fmt.Fprintf(stdout, "Format:     MDB %s (%s, %s)\n", m.Version, m.Encoding, m.Markdown)
	fmt.Fprintf(stdout, "Sections:   frontmatter=%d, catalog=%d, backmatter=%d\n",
		countNodes(m.Frontmatter), countNodes(m.Catalog), countNodes(m.Backmatter))
	fmt.Fprintf(stdout, "Summary:    %s\n", strings.TrimSpace(meta.Summary))
	return nil
}

func countNodes(nodes []mdb.CatalogNode) int {
	total := 0
	_ = mdb.WalkCatalog(nodes, func(_ *mdb.CatalogNode, _ int) error {
		total++
		return nil
	})
	return total
}

func cmdValidate(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	strict := fs.Bool("strict", false, "reject unknown manifest fields")
	checksums := fs.Bool("checksums", true, "verify checksums.sha256 if present")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: mdb validate [--strict] [--checksums=true] <file.mdb>")
	}

	path := fs.Arg(0)
	book, err := mdb.Open(
		path,
		mdb.WithStrictUnknownFields(*strict),
		mdb.WithVerifyChecksums(*checksums),
	)
	if err != nil {
		return err
	}
	defer book.Close()

	// Verify all referenced Markdown content files are readable and valid UTF-8.
	contentFiles := 0
	if err := book.WalkBookContent(func(_ *mdb.CatalogNode, _ []byte, _ int) error {
		contentFiles++
		return nil
	}); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Valid MDB %s archive: %s (%d content files verified)\n",
		book.Manifest.Version, path, contentFiles)
	return nil
}

func cmdUnpack(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("unpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outFlag := fs.String("o", "", "destination directory")
	overwrite := fs.Bool("overwrite", false, "overwrite existing files")
	noVerify := fs.Bool("no-verify", false, "skip checksums.sha256 verification")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return fmt.Errorf("usage: mdb unpack [-o dest] [--overwrite] [--no-verify] <file.mdb> [dest]")
	}

	src := fs.Arg(0)
	dest := *outFlag
	if fs.NArg() == 2 {
		if dest != "" {
			return fmt.Errorf("cannot specify both -o and positional destination")
		}
		dest = fs.Arg(1)
	}
	if dest == "" {
		base := filepath.Base(src)
		if strings.EqualFold(filepath.Ext(base), ".mdb") {
			dest = strings.TrimSuffix(base, filepath.Ext(base))
		} else {
			dest = base + "_unpacked"
		}
	}

	opts := []mdb.UnpackOption{
		mdb.WithUnpackOverwrite(*overwrite),
		mdb.WithUnpackVerifyChecksums(!*noVerify),
	}
	if err := mdb.Unpack(src, dest, opts...); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Unpacked %s -> %s\n", src, dest)
	return nil
}

func cmdUnpackEPUB(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("unpack_epub", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outFlag := fs.String("o", "", "destination directory")
	overwrite := fs.Bool("overwrite", false, "overwrite existing files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return fmt.Errorf("usage: mdb unpack_epub [-o dest] [--overwrite] <file.epub> [dest]")
	}

	src := fs.Arg(0)
	dest := *outFlag
	if fs.NArg() == 2 {
		if dest != "" {
			return fmt.Errorf("cannot specify both -o and positional destination")
		}
		dest = fs.Arg(1)
	}
	if dest == "" {
		base := filepath.Base(src)
		if strings.EqualFold(filepath.Ext(base), ".epub") {
			dest = strings.TrimSuffix(base, filepath.Ext(base))
		} else {
			dest = base + "_unpacked"
		}
	}

	if err := mdb.UnpackEPUB(src, dest, mdb.WithUnpackOverwrite(*overwrite)); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Unpacked EPUB %s -> %s\n", src, dest)
	return nil
}

func cmdPack(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outFlag := fs.String("o", "", "output .mdb file path")
	compression := fs.String("compression", "zstd", "compression method (zstd or stored)")
	checksums := fs.Bool("checksums", true, "include checksums.sha256")
	strict := fs.Bool("strict", false, "reject unknown manifest fields")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 1 || fs.NArg() > 2 {
		return fmt.Errorf("usage: mdb pack [-o output.mdb] [--compression zstd|stored] [--checksums=true] [--strict] <dir> [output.mdb]")
	}

	srcDir := fs.Arg(0)
	info, err := os.Stat(srcDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", srcDir)
	}

	dest := *outFlag
	if fs.NArg() == 2 {
		if dest != "" {
			return fmt.Errorf("cannot specify both -o and positional output")
		}
		dest = fs.Arg(1)
	}
	if dest == "" {
		cleaned := filepath.Clean(srcDir)
		base := filepath.Base(cleaned)
		if base == "." || base == string(filepath.Separator) {
			base = "book"
		}
		dest = base + ".mdb"
	}

	var compMethod mdb.CompressionMethod
	switch strings.ToLower(*compression) {
	case "zstd", "zstandard":
		compMethod = mdb.CompressionZstd
	case "stored", "store":
		compMethod = mdb.CompressionStored
	default:
		return fmt.Errorf("unsupported compression %q (expected zstd or stored)", *compression)
	}

	opts := []mdb.PackOption{
		mdb.WithPackCompression(mdb.CompressionOptions{Method: compMethod}),
		mdb.WithPackChecksums(*checksums),
		mdb.WithPackValidation(mdb.ValidationOptions{
			StrictUnknownFields: *strict,
			MaxCatalogDepth:     mdb.DefaultMaxCatalogDepth,
			MaxCatalogNodes:     mdb.DefaultMaxCatalogNodes,
		}),
	}

	if err := mdb.Pack(os.DirFS(srcDir), dest, opts...); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Packed %s -> %s\n", srcDir, dest)
	return nil
}

func cmdToc(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("toc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: mdb toc <file.mdb>")
	}

	book, err := mdb.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer book.Close()

	printSection := func(label string, nodes []mdb.CatalogNode) {
		if len(nodes) == 0 {
			return
		}
		fmt.Fprintf(stdout, "%s:\n", label)
		_ = mdb.WalkCatalog(nodes, func(node *mdb.CatalogNode, depth int) error {
			indent := strings.Repeat("  ", depth+1)
			if node.File != "" {
				fmt.Fprintf(stdout, "%s- %s (%s)\n", indent, node.Title, node.File)
			} else {
				fmt.Fprintf(stdout, "%s- %s\n", indent, node.Title)
			}
			return nil
		})
	}

	printSection("Front Matter", book.Manifest.Frontmatter)
	printSection("Catalog", book.Manifest.Catalog)
	printSection("Back Matter", book.Manifest.Backmatter)
	return nil
}
