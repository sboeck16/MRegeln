package cmd

import (
	"errors"
	"html"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

const (
	alchTableFile = "Alchemie2/Zutaten.md"
)

var (
	alch2Cmd = &cobra.Command{
		Use:   "alch2",
		Short: "Werkzeuge zum Umgang mit Alchemie",
		Long:  "Stellt Kommandos für den Umgang mit Alchemie bereit.",
	}

	alch2CalcCmd = &cobra.Command{
		Use:   "calc",
		Short: "Berechnet das Ergebnis einer Alchemistischen Prozedur.",
		Long: "Berechnet das Ergebnis einer Alchemisten Prozedur. " +
			"Die Substanzen werden als kommaseparierte Liste übergeben." +
			"Bei unbekannten Substanzen wird abgebrochen.",
		Run: calcAlchemic,
	}

	alch2SearchCmd = &cobra.Command{
		Use:   "search",
		Short: "Versucht die besten Rezepte für den Effekt zu finden.",
		Long: "Versucht die besten Rezepte für den angegebenen Effekt zu " +
			"finden. Effekt als kommaseparierte Liste angeben!",
		Run: searchAlchemicEffect,
	}

	alch2SheetCmd = &cobra.Command{
		Use:   "sheet",
		Short: "Generiert die leere Alchemie-Zutaten-Tabelle.",
		Long:  "Generiert die leere Alchemie-Zutaten-Tabelle.",
		Run:   printAlchIngredientSheet,
	}

	alch2ConducMode   bool
	alch2AllowDouble  bool
	alch2SearchDepth  int
	alch2EmptyRecipes int
	alch2MaxHTMLSize  int

	alch2MaxDiff  int
	alch2MinDiff  int
	alch2MaxCrit  int
	alch2MinCrit  int
	alch2MaxStr   int
	alch2MinStr   int
	alch2MaxPrice int
	alch2MinPrice int

	alch2SortString string

	ingredientsData  = map[string]*IngrDescr{}
	ingredientsStart = []*IngrDescr{}
	ingredientsAdd   = []*IngrDescr{}

	recipeList = RecipeSearchList{}

	// parse regex, used for alch2
	tableHead = regexp.MustCompile(`^\s*\|\s*[Ss]ubstanz\s*\|`)
	tableDiff = regexp.MustCompile(`^\s*\|-[|-]+\s*$`)
	tableBody = regexp.MustCompile(
		`^\s*\|\s*(.*?)\s*\|\s*(.*?)\s*\|\s*(.*?)\s*\|`)
)

func init() {
	rootCmd.AddCommand(alch2Cmd)
	alch2Cmd.AddCommand(alch2CalcCmd)
	alch2Cmd.AddCommand(alch2SearchCmd)
	alch2Cmd.AddCommand(alch2SheetCmd)

	alch2Cmd.PersistentFlags().IntVarP(&alch2EmptyRecipes, "emptyRecipes", "",
		20, "Anzahl Einträge für das Alchemieblatt.")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MaxHTMLSize, "maxHTMLSize", "",
		100, "Anzahl Einträge für das Ergebnis html.")

	alch2Cmd.PersistentFlags().BoolVarP(&alch2ConducMode, "conduc", "o", false,
		"Ermöglicht den CONDUC Modus aus alchemistischen Wegen.")
	alch2Cmd.PersistentFlags().BoolVarP(&alch2AllowDouble, "allowdouble", "a",
		false, "Ermöglicht das mehrmalige Verwenden von Zutaten/Prozeduren")

	alch2Cmd.PersistentFlags().IntVarP(&alch2SearchDepth, "maxDepth", "m", 4,
		"Maximale Suchtiefe für Rezepte (zählt Zusätze)")
	alch2Cmd.PersistentFlags().StringVarP(&alch2SortString, "sortStr", "s",
		"zpdS", "Sortieralgo")

	alch2Cmd.PersistentFlags().IntVarP(&alch2MaxDiff, "maxDifficulty", "D", -1,
		"maximale Schwierigkeit für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MinDiff, "minDifficulty", "d", -1,
		"minimale Schwierigkeit für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MaxCrit, "maxCrit", "C", -1,
		"maximale Kritikalität für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MinCrit, "minCrit", "c", -1,
		"minimale Kritikalität für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MaxStr, "maxES", "E", -1,
		"maximale Stärke für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MinStr, "minES", "e", -1,
		"minimale Stärke für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MaxPrice, "maxPrice", "P", -1,
		"maximaler Preis für Rezepte")
	alch2Cmd.PersistentFlags().IntVarP(&alch2MinPrice, "minprice", "p", -1,
		"minimaler Preis für Rezepte")

	// prepare data from text file
	parseAlchIngredients()
}

