package cmd

import (
	"strconv"
	"strings"
)

const (
	isStart   = 256
	isForm    = 512
	isColor   = 1024
	isEnd     = 2048
	alchSigns = 4096

	// Rune start // special
	_ = isStart + iota
	ort
	obsek
	an
	vas
	divin
	censa

	// Rune form
	_ = isForm + iota
	scien
	syma
	aum
	ur
	tel
	lep
	mutar

	// rune color
	_ = isColor + iota
	magi
	prix
	nox
	flam
	waku
	litax
	ebor
	mani
	mort
	ferrum
	sicr
	gladi
	fera
	flora
	humi
	anima
	tora
	hora

	// rune end
	_ = isEnd + iota
	leko
	konfar
	koniu

	// alch signs
	_        = 4096 + iota
	incrES   // +
	decrES   // -
	flipES   // /
	critical // k
)

var (
	runeIDToString = map[int]string{
		obsek: "OBSEK",
		ort:   "ORT",
		an:    "AN",
		vas:   "VAS",
		divin: "DIVIN",
		censa: "CENSA",

		scien: "SCIEN",
		syma:  "SYMA",
		aum:   "AUM",
		ur:    "UR",
		tel:   "TEL",
		lep:   "LEP",
		mutar: "MUTAR",

		magi:   "MAGI",
		prix:   "PRIX",
		nox:    "NOX",
		flam:   "FLAM",
		waku:   "WAKU",
		litax:  "LITAX",
		ebor:   "EBOR",
		mani:   "MANI",
		mort:   "MORT",
		ferrum: "FERRUM",
		sicr:   "SICR",
		fera:   "FERA",
		flora:  "FLORA",
		humi:   "HUMI",
		anima:  "ANIMA",
		tora:   "TORA",
		hora:   "HORA",

		leko:   "LEKO",
		konfar: "KONFAR",
		koniu:  "KONIU",
	}

	runeStrToID = map[string]int{}

	unknownID = "err unknown!!"
)

func init() {
	// reverse rune strings and ids
	for id, str := range runeIDToString {
		runeStrToID[str] = id
	}
}

func getStringForRune(id int) string {
	if val, ok := runeIDToString[id]; ok {
		return val
	}
	return unknownID
}

func getAllStringsForRunes(ids []int) []string {
	ret := []string{}
	for _, id := range ids {
		ret = append(ret, getStringForRune(id))
	}
	return ret
}

////////////////////////////////////////////////////////////////////////////////
//								Struct
////////////////////////////////////////////////////////////////////////////////

/*
IngrDescr describes an ingredient that is read by textfile
*/
type IngrDescr struct {
	difficulty int
	cost       int
	symbols    string
	name       string
	id         int
}

/*
AlchRecipe descripes a complete alchemistic recipe
*/
type AlchRecipe struct {
	ingredients []string
	alchString  string
	startWords  []int
	formWords   []int
	colorWords  []int
	endWords    []int
	strength    int
	difficulty  int
	price       int
	critPoints  int
	IsCensa     bool
	anMode      bool
}

func (ar *AlchRecipe) String() string {
	ret := "--------------\n"
	ret += "Rezept für: " + strings.Join(ar.ingredients, ",") + "\n"
	ret += "Symbol: " + ar.alchString + "\n"
	if ar.IsCensa {
		ret += "CENSA aktiv\n"
	}
	ret += "--------------\n"
	str := ar.strength
	if ar.anMode || ar.strength < 0 {
		ret += "AN aktiv\n"
		str *= -1
	}
	allWords := ar.getAllWordID()
	ret += " -> " + strings.Join(getAllStringsForRunes(allWords), ",") + "\n"
	ret += "--------------\n"
	ret += "Effektstärke:  " + strconv.Itoa(str) + "\n"
	ret += "--------------\n"
	ret += "Schwierigkeit: " + strconv.Itoa(ar.difficulty) + " / "
	ret += strconv.Itoa(ar.difficulty+10) + "\n"
	ret += "Kritikalitätspunkte:  " + strconv.Itoa(ar.critPoints) + " / "
	ret += strconv.Itoa(ar.critPoints*2+10) + "\n"
	ret += "--------------\n"
	ret += "Preis: " + strconv.Itoa(ar.price) + "\n"
	return ret
}

