package document

import "webtyp.com/fmt"

// Letterhead is the organisation's design, the same on every document it prints: the logo at the top left, the
// unit that signs at the top right and the address at the foot of each page. The application declares it once
// (appkit/browser.Browser.Letterhead); a module never knows it. The zero Letterhead prints none of them.
//
//	document.Letterhead{Logo: document.DocFile{Path: "logo.png", Data: png}, Unit: "Endoscopy unit", Footer: "Main St 123 · 555 0100"}
type Letterhead struct {
	Logo   DocFile // the logo image; empty Path = no logo
	Unit   string  // top right of every page
	Footer string  // centred at the foot of every page
}

// Catalog holds the document engines registered once by the application and hands each screen
// a Renderer matching the retention and paper size its domain requires.
type Catalog struct {
	engines    []Engine
	letterhead Letterhead
	errs       []error
}

// NewCatalog builds a Catalog from the application's letterhead and the engines it registered. Every Renderer it
// hands out puts the letterhead on the documents that leave those places empty.
//
//	cat := document.NewCatalog(app.Letterhead, pdffrontend.NewEngine())
func NewCatalog(letterhead Letterhead, engines ...Engine) *Catalog {
	out := make([]Engine, 0, len(engines))
	for _, e := range engines {
		if e != nil {
			out = append(out, e)
		}
	}
	return &Catalog{engines: out, letterhead: letterhead}
}

// Require returns a Renderer backed by the first registered engine that supports keeps on paper.
// If no engine matches (or the requirement is invalid), Require records the error on the Catalog
// so the application fails at startup via Err(), and returns a Renderer that reports that error.
func (c *Catalog) Require(keeps Retention, paper Paper) Renderer {
	r, err := c.For(keeps, paper)
	if err != nil {
		if c != nil {
			c.errs = append(c.errs, err)
		}
		return failingRenderer{err: err}
	}
	return r
}

// For returns a Renderer backed by the first registered engine that supports keeps on paper.
func (c *Catalog) For(keeps Retention, paper Paper) (Renderer, error) {
	if !ValidRetention(keeps) {
		return nil, fmt.Err(ErrInvalidRetention, string(keeps))
	}
	if !ValidPaper(paper) {
		return nil, fmt.Err(ErrInvalidPaper, string(paper))
	}
	if c != nil {
		for _, e := range c.engines {
			if e.Supports(keeps, paper) {
				return boundRenderer{engine: e, keeps: keeps, paper: paper, letterhead: c.letterhead}, nil
			}
		}
	}
	return nil, fmt.Err(ErrNoEngine, string(keeps), string(paper))
}

// Err returns the first error recorded by Require, or nil when all required engines were found.
func (c *Catalog) Err() error {
	if c == nil || len(c.errs) == 0 {
		return nil
	}
	return c.errs[0]
}

type boundRenderer struct {
	engine     Engine
	keeps      Retention
	paper      Paper
	letterhead Letterhead
}

func (b boundRenderer) Render(doc *Doc, done func(Rendered, error)) {
	if doc == nil {
		done(Rendered{}, ErrInvalidDoc)
		return
	}
	copyDoc := *doc
	if copyDoc.Keeps == "" {
		copyDoc.Keeps = string(b.keeps)
	}
	if copyDoc.Paper == "" {
		copyDoc.Paper = string(b.paper)
	}
	l := b.letterhead
	if copyDoc.HeaderImage == "" && l.Logo.Path != "" {
		copyDoc.HeaderImage = l.Logo.Path
		copyDoc.Files = append(append([]DocFile(nil), copyDoc.Files...), l.Logo)
	}
	if copyDoc.HeaderRight == "" {
		copyDoc.HeaderRight = l.Unit
	}
	if copyDoc.FooterCenter == "" {
		copyDoc.FooterCenter = l.Footer
	}
	b.engine.Render(&copyDoc, done)
}

type failingRenderer struct {
	err error
}

func (f failingRenderer) Render(_ *Doc, done func(Rendered, error)) {
	done(Rendered{}, f.err)
}
