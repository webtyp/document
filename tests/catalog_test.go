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

	cat := document.NewCatalog(document.Letterhead{}, pdfEng, htmlEng)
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

	missing := document.NewCatalog(document.Letterhead{}, htmlEng)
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

// The application's letterhead reaches every document that leaves those places empty: the logo travels with the
// document, so the engine has it without the page writing its file store.
func TestCatalogPutsTheLetterheadOnEveryDocument(t *testing.T) {
	eng := &fakeEngine{keeps: document.FixedCopy, paper: document.Letter, format: document.FormatPDF}
	logo := document.DocFile{Path: "logo.png", Data: []byte{1, 2, 3}}
	cat := document.NewCatalog(document.Letterhead{Logo: logo, Unit: "Endoscopy unit", Footer: "Main St 123"}, eng)
	r := cat.Require(document.FixedCopy, document.Letter)
	doc := &document.Doc{Blocks: []document.Block{{Kind: document.BlockKindText, Text: "x"}}}
	r.Render(doc, func(document.Rendered, error) {})
	got := eng.last
	if got.HeaderImage != "logo.png" || got.HeaderRight != "Endoscopy unit" || got.FooterCenter != "Main St 123" {
		t.Fatalf("letterhead not applied: %+v", got)
	}
	if len(got.Files) != 1 || got.Files[0].Path != "logo.png" || len(got.Files[0].Data) != 3 {
		t.Fatalf("the logo must travel with the document: %+v", got.Files)
	}
	if len(doc.Files) != 0 {
		t.Fatal("the caller's document must not change")
	}

	own := &document.Doc{HeaderRight: "Other unit", Blocks: doc.Blocks}
	r.Render(own, func(document.Rendered, error) {})
	if eng.last.HeaderRight != "Other unit" {
		t.Fatalf("a document that fills a place keeps it, got %q", eng.last.HeaderRight)
	}
}

// The files a document names travel through the JSON the browser sends to the PDF Worker.
func TestDocFilesSurviveJSON(t *testing.T) {
	in := document.Doc{Blocks: []document.Block{{Kind: document.BlockKindImageGrid, Columns: 2,
		Images: []document.ImageRef{{Path: "v/1.jpg"}}}},
		Files: []document.DocFile{{Path: "v/1.jpg", Data: []byte{0xff, 0xd8, 0x00, 0x10}}}}
	var raw []byte
	if err := json.Encode(&in, &raw); err != nil {
		t.Fatal(err)
	}
	var out document.Doc
	if err := json.Decode(raw, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Files) != 1 || out.Files[0].Path != "v/1.jpg" || string(out.Files[0].Data) != string(in.Files[0].Data) {
		t.Fatalf("files lost in JSON: %+v", out.Files)
	}
}

// The organisation's design can change while the app runs: a Renderer handed out before the change draws the next
// document with the new letterhead.
func TestCatalogLetterheadChangesWhileTheAppRuns(t *testing.T) {
	eng := &fakeEngine{keeps: document.PrintOnly, paper: document.Roll80mm, format: document.FormatHTML}
	cat := document.NewCatalog(document.Letterhead{}, eng)
	r := cat.Require(document.PrintOnly, document.Roll80mm)

	cat.SetLetterhead(document.Letterhead{Unit: "Main Street Clinic", Footer: "Main St 123"}, nil)
	r.Render(&document.Doc{}, func(_ document.Rendered, err error) {
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
	})
	if eng.last.HeaderRight != "Main Street Clinic" || eng.last.FooterCenter != "Main St 123" {
		t.Fatalf("letterhead not applied: right=%q footer=%q", eng.last.HeaderRight, eng.last.FooterCenter)
	}
}

// When the organisation's design could not be read, every document reports why instead of printing without it.
func TestCatalogReportsALetterheadThatCouldNotBeRead(t *testing.T) {
	eng := &fakeEngine{keeps: document.PrintOnly, paper: document.Roll80mm, format: document.FormatHTML}
	cat := document.NewCatalog(document.Letterhead{}, eng)
	r := cat.Require(document.PrintOnly, document.Roll80mm)
	cause := document.ErrInvalidDoc

	cat.SetLetterhead(document.Letterhead{}, cause)
	var got error
	r.Render(&document.Doc{}, func(_ document.Rendered, err error) { got = err })
	if got != cause {
		t.Fatalf("Render error = %v, want the letterhead error", got)
	}
}

func TestCatalogTellsWhoShowsADocumentThatTheLetterheadArrived(t *testing.T) {
	cat := document.NewCatalog(document.Letterhead{})
	calls := 0
	cat.OnLetterheadChange(func() { calls++ })
	cat.SetLetterhead(document.Letterhead{Unit: "Main Street Clinic"}, nil)
	cat.SetLetterhead(document.Letterhead{Unit: "Main Street Clinic", Footer: "Main St 123"}, nil)
	if calls != 2 {
		t.Fatalf("each SetLetterhead must reach the screens that draw documents: got %d calls, want 2", calls)
	}
}