func (ar *AlchRecipe) getAllWordID() []int {
	allWords := []int{}
	allWords = append(allWords, ar.startWords...)
	allWords = append(allWords, ar.formWords...)
	allWords = append(allWords, ar.colorWords...)
	allWords = append(allWords, ar.endWords...)
	return allWords
}

func (ar *AlchRecipe) AddField(f *MapField) {
	if f.RuneID != 0 {
		if f.RuneID&isStart > 0 {
			ar.startWords = append(ar.startWords, f.RuneID)
		} else if f.RuneID&isForm > 0 {
			ar.formWords = append(ar.formWords, f.RuneID)
		} else if f.RuneID&isColor > 0 {
			ar.colorWords = append(ar.colorWords, f.RuneID)
			// add ES to color words
			if ar.colorWords[0] == f.RuneID {
				if ar.strength < 0 {
					ar.strength--
				} else {
					ar.strength++
				}
			}
		} else if f.RuneID&isEnd > 0 {
			ar.endWords = append(ar.endWords, f.RuneID)
		}
	}
	if f.AddSign == incrES {
		ar.strength++
	} else if f.AddSign == decrES {
		ar.strength--
	} else if f.AddSign == flipES {
		ar.strength *= -1
	} else if f.AddSign == critical {
		ar.critPoints++
	}
	ar.IsCensa = ar.IsCensa || f.IsCensa
}

// MapField descripe a field of the Alchemic Map
type MapField struct {
	// connection
	ConnDS   *MapField // < Downstream !!!
	ConnUS   *MapField // > Upstream !!!!
	ConnUp   *MapField
	ConnDown *MapField

	// set on "!"
	StopOnPass bool
	// RuneID for which rune this field holds (maybe an array?)
	RuneID int
	// AddSign are signs that are added
	AddSign int
	// IsCensa flag
	IsCensa bool
}

////////////////////////////////////////////////////////////////////////////////
// 								DEFINITION / DATA
////////////////////////////////////////////////////////////////////////////////

// row1 is top row, reading direction! row first with letter r
// in row column is counted, with letter c, reading direction!
// -- m -- is the main in the middle, the delta -- d -- starts with MAGI in r3
// -- t -- tower
// -- v -- village
// -- f -- forest
// -- s -- special fields, no row or column possible

