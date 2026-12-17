# PLAN — conformance: un motor HTML no escribe estilos en línea

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/PRINTHTML_CSP_MASTER_PLAN.md` (D1). Ejecución local.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Por qué
La app sirve `Content-Security-Policy: style-src 'self'`. Un documento HTML que se muestra en un iframe `blob:` hereda esa política: el navegador ignora todo atributo `style="..."`. La suite de conformidad es lo que todo motor corre, así que la regla va aquí y ningún motor HTML futuro puede saltársela.

## Etapa 1 — nuevo subtest en `conformance/conformance.go`

Agrega el import `"strings"` y, dentro de `Run`, **después** del subtest `"renders structured document with expected format"`, este subtest (exacto):

```go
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
			if n := strings.Count(html, "<style"); n != 1 {
				t.Fatalf("HTML engine wrote %d <style> elements, want exactly 1 in <head>", n)
			}
		})
	})
```

`document.ImageRef` tiene el campo `Path string` (ver `definition_gen.go:134`). No cambies nada más del archivo.

## Etapa 2 — documentación
En `README.md`, en la sección que describe `conformance`, agrega una línea: «A `FormatHTML` engine writes no `style` attribute and exactly one `<style>` element: the page shows it in a `blob:` iframe that inherits the app's `style-src 'self'`.» (inglés: es un repo `webtyp`).

## Verificación
`gotest` verde en `webtyp/document`. **No** publiques: `printhtml` (fase 2) fallará este subtest hasta que se corrija, es lo esperado.

| Etapa | Archivos |
|---|---|
| 1 | `conformance/conformance.go` |
| 2 | `README.md` |
