// Package document defines the declarative printable document model and the engine contract
// shared by domain modules and rendering engines (PDF, HTML/SVG, thermal).
// Modules describe what to print and what retention/paper their domain requires;
// applications register engines once and the framework selects a matching one.
package document

import "webtyp.com/fmt"

// Retention declares whether the domain must archive a fixed copy (e.g. legal clinical record)
// or only print a transient copy (e.g. a reception voucher).
type Retention string

const (
	FixedCopy = "fixed_copy" // archive a fixed, self-contained copy (e.g. PDF)
	PrintOnly = "print_only" // print without archiving a fixed binary copy (e.g. HTML)
)

// Paper declares the target physical paper size.
type Paper string

const (
	Letter   = "letter"    // US Letter (215.9 x 279.4 mm)
	A4       = "a4"        // ISO A4 (210 x 297 mm)
	Roll80mm = "roll_80mm" // thermal receipt roll, 80 mm wide
)

// Format identifies the rendered output format returned by an Engine.
type Format string

const (
	FormatPDF  Format = "application/pdf"
	FormatHTML Format = "text/html"
)

// Supported Block.Kind values.
const (
	BlockKindPage      = "page"
	BlockKindH1        = "h1"
	BlockKindH2        = "h2"
	BlockKindH3        = "h3"
	BlockKindText      = "text"
	BlockKindSpace     = "space"
	BlockKindSeparator = "separator"
	BlockKindTable     = "table"
	BlockKindImageGrid = "image_grid"
)

// Supported text alignment values in Block.Align and TableCell.Align.
const (
	AlignLeft    = "L"
	AlignCenter  = "C"
	AlignRight   = "R"
	AlignJustify = "J"
)

// AttachmentsFolder is the OPFS folder where the page stores files referenced by a Doc
// (header logo, photo grid images, or other attachments) so rendering engines can read them by path.
const AttachmentsFolder = "document-attachments"

// Requirement pairs a domain retention rule with a paper size.
type Requirement struct {
	Keeps Retention
	Paper Paper
}

// Rendered is the output produced by an Engine for one Doc.
type Rendered struct {
	Format Format
	Bytes  []byte
}

// Renderer turns a declarative Doc into a Rendered output asynchronously via done.
type Renderer interface {
	Render(doc *Doc, done func(Rendered, error))
}

// Engine is a document rendering backend registered by the application.
type Engine interface {
	Supports(keeps Retention, paper Paper) bool
	Render(doc *Doc, done func(Rendered, error))
}

// ValidRetention reports whether r is a known Retention value.
func ValidRetention(r Retention) bool {
	return r == FixedCopy || r == PrintOnly
}

// ValidPaper reports whether p is a known Paper value.
func ValidPaper(p Paper) bool {
	return p == Letter || p == A4 || p == Roll80mm
}

// ErrInvalidDoc reports a nil or malformed document passed to an engine.
var ErrInvalidDoc = fmt.Err("document is empty or invalid")

// ErrUnknownBlockKind reports an unsupported Block.Kind value.
var ErrUnknownBlockKind = fmt.Err("document block kind is not supported")

// ErrInvalidRetention reports an empty or unknown Retention value.
var ErrInvalidRetention = fmt.Err("document retention mode is invalid")

// ErrInvalidPaper reports an empty or unknown Paper value.
var ErrInvalidPaper = fmt.Err("document paper size is invalid")

// ErrNoEngine reports that the application registered no engine for the requested requirement.
var ErrNoEngine = fmt.Err("no document engine supports this requirement; register one in Browser.DocumentEngines")