var (
	startPos = map[string]*MapField{
		"a": vr1c1,
		"h": fr6c1,
		"l": mr1c2,
		"w": mr2c10,
		"s": mr6c11,
		"b": vr3c1,
		"t": fr4c5,
		"v": tr2c1,
	}

	// VILLAGE
	// -------
	vr1c1 = &MapField{ // 'a' start
	}
	vr2c1 = &MapField{
		RuneID: aum,
	}
	vr2c2 = &MapField{
		RuneID: flam,
	}
	vr2c3 = &MapField{
		RuneID: syma,
	}
	vr3c1 = &MapField{ // start 'b'
		RuneID: humi,
	}
	vr3c2 = &MapField{
		RuneID: sicr,
	}
	vr3c3 = &MapField{
		RuneID: ferrum,
	}
	vr3c4 = &MapField{
		RuneID: gladi,
	}
	vr3c5 = &MapField{
		RuneID: mani,
	}
	vr4c1 = &MapField{
		RuneID: obsek,
	}
	vr4c2 = &MapField{
		RuneID: waku,
	}
	vr4c3 = &MapField{
		RuneID: ur,
	}

	// Tower
	// -----

	tr1c1 = &MapField{
		RuneID: ferrum,
	}
	tr1c2 = &MapField{
		RuneID: scien,
	}
	tr2c1 = &MapField{}
	tr2c2 = &MapField{
		RuneID: magi,
	}
	tr2c3 = &MapField{
		RuneID: konfar,
	}
	tr3c1 = &MapField{
		RuneID: syma,
	}
	tr3c2 = &MapField{
		RuneID: ur,
	}

	// Forest
	// ------

	fr1c1 = &MapField{
		AddSign:    incrES,
		StopOnPass: true,
	}
	fr2c1 = &MapField{
		RuneID: mani,
	}
	fr2c2 = &MapField{
		RuneID: mutar,
	}
	fr3c1 = &MapField{
		RuneID: mort,
	}
	fr3c2 = &MapField{
		AddSign: incrES,
	}
	fr3c3 = &MapField{
		RuneID: scien,
	}
	fr4c1 = &MapField{
		RuneID: flora,
	}
	fr4c2 = &MapField{
		AddSign: flipES,
	}
	fr4c3 = &MapField{
		RuneID: anima,
	}
	fr4c4 = &MapField{
		AddSign: incrES,
	}
	fr4c5 = &MapField{
		RuneID: fera,
	}
	fr5c1 = &MapField{
		RuneID: ebor,
	}
	fr5c2 = &MapField{
		RuneID: litax,
	}
	fr5c3 = &MapField{
		AddSign: incrES,
	}
	fr5c4 = &MapField{}
	fr6c1 = &MapField{ // start 'h'
	}

	// main
	// ----

	mr1c1 = &MapField{
		RuneID: tora,
	}
	mr1c2 = &MapField{ // start 'l'
	}
	mr2c1 = &MapField{}
	mr2c2 = &MapField{}
	mr2c3 = &MapField{
		AddSign: incrES,
	}
	mr2c4 = &MapField{
		RuneID: flam,
	}
	mr2c5 = &MapField{
		RuneID: nox,
	}
	mr2c6 = &MapField{}
	mr2c7 = &MapField{
		AddSign: decrES,
	}
	mr2c8 = &MapField{
		RuneID: konfar,
	}
	mr2c9 = &MapField{
		AddSign: incrES,
	}
	mr2c10 = &MapField{ // start 'w'
	}
	mr2c11 = &MapField{
		RuneID: scien,
	}
	mr2c12 = &MapField{
		RuneID: flam,
	}

	mr3c1 = &MapField{}
	mr3c2 = &MapField{
		AddSign: incrES,
	}
	mr3c3 = &MapField{
		RuneID: waku,
	}
	mr3c4 = &MapField{}
	mr3c5 = &MapField{
		AddSign: decrES,
	}
	mr3c6 = &MapField{
		RuneID: flam,
	}
	mr3c7 = &MapField{
		RuneID: prix,
	}
	mr3c8 = &MapField{
		AddSign: incrES,
	}
	mr3c9 = &MapField{
		RuneID: mani,
	}
	mr3c10 = &MapField{
		RuneID: litax,
	}

	mr4c1 = &MapField{}
	mr4c2 = &MapField{
		RuneID: konfar,
	}
	mr4c3 = &MapField{
		AddSign:    flipES,
		StopOnPass: true,
	}
	mr4c4 = &MapField{
		RuneID: ebor,
	}
	mr4c5 = &MapField{
		RuneID: magi,
	}
	mr4c6 = &MapField{
		RuneID: litax,
	}
	mr4c7 = &MapField{
		AddSign:    flipES,
		StopOnPass: true,
	}
	mr4c8 = &MapField{
		AddSign: incrES,
	}
	mr4c9 = &MapField{
		AddSign: incrES,
	}

	mr5c1 = &MapField{}
	mr5c2 = &MapField{
		AddSign: decrES,
	}
	mr5c3 = &MapField{
		RuneID: litax,
	}
	mr5c4 = &MapField{}
	mr5c5 = &MapField{
		AddSign: incrES,
	}
	mr5c6 = &MapField{
		RuneID: waku,
	}
	mr5c7 = &MapField{
		RuneID: nox,
	}
	mr5c8 = &MapField{
		AddSign: decrES,
	}
	mr5c9 = &MapField{
		RuneID: mort,
	}
	mr5c10 = &MapField{
		RuneID: waku,
	}

	mr6c1 = &MapField{}
	mr6c2 = &MapField{}
	mr6c3 = &MapField{
		AddSign: decrES,
	}
	mr6c4 = &MapField{
		RuneID: ebor,
	}
	mr6c5 = &MapField{
		RuneID: prix,
	}
	mr6c6 = &MapField{}
	mr6c7 = &MapField{
		AddSign: incrES,
	}
	mr6c8 = &MapField{}
	mr6c9 = &MapField{
		AddSign: decrES,
	}
	mr6c10 = &MapField{ // start 's'
	}
	mr6c11 = &MapField{}
	mr6c12 = &MapField{
		RuneID: ebor,
	}

	mr7c1 = &MapField{
		RuneID: hora,
	}
	mr7c2 = &MapField{}
	mr7c3 = &MapField{}

	// -- delta --
	// ------------

	dr1c1 = &MapField{}
	dr1c2 = &MapField{}

	dr2c1 = &MapField{}
	dr2c2 = &MapField{}
	dr2c3 = &MapField{}
	dr2c4 = &MapField{}

	dr3c1 = &MapField{
		IsCensa: true,
	}
	dr3c2 = &MapField{
		StopOnPass: true,
		AddSign:    flipES,
	}
	dr3c3 = &MapField{
		RuneID: leko,
	}
	dr3c4 = &MapField{
		RuneID: magi,
	}

	dr4c1 = &MapField{}
	dr4c2 = &MapField{}
	dr4c3 = &MapField{}
	dr4c4 = &MapField{}

	dr5c1 = &MapField{}
	dr5c2 = &MapField{}

	// -- special --
	// -------------

	sr1c1 = &MapField{
		AddSign:    critical,
		StopOnPass: true,
	}
	sr2c1 = &MapField{
		AddSign:    critical,
		StopOnPass: true,
	}
	sr2c2 = &MapField{}
	sr3c1 = &MapField{
		AddSign:    critical,
		StopOnPass: true,
	}
	sr3c2 = &MapField{}

	mountDivin = &MapField{
		RuneID: divin,
	}
	theSun = &MapField{
		IsCensa: true,
		RuneID:  prix,
	}
	theBinding = &MapField{
		IsCensa: true,
		RuneID:  konfar,
	}
	theStar = &MapField{
		IsCensa: true,
		RuneID:  magi,
	}
	theVortex = &MapField{
		IsCensa: true,
		RuneID:  leko,
	}
	theVoid = &MapField{
		IsCensa: true,
		RuneID:  prix,
	}
)