// used for testing
func printAlchIngredientSheet(_ *cobra.Command, _ []string) {
	/*
		r, e := calcIngredients([]string{"Alkohol", "Honiggras"})
		deb(e)
		deb(r)
		r2, _ := calcSymbols("w>>ovvo")
		r2.difficulty = calcDifficulty(r2.alchString)
		deb(r2)
	*/

	st := time.Now()
	iterate := addAddsDepths([][]int{}, 4)
	deb(time.Since(st), len(iterate))
}

func calcAlchemic(_ *cobra.Command, args []string) {

	ingrs := cleanArgsToUpper(args)
	recipe, err := calcIngredients(ingrs)
	if checkErr(err) {
		return
	}
	deb(recipe)
}

func searchAlchemicEffect(_ *cobra.Command, args []string) {
	toBeSearched, err := getBlankRecipeFromArgs(args)
	if checkErr(err) {
		return
	}

	s := time.Now()
	searchForBlank(toBeSearched, alch2SearchDepth)
	deb(time.Since(s))

	recipeList.filterRecipes()

	// filterNoDouble()

	deb(len(recipeList.recipes))

	recipeList.Sort(alch2SortString)

	os.WriteFile("searchhtml.html", []byte(recipeList.GetHTMLTable()), 0664)

	/*
		best := &AlchRecipe{}
		mult := 1
		if toBeSearched.anMode {
			mult = -1
		}
		for _, r := range recipeList.recipes {
			if best.strength < r.strength*mult {
				best = r
			} else if best.strength == r.strength*mult && best.difficulty > r.difficulty {
				best = r
			}
		}
	*/
}

////////////////////////////////////////////////////////////////////////////////
//								Parsing
////////////////////////////////////////////////////////////////////////////////

// put in global and use it on init
func parseAlchIngredients() {
	raw, _ := os.ReadFile(alchTableFile)

	tableCount := 0

	for _, line := range strings.Split(string(raw), "\n") {

		if line == "" || tableHead.MatchString(line) {
			continue
		} else if tableDiff.MatchString(line) {
			tableCount++
			continue
		}

		matches := tableBody.FindStringSubmatch(line)
		if len(matches) < 4 {
			continue
		}

		price, errPr := strconv.Atoi(matches[2])
		if checkErr(errPr) {
			deb("-- zutaten line, price error: " + line)
			continue
		}

		newIngr := &IngrDescr{
			difficulty: calcDifficulty(matches[3]),
			cost:       price,
			symbols:    matches[3],
			name:       matches[1],
		}

		ingredientsData[strings.ToUpper(matches[1])] = newIngr

		if tableCount == 1 {
			ingredientsStart = append(ingredientsStart, newIngr)
		} else {
			ingredientsAdd = append(ingredientsAdd, newIngr)
		}

	}
}

func calcDifficulty(s string) int {
	base := len(s)

	for i := 0; i < len(s); i++ {
		w := s[i : i+1]
		switch w {
		case "@":
			base++
		case "~":
			base -= 3
		}
	}

	return base
}

////////////////////////////////////////////////////////////////////////////////
//								Calculating
////////////////////////////////////////////////////////////////////////////////

