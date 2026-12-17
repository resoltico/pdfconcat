// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package pdffixture

import (
	"fmt"
	"strings"
)

// Objects of ActiveContent beyond the two pages.
const (
	activeFont      = 5
	activeContents1 = 6
	activeContents2 = 7
	activeLaunch    = 8
	activeWidget    = 9
	activeChainLink = 10
	activeScript    = 11
	activeURI       = 12
	activeOutline   = 13
	activeOutlines  = 14
)

// ActiveContent is a two-page document ("<tag> p1", "<tag> p2") whose
// retained content carries actions that run code next to safe ones: a Launch
// link with a mixed Next array, page-open JavaScript followed by a GoTo, a text
// field widget with a keystroke script, a link whose GoTo leads through a long
// chain of scripts to a URI, and an outline item with a Launch action.
func ActiveContent(tag string) *Doc {
	goTo := func(page int) string { return fmt.Sprintf("<< /S /GoTo /D [%s /Fit] >>", ref(page)) }
	// Use more consecutive action dictionaries than the document has xref entries.
	scriptChain := strings.Repeat("<< /S /JavaScript /JS () /Next ", 20) + ref(activeURI) + strings.Repeat(" >>", 20)
	return objectTable{
		catalogObject: catalogBody(fmt.Sprintf(" /AcroForm << /Fields [%s] /DA (/Helv 0 Tf 0 g) /DR << /Font << /Helv %s >> >> >>"+
			" /Outlines %s", ref(activeWidget), ref(activeFont), ref(activeOutlines))),
		pageTreeObject: twoPageTree(),
		firstPage: pageBody(letterBox, activeFont, activeContents1, fmt.Sprintf(
			" /AA << /O << /S /JavaScript /JS (app.alert\\(1\\)) /Next %s >> >> /Annots [%s %s %s]",
			goTo(secondPage), ref(activeLaunch), ref(activeWidget), ref(activeChainLink))),
		secondPage:      pageBody(letterBox, activeFont, activeContents2, ""),
		activeFont:      body(helvetica),
		activeContents1: stream("", marker(tag+" p1")),
		activeContents2: stream("", marker(tag+" p2")),
		activeLaunch: body("<< /Type /Annot /Subtype /Link /Rect [50 500 150 520] /Border [0 0 0]"+
			" /A << /S /Launch /F (calc.exe) /Next [<< /S /JavaScript /JS (event.rc = true;) >> %s] >> >>", goTo(secondPage)),
		activeWidget: body("<< /Type /Annot /Subtype /Widget /FT /Tx /T (name) /V (x) /Rect [50 300 200 320] /P %s /F 4"+
			" /AA << /K << /S /JavaScript /JS (event.rc = true;) >> >> >>", ref(firstPage)),
		activeChainLink: body("<< /Type /Annot /Subtype /Link /Rect [50 400 150 420] /Border [0 0 0] /A << /S /GoTo /D [%s /Fit] /Next %s >> >>",
			ref(secondPage), ref(activeScript)),
		activeScript:   body("%s", scriptChain),
		activeURI:      body("<< /S /URI /URI (https://example.com/) >>"),
		activeOutline:  body("<< /Title (Run) /Parent %s /A << /S /Launch /F (calc.exe) >> >>", ref(activeOutlines)),
		activeOutlines: body("<< /Type /Outlines /First %s /Last %s /Count 1 >>", ref(activeOutline), ref(activeOutline)),
	}.document(version17)
}