func init() {
	// tower
	// -----
	tr1c1.ConnDown = tr2c2
	tr1c1.ConnDS = tr1c2

	tr2c2.ConnUS = tr1c1
	tr2c2.ConnDown = tr2c3

	tr2c1.ConnDS = tr2c2
	tr2c1.ConnDown = tr3c1
	tr2c1.ConnUp = tr1c1

	tr2c2.ConnDS = tr2c3
	tr2c2.ConnUS = tr2c1
	tr2c2.ConnUp = tr1c2
	tr2c2.ConnDown = tr3c2

	tr2c3.ConnUS = tr2c2
	tr2c3.ConnDS = vr3c2

	tr3c1.ConnUp = tr2c2
	tr3c1.ConnDS = tr3c2

	tr3c2.ConnUS = tr3c1
	tr3c2.ConnUp = tr2c3

	// village
	// -------
	vr1c1.ConnDown = vr2c3

	vr2c1.ConnDS = vr2c2
	vr2c1.ConnDown = vr3c3

	vr2c2.ConnDS = vr2c3
	vr2c2.ConnUS = vr2c1
	vr2c2.ConnUp = vr1c1
	vr2c2.ConnDown = vr3c4

	vr2c3.ConnUS = vr2c2
	vr2c3.ConnDown = vr3c5

	vr3c1.ConnUS = sr3c1
	vr3c1.ConnDS = vr3c2

	vr3c2.ConnDS = vr3c3
	vr3c2.ConnUS = vr3c1
	vr3c2.ConnUp = vr2c1
	vr3c2.ConnDown = vr4c1

	vr3c3.ConnDS = vr3c4
	vr3c3.ConnUS = vr3c2
	vr3c3.ConnUp = vr2c2
	vr3c3.ConnDown = vr4c2

	vr3c4.ConnDS = vr3c5
	vr3c4.ConnUS = vr3c3
	vr3c4.ConnUp = vr2c3
	vr3c4.ConnDown = vr4c3

	vr3c5.ConnDS = mr2c10
	vr3c5.ConnUS = vr3c4

	vr4c1.ConnDS = vr4c2
	vr4c1.ConnUp = vr3c3

	vr4c2.ConnDS = vr4c3
	vr4c2.ConnUS = vr4c1
	vr4c2.ConnUp = vr3c4

	vr4c3.ConnUS = vr4c2
	vr4c3.ConnUp = vr3c5

	// forest
	// ------

	fr1c1.ConnUS = mr7c3
	fr1c1.ConnDown = fr2c1

	fr2c1.ConnUS = fr2c2
	fr2c1.ConnDown = fr3c1

	fr2c2.ConnDS = fr2c1
	fr2c2.ConnDown = fr3c2
	fr2c2.ConnUp = fr1c1

	fr3c1.ConnUS = fr3c2
	fr3c1.ConnDown = fr4c2

	fr3c2.ConnDS = fr3c1
	fr3c2.ConnUS = fr3c3
	fr3c2.ConnUp = fr2c1
	fr3c2.ConnDown = fr4c3

	fr3c3.ConnDS = fr3c2
	fr3c3.ConnUp = fr2c2
	fr3c3.ConnDown = fr4c4

	fr4c1.ConnUS = fr4c2
	fr4c1.ConnDS = mr7c2

	fr4c2.ConnDS = fr4c1
	fr4c2.ConnUS = fr4c3
	fr4c2.ConnDown = fr5c1

	fr4c3.ConnDS = fr4c2
	fr4c3.ConnUS = fr4c4
	fr4c3.ConnUp = fr3c1
	fr4c3.ConnDown = fr5c2

	fr4c4.ConnDS = fr4c3
	fr4c4.ConnUS = fr4c5
	fr4c4.ConnUp = fr3c2
	fr4c4.ConnDown = fr5c3

	fr4c5.ConnDS = fr4c4
	fr4c5.ConnUp = fr3c3
	fr4c5.ConnDown = fr5c4

	fr5c1.ConnUS = fr5c2
	fr5c1.ConnUp = fr4c1

	fr5c2.ConnDS = fr5c1
	fr5c2.ConnUS = fr5c3
	fr5c2.ConnUp = fr4c2
	fr5c2.ConnDown = fr6c1

	fr5c3.ConnDS = fr5c2
	fr5c3.ConnUS = fr5c4
	fr5c3.ConnUp = fr4c3

	fr5c4.ConnDS = fr5c3
	fr5c4.ConnUp = fr4c4

	fr6c1.ConnUp = fr5c1

	// -- main --
	// ----------

	mr1c2.ConnDown = mr2c5

	mr2c1.ConnUS = mr2c2
	mr2c1.ConnUp = mr1c1
	mr2c1.ConnDown = dr1c1

	mr2c2.ConnDS = mr2c1
	mr2c2.ConnUS = mr2c3
	mr2c2.ConnDown = dr1c2

	mr2c3.ConnDS = mr2c2
	mr2c3.ConnUS = mr2c4
	mr2c3.ConnDown = mr3c1

	mr2c4.ConnDS = mr2c3
	mr2c4.ConnUS = mr2c5
	mr2c4.ConnDown = mr3c2

	mr2c5.ConnDS = mr2c4
	mr2c5.ConnUS = mr2c6
	mr2c5.ConnDown = mr3c3

	mr2c6.ConnDS = mr2c5
	mr2c6.ConnUS = mr2c7
	mr2c6.ConnDown = mr3c4
	mr2c6.ConnUp = mr1c2

	mr2c7.ConnDS = mr2c6
	mr2c7.ConnUS = mr2c8
	mr2c7.ConnDown = mr3c5

	mr2c8.ConnDS = mr2c7
	mr2c8.ConnUS = mr2c9
	mr2c8.ConnDown = mr3c6

	mr2c9.ConnDS = mr2c8
	mr2c9.ConnUS = mr2c10
	mr2c9.ConnDown = mr3c7

	mr2c10.ConnDS = mr2c9
	mr2c10.ConnUS = mr2c11
	mr2c10.ConnDown = mr3c8

	mr2c11.ConnDS = mr2c10
	mr2c11.ConnUS = mr2c12
	mr2c11.ConnDown = mr3c9

	mr2c12.ConnDS = mr2c11
	mr2c12.ConnUS = theSun
	mr2c12.ConnDown = mr3c10

	mr3c1.ConnUS = mr3c2
	mr3c1.ConnUp = mr2c2

	mr3c2.ConnUS = mr3c3
	mr3c2.ConnDS = mr3c1
	mr3c2.ConnUp = mr2c3
	mr3c2.ConnDown = dr3c4

	mr3c3.ConnUS = mr3c4
	mr3c3.ConnDS = mr3c2
	mr3c3.ConnUp = mr2c4
	mr3c3.ConnDown = mr4c1

	mr3c4.ConnUS = mr3c5
	mr3c4.ConnDS = mr3c3
	mr3c4.ConnUp = mr2c5
	mr3c4.ConnDown = mr4c2

	mr3c5.ConnUS = mr3c6
	mr3c5.ConnDS = mr3c4
	mr3c5.ConnUp = mr2c6
	mr3c5.ConnDown = mr4c3

	mr3c6.ConnUS = mr3c7
	mr3c6.ConnDS = mr3c5
	mr3c6.ConnUp = mr2c7
	mr3c6.ConnDown = mr4c4

	mr3c7.ConnUS = mr3c8
	mr3c7.ConnDS = mr3c6
	mr3c7.ConnUp = mr2c8
	mr3c7.ConnDown = mr4c5

	mr3c8.ConnUS = mr3c9
	mr3c8.ConnDS = mr3c7
	mr3c8.ConnUp = mr2c9
	mr3c8.ConnDown = mr4c6

	mr3c9.ConnUS = mr3c10
	mr3c9.ConnDS = mr3c8
	mr3c9.ConnUp = mr2c10
	mr3c9.ConnDown = mr4c7

	mr3c10.ConnUS = theBinding
	mr3c10.ConnDS = mr3c9
	mr3c10.ConnUp = mr2c11
	mr3c10.ConnDown = mr4c8

	mr4c1.ConnDS = dr3c4
	mr4c1.ConnUS = mr4c2
	mr4c1.ConnUp = mr3c2
	mr4c1.ConnDown = mr5c2

	mr4c2.ConnDS = mr4c1
	mr4c2.ConnUS = mr4c3
	mr4c2.ConnUp = mr3c3
	mr4c2.ConnDown = mr5c3

	mr4c3.ConnDS = mr4c2
	mr4c3.ConnUS = mr4c4
	mr4c3.ConnUp = mr3c4
	mr4c3.ConnDown = mr5c4

	mr4c4.ConnDS = mr4c3
	mr4c4.ConnUS = mr4c5
	mr4c4.ConnUp = mr3c5
	mr4c4.ConnDown = mr5c5

	mr4c5.ConnDS = mr4c4
	mr4c5.ConnUS = mr4c6
	mr4c5.ConnUp = mr3c6
	mr4c5.ConnDown = mr5c6

	mr4c6.ConnDS = mr4c5
	mr4c6.ConnUS = mr4c7
	mr4c6.ConnUp = mr3c7
	mr4c6.ConnDown = mr5c7

	mr4c7.ConnDS = mr4c6
	mr4c7.ConnUS = mr4c8
	mr4c7.ConnUp = mr3c8
	mr4c7.ConnDown = mr5c8

	mr4c8.ConnDS = mr4c7
	mr4c8.ConnUS = mr4c9
	mr4c8.ConnUp = mr3c9
	mr4c8.ConnDown = mr5c9

	mr4c9.ConnDS = mr4c8
	mr4c9.ConnUS = theStar
	mr4c9.ConnUp = mr3c10
	mr4c9.ConnDown = mr5c10

	mr5c1.ConnUS = mr5c2
	mr5c1.ConnDown = mr6c2

	mr5c2.ConnDS = mr5c1
	mr5c2.ConnUS = mr5c3
	mr5c2.ConnUp = dr3c4
	mr5c2.ConnDown = mr6c3

	mr5c3.ConnDS = mr5c2
	mr5c3.ConnUS = mr5c4
	mr5c3.ConnUp = mr4c1
	mr5c3.ConnDown = mr6c4

	mr5c4.ConnDS = mr5c3
	mr5c4.ConnUS = mr5c5
	mr5c4.ConnUp = mr4c2
	mr5c4.ConnDown = mr6c5

	mr5c5.ConnDS = mr5c4
	mr5c5.ConnUS = mr5c6
	mr5c5.ConnUp = mr4c3
	mr5c5.ConnDown = mr6c6

	mr5c6.ConnDS = mr5c5
	mr5c6.ConnUS = mr5c7
	mr5c6.ConnUp = mr4c4
	mr5c6.ConnDown = mr6c7

	mr5c7.ConnDS = mr5c6
	mr5c7.ConnUS = mr5c8
	mr5c7.ConnUp = mr4c5
	mr5c7.ConnDown = mr6c8

	mr5c8.ConnDS = mr5c7
	mr5c8.ConnUS = mr5c9
	mr5c8.ConnUp = mr4c6
	mr5c8.ConnDown = mr6c9

	mr5c9.ConnDS = mr5c8
	mr5c9.ConnUS = mr5c10
	mr5c9.ConnUp = mr4c7
	mr5c9.ConnDown = mr6c10

	mr5c10.ConnDS = mr5c9
	mr5c10.ConnUS = theVortex
	mr5c10.ConnUp = mr4c8
	mr5c10.ConnDown = mr6c11

	mr6c1.ConnUS = mr6c2
	mr6c1.ConnUp = dr5c1
	mr6c1.ConnDown = mr7c1

	mr6c2.ConnDS = mr6c1
	mr6c2.ConnUS = mr6c3
	mr6c2.ConnUp = dr5c2

	mr6c3.ConnDS = mr6c2
	mr6c3.ConnUS = mr6c4
	mr6c3.ConnUp = mr5c1

	mr6c4.ConnDS = mr6c3
	mr6c4.ConnUS = mr6c5
	mr6c4.ConnUp = mr5c2

	mr6c5.ConnDS = mr6c4
	mr6c5.ConnUS = mr6c6
	mr6c5.ConnUp = mr5c3

	mr6c6.ConnDS = mr6c5
	mr6c6.ConnUS = mr6c7
	mr6c6.ConnUp = mr5c4
	mr6c6.ConnDown = mr7c2

	mr6c7.ConnDS = mr6c6
	mr6c7.ConnUS = mr6c8
	mr6c7.ConnUp = mr5c5

	mr6c8.ConnDS = mr6c7
	mr6c8.ConnUS = mr6c9
	mr6c8.ConnUp = mr5c6

	mr6c9.ConnDS = mr6c8
	mr6c9.ConnUS = mr6c10
	mr6c9.ConnUp = mr5c7

	mr6c10.ConnDS = mr6c9
	mr6c10.ConnUS = mr6c11
	mr6c10.ConnUp = mr5c8

	mr6c11.ConnDS = mr6c10
	mr6c11.ConnUS = mr6c12
	mr6c11.ConnUp = mr5c9
	mr6c11.ConnDown = mr7c3

	mr6c12.ConnDS = mr6c11
	mr6c12.ConnUS = theVoid
	mr6c12.ConnUp = mr5c10

	mr7c2.ConnUp = mr6c5

	mr7c3.ConnUp = mr6c10

	// -- delta --
	// -----------

	dr1c1.ConnUS = dr1c2
	dr1c1.ConnDown = dr2c1

	dr1c2.ConnDS = dr1c1
	dr1c2.ConnDown = dr2c2

	dr2c1.ConnUS = dr2c2

	dr2c2.ConnDS = dr2c1
	dr2c2.ConnUS = dr2c3
	dr2c2.ConnUp = dr1c1
	dr2c2.ConnDown = dr3c1

	dr2c3.ConnDS = dr2c2
	dr2c3.ConnUS = dr2c4
	dr2c3.ConnUp = dr1c2
	dr2c3.ConnDown = dr3c2

	dr2c4.ConnDS = dr2c3
	dr2c4.ConnDown = dr3c3

	dr3c1.ConnUS = dr3c2
	dr3c1.ConnUp = dr2c1
	dr3c1.ConnDown = dr4c1

	dr3c2.ConnDS = dr3c1
	dr3c2.ConnUS = dr3c3
	dr3c2.ConnUp = dr2c2
	dr3c2.ConnDown = dr4c2

	dr3c3.ConnDS = dr3c2
	dr3c3.ConnUS = dr3c4
	dr3c3.ConnUp = dr2c3
	dr3c3.ConnDown = dr4c3

	dr3c4.ConnDS = dr3c3
	dr3c4.ConnUS = mr4c1
	dr3c4.ConnUp = dr2c4
	dr3c4.ConnDown = dr4c4

	dr4c1.ConnUS = dr4c2

	dr4c2.ConnDS = dr4c1
	dr4c2.ConnUS = dr4c3
	dr4c2.ConnUp = dr3c1
	dr4c2.ConnDown = dr5c1

	dr4c3.ConnDS = dr4c2
	dr4c3.ConnUS = dr4c4
	dr4c3.ConnUp = dr3c2
	dr4c3.ConnDown = dr5c2

	dr4c4.ConnDS = dr4c3
	dr4c4.ConnUp = dr3c3

	// -- special --
	sr1c1.ConnUS = mountDivin
	sr1c1.ConnDown = sr2c1

	sr2c1.ConnDown = sr3c1
	sr2c1.ConnUS = sr2c2

	sr2c2.ConnDS = sr2c1
	sr2c2.ConnUp = sr1c1
	sr2c2.ConnDown = sr3c2

	sr3c1.ConnUS = sr3c2
	sr3c1.ConnDS = vr3c1

	sr3c2.ConnDS = sr3c1
	sr3c2.ConnUp = sr2c1
	/*
		dr4c2.ConnDS =
		dr4c2.ConnUS =
		dr4c2.ConnUp =
		dr4c2.ConnDown =
	*/
}