func calcIngredients(ingrs []string) (*AlchRecipe, error) {

	symbols := ""
	price := 0
	diff := 0
	for _, ingr := range ingrs {
		if val, ok := ingredientsData[ingr]; ok {
			symbols += val.symbols
			price += val.cost
			diff += val.difficulty
		} else {
			return nil, errors.New("unknown ingredient: " + ingr)
		}
	}

	recipe, err := calcSymbols(symbols)
	if err != nil {
		return nil, err
	}

	recipe.price = price
	recipe.ingredients = ingrs
	recipe.difficulty = diff
	return recipe, nil
}

func calcSymbols(symbols string) (*AlchRecipe, error) {

	if len(symbols) < 2 {
		return nil, errors.New("empty symbol calculation")
	}

	field, ok := startPos[symbols[0:1]]
	if !ok {
		return nil, errors.New("unknown start for " + symbols)
	}

	recipe := &AlchRecipe{
		alchString: symbols,
	}
	recipe.AddField(field)
	var nextField *MapField
	lastSymbol := ""

	for i := 1; i < len(symbols); i++ {
		sym := symbols[i : i+1]
		nextField = field

		switch sym {
		case "+":
			recipe.strength++
		case "-":
			recipe.strength--
		case "o":
			if !field.StopOnPass {
				if lastSymbol != "o" {
					recipe.AddField(field)
				} else {
					recipe.critPoints++
				}
			}
		case "E":
			recipe.colorWords = append(recipe.colorWords, ebor)
			recipe.strength++
		case "W":
			recipe.colorWords = append(recipe.colorWords, waku)
			recipe.strength++
		case "F":
			recipe.colorWords = append(recipe.colorWords, flam)
			recipe.strength++
		case "L":
			recipe.colorWords = append(recipe.colorWords, litax)
			recipe.strength++
		case "N":
			recipe.colorWords = append(recipe.colorWords, nox)
			recipe.strength++
		case "M":
			recipe.colorWords = append(recipe.colorWords, magi)
			recipe.strength++
		case "P":
			recipe.colorWords = append(recipe.colorWords, prix)
			recipe.strength++
		case "<":
			nextField = field.ConnUS
		case ">":
			nextField = field.ConnDS
		case "^":
			nextField = field.ConnUp
		case "v":
			nextField = field.ConnDown
		}

		lastSymbol = sym

		if nextField == nil {
			recipe.critPoints++
		} else if nextField != field {
			field = nextField
			if field.StopOnPass {
				recipe.AddField(field)
			}
		}
	}

	return recipe, nil
}

////////////////////////////////////////////////////////////////////////////////
//								SEARCHING
////////////////////////////////////////////////////////////////////////////////

type RecipeSearchList struct {
	recipes []*AlchRecipe
	lock    sync.RWMutex
}

func (rsl *RecipeSearchList) addRecipe(r *AlchRecipe) {
	rsl.lock.Lock()
	defer rsl.lock.Unlock()
	rsl.recipes = append(rsl.recipes, r)
}

func addAddsDepths(ids [][]int, maxdepth int) [][]int {
	if maxdepth == 0 {
		return ids
	}

	if len(ids) == 0 {
		for ind := range ingredientsAdd {
			ids = append(ids, []int{ind})
		}
	} else {
		for _, id := range ids {
			for ind := range ingredientsAdd {
				newInd := []int{}
				for _, single := range id {
					newInd = append(newInd, single)
				}
				newInd = append(newInd, ind)
				ids = append(ids, newInd)
			}
		}
	}
	return addAddsDepths(ids, maxdepth-1)
}

func getBlankRecipeFromArgs(args []string) (*AlchRecipe, error) {
	// can be optimized, but does not need it now
	ret := &AlchRecipe{}
	runes := cleanArgsToUpper(args)
	for _, word := range runes {
		runeID, ok := runeStrToID[word]
		if !ok {
			return nil, errors.New("unknown rune: " + word)
		}
		if runeID == an {
			ret.anMode = true
			continue
		}
		if runeID == censa {
			ret.IsCensa = true
			continue
		}
		if runeID&isStart > 0 {
			ret.startWords = append(ret.startWords, runeID)
		} else if runeID&isForm > 0 {
			ret.formWords = append(ret.formWords, runeID)
		} else if runeID&isColor > 0 {
			ret.colorWords = append(ret.colorWords, runeID)
		} else if runeID&isEnd > 0 {
			ret.endWords = append(ret.endWords, runeID)
		}
	}
	return ret, nil
}

