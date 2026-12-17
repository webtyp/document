// Package conformance proves that any document.Engine obeys the webtyp.com/document contract.
package conformance

import (
	"strings"
	"testing"

	"webtyp.com/document"
)

// Factory constructs a fresh Engine under test and declares the requirements and format it supports.
type Factory struct {
	New      func(t *testing.T) document.Engine
	Supports []document.Requirement
	Format   document.Format
}

// Run executes the document.Engine conformance suite against the engine built by f.
func Run(t *testing.T, f Factory) {
	t.Helper()
	if f.New == nil {
		t.Fatal("conformance.Factory.New is nil")
	}
	if len(f.Supports) == 0 {
		t.Fatal("conformance.Factory.Supports must declare at least one requirement")
	}

	t.Run("supports declared requirements and rejects zero values", func(t *testing.T) {
		e := f.New(t)
		for _, req := range f.Supports {
			if !e.Supports(req.Keeps, req.Paper) {
				t.Fatalf("engine claims %+v but Supports returned false", req)
			}
		}
		if e.Supports("", document.Letter) {
			t.Fatal("engine must reject empty Retention")
		}
		if e.Supports(document.PrintOnly, "") {
			t.Fatal("engine must reject empty Paper")
		}
		if e.Supports("unknown", document.Letter) {
			t.Fatal("engine must reject unknown Retention")
		}
		if e.Supports(document.PrintOnly, "unknown") {
			t.Fatal("engine must reject unknown Paper")
		}
	})

	t.Run("renders structured document with expected format", func(t *testing.T) {
		e := f.New(t)
		req := f.Supports[0]
		doc := &document.Doc{
			Keeps:        string(req.Keeps),
			Paper:        string(req.Paper),
			HeaderLeft:   "Clinic",
			HeaderRight:  "Unit A",
			FooterCenter: "Page footer",
			Blocks: []document.Block{
				{Kind: document.BlockKindH1, Text: "Report", Align: document.AlignCenter},
				{Kind: document.BlockKindSeparator},
				{Kind: document.BlockKindH2, Text: "Details"},
				{Kind: document.BlockKindText, Text: "Sample paragraph", Bold: true},
				{Kind: document.BlockKindSpace, SpaceMm: 3},
				{
					Kind: document.BlockKindTable,
					Cols: []document.TableCol{{Width: "40%"}, {Width: "60%"}},
					Rows: []document.TableRow{
						{Cells: []document.TableCell{{Text: "Name", Bold: true}, {Text: "Jane Doe"}}},
					},
				},
			},
		}
		called := false
		e.Render(doc, func(out document.Rendered, err error) {
			called = true
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			if out.Format != f.Format {
				t.Fatalf("got format %q, want %q", out.Format, f.Format)
			}
			if len(out.Bytes) == 0 {
				t.Fatal("Render returned empty bytes")
			}
		})
		if !called {
			t.Fatal("Render did not invoke done callback")
		}
	})

	t.Run("html output carries no inline style attribute", func(t *testing.T) {
		if f.Format != document.FormatHTML {
			return
		}
		e := f.New(t)
		req := f.Supports[0]
		doc := &document.Doc{
			Keeps: string(req.Keeps),
			Paper: string(req.Paper),
			Blocks: []document.Block{
				{Kind: document.BlockKindH1, Text: "Report", Align: document.AlignCenter},
				{Kind: document.BlockKindText, Text: "Bold", Bold: true, Italic: true, Align: document.AlignRight},
				{Kind: document.BlockKindSpace, SpaceMm: 3},
				{
					Kind: document.BlockKindTable,
					Cols: []document.TableCol{{Width: "36%"}, {Width: "64%"}},
					Rows: []document.TableRow{{Cells: []document.TableCell{{Text: "Name", Bold: true, Align: document.AlignCenter}, {Text: "Jane"}}}},
				},
				{Kind: document.BlockKindImageGrid, Columns: 3, Images: []document.ImageRef{{Path: "a.png"}}},
			},
		}
		e.Render(doc, func(out document.Rendered, err error) {
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			html := strings.ToLower(string(out.Bytes))
			if strings.Contains(html, " style=") {
				t.Fatal("HTML engine wrote a style attribute: a strict Content-Security-Policy (style-src 'self') drops it; put every rule in the single <style> element")
			}
			if n := strings.Count(html, "<style"); n > 1 {
				t.Fatalf("HTML engine wrote %d <style> elements, want at most 1 in <head>", n)
			}
		})
	})

	t.Run("rejects nil document", func(t *testing.T) {
		e := f.New(t)
		called := false
		e.Render(nil, func(_ document.Rendered, err error) {
			called = true
			if err == nil {
				t.Fatal("expected error for nil doc, got nil")
			}
		})
		if !called {
			t.Fatal("Render did not invoke done callback")
		}
	})

	t.Run("rejects unknown block kind", func(t *testing.T) {
		e := f.New(t)
		req := f.Supports[0]
		doc := &document.Doc{
			Keeps:  string(req.Keeps),
			Paper:  string(req.Paper),
			Blocks: []document.Block{{Kind: "not_a_real_block"}},
		}
		called := false
		e.Render(doc, func(_ document.Rendered, err error) {
			called = true
			if err == nil {
				t.Fatal("expected error for unknown block kind, got nil")
			}
		})
		if !called {
			t.Fatal("Render did not invoke done callback")
		}
	})
}
