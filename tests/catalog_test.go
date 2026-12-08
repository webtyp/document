package document_test

import (
	"testing"

	"webtyp.com/document"
	"webtyp.com/document/conformance"
	"webtyp.com/json"
)

type fakeEngine struct {
	keeps  document.Retention
	paper  document.Paper
	format document.Format
	last   *document.Doc
}

func (f *fakeEngine) Supports(keeps document.Retention, paper document.Paper) bool {
	return keeps == f.keeps && paper == f.paper
}

func (f *fakeEngine) Render(doc *document.Doc, done func(document.Rendered, error)) {
	if doc == nil {
		done(document.Rendered{}, document.ErrInvalidDoc)
		return
	}
	for _, b := range doc.Blocks {
		switch b.Kind {
		case document.BlockKindPage, document.BlockKindH1, document.BlockKindH2, document.BlockKindH3,
			document.BlockKindText, document.BlockKindSpace, document.BlockKindSeparator,
			document.BlockKindTable, document.BlockKindImageGrid:
		default:
			done(document.Rendered{}, document.ErrUnknownBlockKind)
			return
		}
	}
	f.last = doc
	done(document.Rendered{Format: f.format, Bytes: []byte("ok")}, nil)
}

func TestConformanceWithFakeEngine(t *testing.T) {
	conformance.Run(t, conformance.Factory{
		New: func(t *testing.T) document.Engine {
			return &fakeEngine{keeps: document.PrintOnly, paper: document.Roll80mm, format: document.FormatHTML}
		},
		Supports: []document.Requirement{{Keeps: document.PrintOnly, Paper: document.Roll80mm}},
		Format:   document.FormatHTML,
	})
}

func TestCatalogSelectsMatchingEngineAndFailsMissing(t *testing.T) {
	pdfEng := &fakeEngine{keeps: document.FixedCopy, paper: document.Letter, format: document.FormatPDF}
	htmlEng := &fakeEngine{keeps: document.PrintOnly, paper: document.Roll80mm, format: document.FormatHTML}

	cat := document.NewCatalog(pdfEng, htmlEng)
	report := cat.Require(document.FixedCopy, document.Letter)
	voucher := cat.Require(document.PrintOnly, document.Roll80mm)
	if err := cat.Err(); err != nil {
		t.Fatalf("unexpected catalog error: %v", err)
	}

	report.Render(&document.Doc{Blocks: []document.Block{{Kind: document.BlockKindH1, Text: "Report"}}}, func(out document.Rendered, err error) {
		if err != nil || out.Format != document.FormatPDF {
			t.Fatalf("got (%v, %v), want PDF", out, err)
		}
	})
	if pdfEng.last == nil || pdfEng.last.Keeps != document.FixedCopy || pdfEng.last.Paper != document.Letter {
		t.Fatalf("bound renderer did not populate Keeps/Paper: %+v", pdfEng.last)
	}

	voucher.Render(&document.Doc{Blocks: []document.Block{{Kind: document.BlockKindText, Text: "Voucher"}}}, func(out document.Rendered, err error) {
		if err != nil || out.Format != document.FormatHTML {
			t.Fatalf("got (%v, %v), want HTML", out, err)
		}
	})

	missing := document.NewCatalog(htmlEng)
	r := missing.Require(document.FixedCopy, document.Letter)
	if missing.Err() == nil {
		t.Fatal("expected missing engine error on Catalog.Err()")
	}
	r.Render(&document.Doc{}, func(_ document.Rendered, err error) {
		if err == nil {
			t.Fatal("expected error from missing renderer")
		}
	})
}

func TestDocWireRoundTrip(t *testing.T) {
	in := &document.Doc{
		Keeps:       document.FixedCopy,
		Paper:       document.Letter,
		HeaderImage: "clinic/logo.png",
		Blocks: []document.Block{
			{Kind: document.BlockKindH1, Text: "Title", Align: document.AlignCenter},
			{
				Kind: document.BlockKindTable,
				Cols: []document.TableCol{{Width: "30%"}, {Width: "70%"}},
				Rows: []document.TableRow{{Cells: []document.TableCell{{Text: "Key", Bold: true}, {Text: "Val"}}}},
			},
		},
	}
	var raw []byte
	if err := json.Encode(in, &raw); err != nil {
		t.Fatalf("encode: %v", err)
	}
	var out document.Doc
	if err := json.Decode(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Keeps != in.Keeps || out.Paper != in.Paper || out.HeaderImage != in.HeaderImage || len(out.Blocks) != 2 {
		t.Fatalf("round-trip mismatch: %+v", out)
	}
}
