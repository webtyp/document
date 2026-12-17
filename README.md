# webtyp/document
<img src="docs/img/badges.svg">

Declarative printable document model (`Doc`, `Block`, `TableRow`, `ImageRef`, `DocFile`, `Letterhead`) and rendering engine contract (`Engine`, `Renderer`, `Catalog`, `conformance`) shared across modules and rendering engines (`webtyp/pdf`, `webtyp/printhtml`).

A `FormatHTML` engine writes no `style` attribute and at most one `<style>` element (checked by `conformance`): the page shows it in a `blob:` iframe that inherits the app's `style-src 'self'`.

Modules declare **what** to render and what their domain requires (`document.FixedCopy` vs `document.PrintOnly`, plus `document.Paper`), without importing any engine. Applications register engines once in `Browser.DocumentEngines`, and `Catalog.Require` fails startup if a required engine is missing.

| I want | Use |
|---|---|
| the organisation's logo, unit and footer on every document | `Letterhead`, declared once by the app (`Browser.Letterhead`) and applied by the `Catalog`'s renderers where a `Doc` leaves them empty |
| a photo in an `image_grid` | `ImageRef{Path}` in the block and the bytes in `Doc.Files` (`DocFile{Path, Data}`): the engine stores them before drawing, so the page never writes the engine's file store |
