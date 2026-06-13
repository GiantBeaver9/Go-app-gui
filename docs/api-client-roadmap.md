# Building a Postman-like API client on this Fyne base

Notes / roadmap for turning this counter demo into an HTTP client. This is a
learning guide — pick pieces off it as you go, no need to follow it in order.

## Can you render HTML inside a Fyne app?

Not real HTML, and not natively — Fyne has no built-in browser/HTML engine.
Options, roughly by effort:

1. **`widget.RichText` (built in)** — renders **Markdown**, not HTML. Good for
   bold/headings/links/code. Convert HTML→Markdown first with e.g.
   `github.com/JohannesKaufmann/html-to-markdown`. Pure Go, no extra deps. Best
   for a "readable preview," not pixel-accurate rendering.
2. **Native webview — `github.com/webview/webview_go`** — *real* HTML/CSS/JS,
   because it embeds the OS browser engine (WebKitGTK on Linux, WebView2 on
   Windows, WKWebView on macOS). Caveats: CGo, needs system dev libs
   (`libwebkit2gtk-4.1-dev` on Linux), and it opens its **own window** — you
   can't easily embed it inside a Fyne canvas. Use it as a "Preview in browser"
   pop-out.
3. **Wails (wails.io)** — if rendering HTML is central, consider building on this
   instead. Wails *is* a Go backend driving a webview frontend, so embedded HTML
   rendering is free. Trade-off: UI is HTML/CSS/JS, not Go widgets. (Real Postman
   is an Electron/web-tech app, so this is arguably the more natural base.)
4. **Quick-and-dirty** — strip tags with `golang.org/x/net/html` and show text,
   or just show raw HTML source in a monospace box. Fine for an API client, since
   most responses are JSON anyway.

**Recommendation:** For an API client, full HTML rendering is a nice-to-have
(Postman's "Preview" tab), not the core — the 90% case is pretty-printed JSON.
Build the core in Fyne with RichText/monospace, add the webview pop-out later. If
you find you want rendered HTML everywhere, that's the signal to move to Wails.

## Pieces you'll need

| Concern | What to use |
|---|---|
| HTTP requests | `net/http` stdlib — `http.NewRequest`, set headers, `client.Do`, time with `time.Now()` |
| Method picker | `widget.Select` (GET/POST/PUT/DELETE/…) |
| URL input | `widget.Entry` |
| Send button | `widget.Button` |
| Params / Headers / Body tabs | `container.AppTabs` |
| Editable header/param rows | `widget.Form`, or `widget.Table` for an add-row grid |
| Request body editor | `widget.NewMultiLineEntry()` |
| Response status / time | `widget.Label` |
| Response body | `widget.RichText` (Markdown/code) or a read-only monospace `Entry` |
| Pretty-print JSON | `encoding/json` → `json.Indent` or `MarshalIndent` |
| Syntax highlighting (optional) | `github.com/alecthomas/chroma` to tokenize, map to RichText styles |
| Saving requests/collections | `encoding/json` to a file under `os.UserConfigDir()` |

## Two things that will bite you

- **Don't block the UI thread.** Run the HTTP call in a `go func(){…}()`
  goroutine, then marshal UI updates back through `fyne.Do(func(){ ... })`.
  Calling `SetText` directly from a goroutine causes intermittent render glitches.
- **Structure for testability.** Keep HTTP logic in its own package (like
  `counter/` here), e.g. a `client/` package with
  `Send(req Request) (Response, error)`. Then request-building and JSON formatting
  are unit-testable headlessly, and `main.go` just wires widgets to it.

## Suggested first increment

1. Replace the counter UI in `main.go` with: a method `Select` + URL `Entry` +
   Send `Button` in a top row, and a read-only multiline `Entry` below for the
   response.
2. On Send: goroutine does `http.NewRequest` / `client.Do`, read body,
   `json.Indent` if JSON, then `fyne.Do` to drop the status line + body into the
   response area.
3. Add a `client/` package with
   `Send(method, url string, headers map[string]string, body string)` plus a unit
   test.

Then layer on: headers, request body, tabs, request history/collections, and a
"Preview in browser" webview when you want rendered HTML.

## Handy docs
- Fyne: https://docs.fyne.io/
- Fyne widget reference: https://developer.fyne.io/
- webview_go: https://github.com/webview/webview_go
- Wails: https://wails.io/