func searchForBlank(blank *AlchRecipe, addDepths int) {
	iterateAdds := addAddsDepths([][]int{}, addDepths)

	wait := sync.WaitGroup{}
	for i := range ingredientsStart {
		wait.Add(1)
		go func(ind int) {
			searchWithStart(blank, ind, iterateAdds)
			wait.Done()
		}(i)
	}
	wait.Wait()

}

func searchWithStart(blank *AlchRecipe, startInd int, iterate [][]int) {
	stIngr := ingredientsStart[startInd]
	stSym := stIngr.symbols
	esMult := 1
	if blank.anMode {
		esMult = -1
	}
	for _, ingrIndizes := range iterate {
		symbols := stSym
		for _, ingrInd := range ingrIndizes {
			symbols += ingredientsAdd[ingrInd].symbols
		}
		toCheck, err := calcSymbols(symbols)
		if checkErr(err) {
			continue
		}
		if toCheck.strength*esMult > 0 && recipesEqualWords(blank, toCheck) {
			toCheck.difficulty = calcDifficulty(symbols)
			toCheck.ingredients = append(toCheck.ingredients, stIngr.name)
			for _, ingrInd := range ingrIndizes {
				toCheck.ingredients = append(
					toCheck.ingredients, ingredientsAdd[ingrInd].name)
				toCheck.price += ingredientsAdd[ingrInd].cost
			}

			recipeList.addRecipe(toCheck)
		}
	}
}

////////////////////////////////////////////////////////////////////////////////
//								Search Result Displaying
////////////////////////////////////////////////////////////////////////////////

func (rsl *RecipeSearchList) filterRecipes() {
	if len(rsl.recipes) == 0 {
		return
	}
	anMode := rsl.recipes[0].anMode || rsl.recipes[0].strength < 0
	if !alch2AllowDouble {
		rsl.filterNoDouble()
	}
	rsl.FilterMaxES(alch2MaxStr, anMode)
	rsl.FilterMinES(alch2MinStr, anMode)
	rsl.FilterMaxDiff(alch2MaxDiff)
	rsl.FilterMinDiff(alch2MinDiff)
	rsl.FilterMaxK(alch2MaxCrit)
	rsl.FilterMinK(alch2MinCrit)
	rsl.FilterMaxP(alch2MaxPrice)
	rsl.FilterMinP(alch2MinPrice)
}

