# Chrome aside export fixtures

These synthetic inputs were printed by Google Chrome 158.0.8127.107 on macOS.
The PDFs retain the producer's original PDF 1.4 structure and font subsets.
The font is the project’s [Noto Sans fixture input](../../../../internal/typeset/fontdata/NotoSans-Regular.ttf), distributed under the [SIL Open Font License](../../../../internal/legal/licenses/NotoSans-OFL-1.1.txt).

- `minimal.pdf` contains an Aside grouping one paragraph beneath Document.
- `block.pdf` contains an Aside grouping a heading and a paragraph beneath Art. The paragraph contains Strong, Em, and a local link.
- `inline.pdf` contains an Aside beneath a paragraph, emitted for an inline complementary landmark.

To regenerate, copy the HTML inputs and NotoSans-Regular.ttf into a fresh
directory. From that directory, print each HTML file with Chrome using
`--headless --disable-gpu --no-pdf-header-footer --export-tagged-pdf`
and a fresh `--user-data-dir`, with the destination set by `--print-to-pdf`.
Use a file URL for the HTML input.


`inline-shadow-map.pdf` is the derived adversarial control. Decode
`inline.pdf` with `qpdf --qdf --object-streams=disable`, insert
`/RoleMap << /P /Art /NonStruct /H2 >>` in its structure root, and repair the
offsets with `fix-qdf`. The two entries do not remap standard roles in PDF 1.4.
