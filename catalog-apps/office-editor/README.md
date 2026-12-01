# Office Editor

A catalog app that opens Word, Excel and PowerPoint files (docx, xlsx, pptx)
in WordCraft, GridCraft and DeckCraft — the Craft apps' web builds (MIT OR
Apache-2.0, <https://github.com/storytold>) — to read and edit them in the
browser, and saves them back in their own format through Leafen's save.

An administrator installs it from "Browse apps"; it is not part of Leafen's
executable. Without it, a pressed Word, Excel or PowerPoint file opens in
Leafen's own preview, to read and download.

## Package

`node catalog-apps/office-editor/build-package.mjs [<package.leafenapp>]
[--leafen <leafen binary>]` packs it: this folder's package files with the
ones it takes from elsewhere in Leafen's source, which keeps each once — the
file preview's light view (`internal/app/documentpreview`: `light.js`, its
sheet view and style, and the engines in `vendor/`) and the Hangul app's Noto
Sans KR WOFF2, which goes in `ui/fonts/`. A release runs it and signs the
package. `node scripts/build-builtin-apps.mjs` keeps the copies in `ui/` of
the shared screen modules (`shared-ui.json`) and of the app SDK.

## How it works

`ui/app.js` reads the file through the app SDK and runs the format's engine
(`ui/craft-host.js`) on its page's own canvas in the Craft apps' page host
mode: `data-host="page"` on the canvas, the engine saying
`<app>:ready`, `<app>:save`, `<app>:dirty` and `<app>:failed` in events on
it, and the page handing it the file with `<app>:open`. That needs no frame
of the engine's own — the Craft apps' framed way (`?host=parent`) never
connects where frames have no origin, as an app's frame in Leafen has none.

- Hangul: the word processor and the presentations carry no Hangul for a
  document's text, so the page hands them Noto Sans KR before the file
  opens — the word processor the Hangul app's WOFF2 copy (`ui/fonts/` in the
  package), the presentations, whose engine takes only TrueType or OpenType,
  `ui/vendor/noto-sans-kr-2.004`.
- Saving: the engine's Save, Ctrl+S and the bar's Save hand the file over,
  and it goes back through Leafen's save in its own format (a save over a
  newer version offers overwrite, save as a copy or open the latest). The
  bar says what Leafen has (`ui/saving.js`): an engine counts its document
  saved the moment it hands it over. An export to PDF prints (the engines'
  Print hands one over too); other exports and copies download through
  Leafen (`downloadFile`, at the person's press), and a Leafen without
  downloads for apps says where to get the file. The spreadsheet counts what is being typed into
  a cell only once the cell is entered, and its Save does nothing until
  then, so the page holds it as not saved and enters the cell before saving
  (`ui/cell-editing.js`). Keys go to what shows: the editor once it shows,
  else the light view they scroll, also when the frame gets the focus back,
  as after the question about a newer version. Before anything in the window
  is typed or pressed, Escape closes it (`ui/closing-key.js`).
- What the spreadsheet handles differently in a file (an Excel extension it
  drops, such as LibreOffice's calculation setting, or a data bar it draws
  plainer) it says in a message that takes every key and in a bar above the
  sheet; the message closes as the editor shows and has the focus, so the
  first keys go into the sheet, and the bar keeps saying it
  (`ui/opening-message.js`).
- The light view: someone who may change the page sees the file with
  Leafen's file preview's light view (`internal/app/documentpreview`, put in
  the package as above) while the engine loads under it; once the
  engine has the file open and the person rests (no key or button held, no
  scrolling, no words chosen), it takes the view's place with what was read
  still in view — the paragraph, the sheet and its cells, the slide
  (`ui/handover.js`). A new or empty document, with nothing to show, waits
  for the engine instead. A phone, someone who may not change the page, a
  browser with neither WebGPU nor WebGL2 and a file the engine couldn't open
  read with the light view alone; a wider touch screen and a narrow window
  read first, with the editor a press away.
- Inside Leafen (`ui/outside.js`): the engines' buttons to their makers'
  community, site and source go nowhere, a link in the document opens in a
  new tab once the person agrees, and the engines' Open — which would put
  another file in place of the page's — closes with a word on where files
  open. The engines start in the person's language and Leafen's theme where
  they take them (the word processor both; the spreadsheet only English and
  Japanese; the presentations neither).

## Engines

`ui/vendor` holds the published builds, put there by
`node catalog-apps/office-editor/build-craft.mjs <work folder>`, which checks
each release file against its SHA-256 and against its release's
`SHA256SUMS.txt`, whose signature must be the Craft release key's (primary
key `2B76741B414AAD6CD33E631213A005C0B9D7C3ED`):

| Folder | From (SHA-256) | Kept |
| --- | --- | --- |
| `wordcraft-web-0.19.1` | `wordcraft-web-0.19.1.zip` of WordCraft's release `v0.19.1` (`4124c4979e85619f00c12129b87164c841befeffafd752ab07cfe6ddc02a051a`) | the glue module and its snippet as published, the WebAssembly gzip-compressed, `LICENSE-APACHE`, `LICENSE-MIT`, `NOTICE`, `ATTRIBUTION.md` and the licenses of the fonts it carries (`licenses/`) |
| `gridcraft-web-0.20.0` | `gridcraft-web-0.20.0.zip` of GridCraft's release `v0.20.0` (`0ae1cc078775c692fcdb1f034367024d56f41cd143d9e47086f1b63796f07e4e`) | the same |
| `deckcraft-web-0.20.0` | `deckcraft-web-0.20.0.zip` of DeckCraft's release `v0.20.0` (`43df09982a8472b7abf3519b9018c049f3b5024e77f7983ed7fd9644860e0551`) | the same |
| `noto-sans-kr-2.004` | Noto Sans KR Regular and Bold from `notofonts/noto-cjk` at `Sans2.004` (SIL OFL 1.1) | the two OpenType files gzip-compressed, with the license, for the presentations' Hangul: their engine takes no WOFF2 (the word processor gets the Hangul app's WOFF2 copy, smaller) |

The WebAssembly and the fonts are kept gzip-compressed — about a third of
their size in the package and on the wire — and the app unpacks them in
the browser (`DecompressionStream`). Each build's page, icon, hosting notes and sample
server headers stay out: the app has its own page.
