//go:generate definitionc

package document

import "webtyp.com/model"

// TableCellModel declares one cell inside a TableRow.
var TableCellModel = model.Definition{
	Name: "table_cell",
	Wire: true,
	Fields: model.Fields{
		{Name: "text", Type: model.Text()},
		{Name: "bold", Type: model.Bool(), OmitEmpty: true},
		{Name: "italic", Type: model.Bool(), OmitEmpty: true},
		{Name: "align", Type: model.Text(), OmitEmpty: true},
	},
}

// TableRowModel declares one row of cells inside a table block.
var TableRowModel = model.Definition{
	Name: "table_row",
	Wire: true,
	Fields: model.Fields{
		{Name: "cells", Type: model.StructSlice(&TableCellModel)},
	},
}

// TableColModel declares one column width expression (e.g. "30%", "auto", "40mm").
var TableColModel = model.Definition{
	Name: "table_col",
	Wire: true,
	Fields: model.Fields{
		{Name: "width", Type: model.Text()},
	},
}

// ImageRefModel names one image by its path in the document's file store (e.g. OPFS AttachmentsFolder).
var ImageRefModel = model.Definition{
	Name: "image_ref",
	Wire: true,
	Fields: model.Fields{
		{Name: "path", Type: model.Text()},
	},
}

// DocFileModel is one file a Doc names (a photo of an image_grid, the header logo) sent along with the Doc: the
// engine stores Data at Path before drawing, so the page never writes the engine's file store itself.
//
//	doc.Files = append(doc.Files, document.DocFile{Path: "visit-42/1.jpg", Data: jpeg})
var DocFileModel = model.Definition{
	Name: "doc_file",
	Wire: true,
	Fields: model.Fields{
		{Name: "path", Type: model.Text()},
		{Name: "data", Type: model.Blob()},
	},
}

// BlockModel declares one declarative layout block rendered in flow order.
var BlockModel = model.Definition{
	Name: "block",
	Wire: true,
	Fields: model.Fields{
		{Name: "kind", Type: model.Text()},
		{Name: "text", Type: model.Text(), OmitEmpty: true},
		{Name: "bold", Type: model.Bool(), OmitEmpty: true},
		{Name: "italic", Type: model.Bool(), OmitEmpty: true},
		{Name: "align", Type: model.Text(), OmitEmpty: true},
		{Name: "size", Type: model.Float(), OmitEmpty: true},
		{Name: "space_mm", Type: model.Float(), OmitEmpty: true},
		{Name: "cols", Type: model.StructSlice(&TableColModel), OmitEmpty: true},
		{Name: "rows", Type: model.StructSlice(&TableRowModel), OmitEmpty: true},
		{Name: "columns", Type: model.Int(), OmitEmpty: true},
		{Name: "images", Type: model.StructSlice(&ImageRefModel), OmitEmpty: true},
	},
}

// DocModel is the typed JSON wire format describing a printable document, shared by modules and engines.
var DocModel = model.Definition{
	Name: "doc",
	Wire: true,
	Fields: model.Fields{
		{Name: "keeps", Type: model.Text(), OmitEmpty: true},
		{Name: "paper", Type: model.Text(), OmitEmpty: true},
		{Name: "header_image", Type: model.Text(), OmitEmpty: true},
		{Name: "header_image_width_mm", Type: model.Float(), OmitEmpty: true},
		{Name: "header_left", Type: model.Text(), OmitEmpty: true},
		{Name: "header_right", Type: model.Text(), OmitEmpty: true},
		{Name: "footer_center", Type: model.Text(), OmitEmpty: true},
		{Name: "footer_page_total_align", Type: model.Text(), OmitEmpty: true},
		{Name: "blocks", Type: model.StructSlice(&BlockModel)},
		{Name: "files", Type: model.StructSlice(&DocFileModel), OmitEmpty: true},
	},
}