func (rsl *RecipeSearchList) filterNoDouble() {
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		found := map[string]bool{}
		add := true
		for _, ingr := range recipe.ingredients {
			if _, ok := found[ingr]; ok {
				add = false
			}
			found[ingr] = true
		}
		if add {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMaxDiff(d int) {
	if d < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.difficulty <= d {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMinDiff(d int) {
	if d < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.difficulty >= d {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMinES(e int, anMode bool) {
	if e < 0 {
		return
	}
	mult := 1
	if anMode {
		mult = -1
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.strength*mult >= e {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMaxES(e int, anMode bool) {
	if e < 0 {
		return
	}
	mult := 1
	if anMode {
		mult = -1
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.strength*mult <= e {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMinK(k int) {
	if k < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.critPoints >= k {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMaxK(k int) {
	if k < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.critPoints <= k {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMinP(p int) {
	if p < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.price >= p {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) FilterMaxP(p int) {
	if p < 0 {
		return
	}
	new := []*AlchRecipe{}
	for _, recipe := range rsl.recipes {
		if recipe.price <= p {
			new = append(new, recipe)
		}
	}
	rsl.recipes = new
}

func (rsl *RecipeSearchList) GetHTMLTable() string {
	if len(rsl.recipes) == 0 {
		return ""
	}
	runes := strings.Join(
		getAllStringsForRunes(rsl.recipes[0].getAllWordID()), ",")

	ret := "<style>\n"
	ret += "th, td {\n"
	ret += "    border: 1px solid;\n"
	ret += "}\n"
	ret += "tr:nth-child(even) {\n"
	ret += "    background-color: #e0e0e0\n"
	ret += "}\n"
	ret += "</style>"

	ret += "<h3>" + runes + `</h3><br><table id="recipeTable">` + "\n"

	// head
	ret += "<thead><tr><th>ES</th>"
	ret += "<th>Diff</th>"
	ret += "<th>K</th>"
	ret += "<th>Price</th>"
	ret += "<th>Zutaten</th>"
	ret += "<th>Symbols</th>"
	ret += "</tr></thead>\n"

	// body
	ret += "<tbody>"
	for i, recipe := range rsl.recipes {
		if i >= alch2MaxHTMLSize {
			break
		}
		symbols := html.EscapeString(recipe.alchString)
		ret += "<tr>"
		ret += "<td>" + strconv.Itoa(recipe.strength) + "</td>"
		ret += "<td>" + strconv.Itoa(recipe.difficulty+10) + "</td>"
		ret += "<td>" + strconv.Itoa(recipe.critPoints) + "</td>"
		ret += "<td>" + strconv.Itoa(recipe.price) + "</td>"
		ret += "<td>" + strings.Join(recipe.ingredients, ",") + "</td>"
		ret += "<td>" + symbols + "</td>"
		ret += "</tr>\n"
	}

	ret += "</tbody></table>"

	return ret
}

func (rsl *RecipeSearchList) Sort(by string) {
	for i := 0; i < len(by); i++ {
		sf := by[i : i+1]
		// symbol s as fallback
		sfunc := func(i, j int) bool {
			return rsl.recipes[i].strength < rsl.recipes[j].strength
		}

		switch sf {
		case "S":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].strength > rsl.recipes[j].strength
			}
		case "p":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].price < rsl.recipes[j].price
			}
		case "P":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].price > rsl.recipes[j].price
			}
		case "d":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].difficulty < rsl.recipes[j].difficulty
			}
		case "D":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].difficulty > rsl.recipes[j].difficulty
			}
		case "c":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].critPoints < rsl.recipes[j].critPoints
			}
		case "C":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].critPoints > rsl.recipes[j].critPoints
			}
		case "z":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].alchString[0] < rsl.recipes[j].alchString[0]
			}
		case "Z":
			sfunc = func(i, j int) bool {
				return rsl.recipes[i].alchString[0] > rsl.recipes[j].alchString[0]
			}
		}

		sort.Slice(rsl.recipes, sfunc)
	}
}

////////////////////////////////////////////////////////////////////////////////
//								UTIL
////////////////////////////////////////////////////////////////////////////////

func recipesEqualWords(r1, r2 *AlchRecipe) bool {
	// maybe recherche a direct return? does early or work?
	if !equalIntArrs(r1.startWords, r2.startWords) ||
		!equalIntArrs(r1.formWords, r2.formWords) ||
		!equalIntArrs(r1.colorWords, r2.colorWords) ||
		!equalIntArrs(r1.endWords, r2.endWords) ||
		r1.IsCensa != r2.IsCensa {

		return false
	}

	return true
}

func cleanArgsToUpper(args []string) []string {
	ret := []string{}
	for _, arg := range args {
		for _, word := range strings.Split(arg, ",") {
			word = strings.TrimSpace(word)
			word = strings.ToUpper(word)
			ret = append(ret, word)
		}
	}
	return ret
}

func equalIntArrs(i1, i2 []int) bool {
	if len(i1) != len(i2) {
		return false
	}

	sort.Ints(i1)
	sort.Ints(i2)
	for i, v := range i1 {
		if i2[i] != v {
			return false
		}
	}

	return true
}
