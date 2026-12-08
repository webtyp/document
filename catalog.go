package document

import "webtyp.com/fmt"

// Catalog holds the document engines registered once by the application and hands each screen
// a Renderer matching the retention and paper size its domain requires.
type Catalog struct {
	engines []Engine
	errs    []error
}

// NewCatalog builds a Catalog from the engines registered by the application.
func NewCatalog(engines ...Engine) *Catalog {
	out := make([]Engine, 0, len(engines))
	for _, e := range engines {
		if e != nil {
			out = append(out, e)
		}
	}
	return &Catalog{engines: out}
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
				return boundRenderer{engine: e, keeps: keeps, paper: paper}, nil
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
	engine Engine
	keeps  Retention
	paper  Paper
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
	b.engine.Render(&copyDoc, done)
}

type failingRenderer struct {
	err error
}

func (f failingRenderer) Render(_ *Doc, done func(Rendered, error)) {
	done(Rendered{}, f.err)
}
