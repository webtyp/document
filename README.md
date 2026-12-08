# webtyp/document
<img src="docs/img/badges.svg">

Declarative printable document model (`Doc`, `Block`, `TableRow`, `ImageRef`) and rendering engine contract (`Engine`, `Renderer`, `Catalog`, `conformance`) shared across modules and rendering engines (`webtyp/pdf`, `webtyp/printhtml`).

Modules declare **what** to render and what their domain requires (`document.FixedCopy` vs `document.PrintOnly`, plus `document.Paper`), without importing any engine. Applications register engines once in `Browser.DocumentEngines`, and `Catalog.Require` fails startup if a required engine is missing.
