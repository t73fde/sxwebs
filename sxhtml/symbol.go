//-----------------------------------------------------------------------------
// Copyright (c) 2026-present Detlef Stern
//
// This file is part of sxwebs.
//
// sxwebs is licensed under the latest version of the EUPL // (European Union
// Public License). Please see file LICENSE.txt for your rights and obligations
// under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2026-present Detlef Stern
//-----------------------------------------------------------------------------

package sxhtml

import "t73f.de/r/sx"

// MakeSymbol creates a symbol to be used for HTML purposes.
func MakeSymbol(s string) *sx.Symbol {
	return sx.MakeSymbol(s)
}

// Names for special symbols.
const (
	nameCDATA         = "@C"
	nameNoEscape      = "@H"
	nameListSplice    = "@L"
	nameInlineComment = "@@"
	nameBlockComment  = "@@@"
	nameDoctype       = "@@@@"
)

// Special symbols.
var (
	SymCDATA         = MakeSymbol(nameCDATA)
	SymNoEscape      = MakeSymbol(nameNoEscape)
	SymListSplice    = MakeSymbol(nameListSplice)
	SymInlineComment = MakeSymbol(nameInlineComment)
	SymBlockComment  = MakeSymbol(nameBlockComment)
	SymDoctype       = MakeSymbol(nameDoctype)
)

// HTML tags as symbols.
var (
	SymBody   = MakeSymbol("body")
	SymHTML   = MakeSymbol("HTML")
	SymHead   = MakeSymbol("head")
	SymLink   = MakeSymbol("link")
	SymMeta   = MakeSymbol("meta")
	SymScript = MakeSymbol("script")
	SymTitle  = MakeSymbol("title")

	SymA          = MakeSymbol("a")
	SymARTICLE    = MakeSymbol("article")
	SymASIDE      = MakeSymbol("aside")
	SymB          = MakeSymbol("b")
	SymBLOCKQUOTE = MakeSymbol("blockquote")
	SymBR         = MakeSymbol("br")
	SymCITE       = MakeSymbol("cite")
	SymCODE       = MakeSymbol("code")
	SymDD         = MakeSymbol("dd")
	SymDEL        = MakeSymbol("del")
	SymDETAILS    = MakeSymbol("details")
	SymDIV        = MakeSymbol("div")
	SymDL         = MakeSymbol("dl")
	SymDT         = MakeSymbol("dt")
	SymEM         = MakeSymbol("em")
	SymEMBED      = MakeSymbol("embed")
	SymFOOTER     = MakeSymbol("footer")
	SymFORM       = MakeSymbol("form")
	SymH1         = MakeSymbol("h1")
	SymH2         = MakeSymbol("h2")
	SymH3         = MakeSymbol("h3")
	SymH4         = MakeSymbol("h4")
	SymH5         = MakeSymbol("h5")
	SymH6         = MakeSymbol("h6")
	SymHEADER     = MakeSymbol("header")
	SymHGROUP     = MakeSymbol("hgroup")
	SymHR         = MakeSymbol("hr")
	SymI          = MakeSymbol("i")
	SymIMG        = MakeSymbol("img")
	SymINPUT      = MakeSymbol("input")
	SymINS        = MakeSymbol("ins")
	SymKBD        = MakeSymbol("kbd")
	SymLI         = MakeSymbol("li")
	SymMAIN       = MakeSymbol("main")
	SymMARK       = MakeSymbol("mark")
	SymOL         = MakeSymbol("ol")
	SymP          = MakeSymbol("p")
	SymPRE        = MakeSymbol("pre")
	SymS          = MakeSymbol("s")
	SymSAMP       = MakeSymbol("samp")
	SymSECTION    = MakeSymbol("section")
	SymSMALL      = MakeSymbol("small")
	SymSPAN       = MakeSymbol("span")
	SymSTRONG     = MakeSymbol("strong")
	SymSUB        = MakeSymbol("sub")
	SymSUMMRAY    = MakeSymbol("summary")
	SymSUP        = MakeSymbol("sup")
	SymTABLE      = MakeSymbol("table")
	SymTBODY      = MakeSymbol("tbody")
	SymTD         = MakeSymbol("td")
	SymTH         = MakeSymbol("th")
	SymTHEAD      = MakeSymbol("thead")
	SymTIME       = MakeSymbol("time")
	SymTR         = MakeSymbol("tr")
	SymUL         = MakeSymbol("ul")

	SymAttrCharset  = MakeSymbol("charset")
	SymAttrClass    = MakeSymbol("class")
	SymAttrContent  = MakeSymbol("content")
	SymAttrDatetime = MakeSymbol("datetime")
	SymAttrHref     = MakeSymbol("href")
	SymAttrID       = MakeSymbol("id")
	SymAttrLang     = MakeSymbol("lang")
	SymAttrName     = MakeSymbol("name")
	SymAttrOpen     = MakeSymbol("open")
	SymAttrRel      = MakeSymbol("rel")
	SymAttrRole     = MakeSymbol("role")
	SymAttrSrc      = MakeSymbol("src")
	SymAttrStyle    = MakeSymbol("style")
	SymAttrTarget   = MakeSymbol("target")
	SymAttrTitle    = MakeSymbol("title")
	SymAttrType     = MakeSymbol("type")
	SymAttrValue    = MakeSymbol("value")
)
