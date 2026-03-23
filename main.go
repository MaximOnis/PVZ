package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"os"
	"strconv"
)

var pw1Tpl = template.Must(template.ParseFiles("pw1_templates/index.html"))
var pw2Tpl = template.Must(template.ParseFiles("pw2_templates/index.html"))
var pw3Tpl = template.Must(template.ParseFiles("pw3_templates/index.html"))
var pw4Tpl = template.Must(template.ParseFiles("pw4_templates/index.html"))
var pw5Tpl = template.Must(template.ParseFiles("pw5_templates/index.html"))
var pw6Tpl = template.Must(template.ParseFiles("pw6_templates/calculator.html"))

func pw1Page(w http.ResponseWriter, r *http.Request) {
	pw1Tpl.Execute(w, nil)
}

func pw2Page(w http.ResponseWriter, r *http.Request) {
	pw2Tpl.Execute(w, nil)
}

func pw3Page(w http.ResponseWriter, r *http.Request) {
	pw3Tpl.Execute(w, nil)
}

func pw4Page(w http.ResponseWriter, r *http.Request) {
	pw4Tpl.Execute(w, nil)
}

func pw5Page(w http.ResponseWriter, r *http.Request) {
	pw5Tpl.Execute(w, nil)
}

func pw6Page(w http.ResponseWriter, r *http.Request) {
	pw6Tpl.Execute(w, nil)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	pw2Tpl.Execute(w, nil)
}

func pw1Calc1(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	HPStr := r.FormValue("HP")
	HP, _ := strconv.ParseFloat(HPStr, 64)

	CPStr := r.FormValue("CP")
	CP, _ := strconv.ParseFloat(CPStr, 64)

	SPStr := r.FormValue("SP")
	SP, _ := strconv.ParseFloat(SPStr, 64)

	NPStr := r.FormValue("NP")
	NP, _ := strconv.ParseFloat(NPStr, 64)

	OPStr := r.FormValue("OP")
	OP, _ := strconv.ParseFloat(OPStr, 64)

	WPStr := r.FormValue("WP")
	WP, _ := strconv.ParseFloat(WPStr, 64)

	APStr := r.FormValue("AP")
	AP, _ := strconv.ParseFloat(APStr, 64)

	KPC := 100 / (100 - WP)
	KPG := 100 / (100 - WP - AP)

	HC := HP * KPC
	CC := CP * KPC
	SC := SP * KPC
	NC := NP * KPC
	OC := OP * KPC
	AC := AP * KPC

	HG := HP * KPG
	CG := CP * KPG
	SG := SP * KPG
	NG := NP * KPG
	OG := OP * KPG

	QPH := (339*CP + 1030*HP - 108.8*(OP-SP) - 25*WP) / 1000
	QCH := (QPH + 0.025*WP) * KPC
	QGH := (QPH + 0.025*WP) * KPG

	dict_C := map[string]float64{
		"HC": round(HC),
		"CC": round(CC),
		"SC": round(SC),
		"NC": round(NC),
		"OC": round(OC),
		"AC": round(AC),
	}

	dict_G := map[string]float64{
		"HG": round(HG),
		"CG": round(CG),
		"SG": round(SG),
		"NG": round(NG),
		"OG": round(OG),
	}

	dict_Q := map[string]float64{
		"QPH": round(QPH),
		"QCH": round(QCH),
		"QGH": round(QGH),
	}

	data1 := map[string]interface{}{
		"dict_C": dict_C,
		"dict_G": dict_G,
		"dict_Q": dict_Q,
	}

	pw1Tpl.Execute(w, data1)
}

func pw1Calc2(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	CStr := r.FormValue("C")
	C, _ := strconv.ParseFloat(CStr, 64)

	HStr := r.FormValue("H")
	H, _ := strconv.ParseFloat(HStr, 64)

	SStr := r.FormValue("S")
	S, _ := strconv.ParseFloat(SStr, 64)

	OStr := r.FormValue("O")
	O, _ := strconv.ParseFloat(OStr, 64)

	VStr := r.FormValue("V")
	V, _ := strconv.ParseFloat(VStr, 64)

	WStr := r.FormValue("W")
	W, _ := strconv.ParseFloat(WStr, 64)

	AStr := r.FormValue("A")
	A, _ := strconv.ParseFloat(AStr, 64)

	QStr := r.FormValue("Q")
	Q, _ := strconv.ParseFloat(QStr, 64)

	C_percent := C * (100 - 2 - 0.15) / 100
	H_percent := H * (100 - 2 - 0.15) / 100
	O_percent := O * (100 - 2 - 0.15) / 100
	S_percent := S * (100 - 2 - 0.15) / 100
	A_percent := A * (100 - 2 - 0.15) / 100
	V_percent := V * (100 - 2 - 0.15) / 100

	QP := Q*(100-W-A_percent)/100 - 0.025*W

	data2 := map[string]float64{
		"CP": round(C_percent),
		"HP": round(H_percent),
		"OP": round(O_percent),
		"SP": round(S_percent),
		"AP": round(A_percent),
		"VP": round(V_percent),
		"W":  W,
		"QP": round(QP),
	}

	pw1Tpl.Execute(w, data2)
}

func pw2Calc(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	coalStr := r.FormValue("coal")
	coal, _ := strconv.ParseFloat(coalStr, 64)

	gasStr := r.FormValue("gas")
	gas, _ := strconv.ParseFloat(gasStr, 64)

	oilStr := r.FormValue("oil")
	oil, _ := strconv.ParseFloat(oilStr, 64)

	coalB := math.Pow(10, -6) * 150 * 20.47 * coal
	oilB := math.Pow(10, -6) * 0.57 * 39.48 * oil
	gasB := 0 * gas

	all := coalB + oilB

	data := map[string]float64{
		"coal": math.Round(coalB*100) / 100,
		"oil":  math.Round(oilB*100) / 100,
		"gas":  gasB,
		"all":  math.Round(all*100) / 100,
	}

	pw2Tpl.Execute(w, data)
}

func pw3Calc(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	powerStr := r.FormValue("power")
	power, _ := strconv.ParseFloat(powerStr, 64)

	start_deviationStr := r.FormValue("start_deviation")
	start_deviation, _ := strconv.ParseFloat(start_deviationStr, 64)

	new_deviationStr := r.FormValue("new_deviation")
	new_deviation, _ := strconv.ParseFloat(new_deviationStr, 64)

	priceStr := r.FormValue("price")
	price, _ := strconv.ParseFloat(priceStr, 64)

	start_res := calc_props(power, start_deviation, price)
	new_res := calc_props(power, new_deviation, price)

	data := map[string]interface{}{
		"start_res": start_res,
		"new_res":   new_res,
	}

	pw3Tpl.Execute(w, data)
}

func pw4Calc(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// #1

	UStr := r.FormValue("U")
	U, _ := strconv.ParseFloat(UStr, 64)

	IStr := r.FormValue("I")
	I, _ := strconv.ParseFloat(IStr, 64)

	timeStr := r.FormValue("time")
	time, _ := strconv.ParseFloat(timeStr, 64)

	powerTpStr := r.FormValue("powerTp")
	powerTp, _ := strconv.ParseFloat(powerTpStr, 64)

	SmStr := r.FormValue("Sm")
	Sm, _ := strconv.ParseFloat(SmStr, 64)

	TmStr := r.FormValue("Tm")
	Tm, _ := strconv.ParseFloat(TmStr, 64)

	// #2

	powerKzStr := r.FormValue("powerKz")
	powerKz, _ := strconv.ParseFloat(powerKzStr, 64)

	midUStr := r.FormValue("midU")
	midU, _ := strconv.ParseFloat(midUStr, 64)

	shortUStr := r.FormValue("shortU")
	shortU, _ := strconv.ParseFloat(shortUStr, 64)

	SStr := r.FormValue("S")
	S, _ := strconv.ParseFloat(SStr, 64)

	// #3

	normRStr := r.FormValue("normR")
	normR, _ := strconv.ParseFloat(normRStr, 64)

	normXStr := r.FormValue("normX")
	normX, _ := strconv.ParseFloat(normXStr, 64)

	minRStr := r.FormValue("minR")
	minR, _ := strconv.ParseFloat(minRStr, 64)

	minXStr := r.FormValue("minX")
	minX, _ := strconv.ParseFloat(minXStr, 64)

	first_res := calc_task1(U, I, time, powerTp, Sm, Tm)
	second_res := calc_task2(powerKz, midU, shortU, S)
	third_res := calc_task3(normR, normX, minR, minX, S)

	data := map[string]interface{}{
		"first_res":  first_res,
		"second_res": second_res,
		"third_res":  third_res,
	}

	pw4Tpl.Execute(w, data)
}

func pw5Calc(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/pw5", http.StatusSeeOther)
		return
	}

	components := []string{
		r.FormValue("select1"),
		r.FormValue("select2"),
		r.FormValue("select3"),
		r.FormValue("select4"),
		r.FormValue("select5"),
		r.FormValue("select6"),
		r.FormValue("select7"),
		r.FormValue("select8"),
	}

	lines := []string{
		r.FormValue("line1"),
		r.FormValue("len1"),
		r.FormValue("line2"),
		r.FormValue("len2"),
	}

	num := r.FormValue("num")

	prices := []string{
		r.FormValue("cost1"),
		r.FormValue("cost2"),
	}

	// видаляємо пусті components (аналог filter(None, components))
	filteredComponents := []string{}
	for _, c := range components {
		if c != "" {
			filteredComponents = append(filteredComponents, c)
		}
	}

	result := ""

	if len(filteredComponents) > 0 ||
		(lines[0] != "" && lines[1] != "") ||
		(lines[2] != "" && lines[3] != "") ||
		num != "" {

		firstArg := calcAll(filteredComponents, lines, num)
		result = firstArg
	}

	if prices[0] != "" && prices[1] != "" {

		secondArg := calcCost(prices)
		result += secondArg
	}

	data := map[string]interface{}{
		"result": result,
	}

	pw5Tpl.Execute(w, data)
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func pw6Calc(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/pw6", http.StatusSeeOther)
		return
	}

	nu, _ := strconv.ParseFloat(r.FormValue("nu"), 64)
	cos, _ := strconv.ParseFloat(r.FormValue("cos"), 64)
	U, _ := strconv.ParseFloat(r.FormValue("U"), 64)

	a := calcDeviceUp(
		nu, cos, U,
		parseFloat(r.FormValue("0n")),
		parseFloat(r.FormValue("0PH")),
		parseFloat(r.FormValue("0KB")),
		parseFloat(r.FormValue("0tg")),
	)

	b := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("1n")),
		parseFloat(r.FormValue("1PH")),
		parseFloat(r.FormValue("1KB")),
		parseFloat(r.FormValue("1tg")),
	)

	c := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("2n")),
		parseFloat(r.FormValue("2PH")),
		parseFloat(r.FormValue("2KB")),
		parseFloat(r.FormValue("2tg")),
	)

	d := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("3n")),
		parseFloat(r.FormValue("3PH")),
		parseFloat(r.FormValue("3KB")),
		parseFloat(r.FormValue("3tg")),
	)

	e := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("4n")),
		parseFloat(r.FormValue("4PH")),
		parseFloat(r.FormValue("4KB")),
		parseFloat(r.FormValue("4tg")),
	)

	f := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("5n")),
		parseFloat(r.FormValue("5PH")),
		parseFloat(r.FormValue("5KB")),
		parseFloat(r.FormValue("5tg")),
	)

	g := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("6n")),
		parseFloat(r.FormValue("6PH")),
		parseFloat(r.FormValue("6KB")),
		parseFloat(r.FormValue("6tg")),
	)

	h := calcDeviceUp(nu, cos, U,
		parseFloat(r.FormValue("7n")),
		parseFloat(r.FormValue("7PH")),
		parseFloat(r.FormValue("7KB")),
		parseFloat(r.FormValue("7tg")),
	)

	allProps := calcAllUp(a, b, c, d, e, f, g, h, U)

	i := calcDeviceUp(
		nu, cos, U,
		parseFloat(r.FormValue("8n")),
		parseFloat(r.FormValue("8PH")),
		parseFloat(r.FormValue("8KB")),
		parseFloat(r.FormValue("8tg")),
	)

	j := calcDeviceDown(
		nu, cos, U,
		parseFloat(r.FormValue("9n")),
		parseFloat(r.FormValue("9PH")),
		parseFloat(r.FormValue("9KB")),
	)

	totalN := parseFloat(r.FormValue("total_n"))
	totalNPH := parseFloat(r.FormValue("total_nPH"))
	totalNPHKB := parseFloat(r.FormValue("total_nPHKB"))
	totalNPHKBtg := parseFloat(r.FormValue("total_nPHKBtg"))
	totalNPHq := parseFloat(r.FormValue("total_nPHq"))

	totalResult := calcTotal(totalN, totalNPH, totalNPHKB, totalNPHKBtg, totalNPHq, U)

	data := map[string]interface{}{
		"a":         a,
		"b":         b,
		"c":         c,
		"d":         d,
		"e":         e,
		"f":         f,
		"g":         g,
		"h":         h,
		"i":         i,
		"j":         j,
		"all_props": allProps,
		"total":     totalResult,
	}

	pw6Tpl.Execute(w, data)
}

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	mux := http.NewServeMux()

	// калькулятор
	mux.HandleFunc("/", pw2Page)
	mux.HandleFunc("/pw1", pw1Page)
	mux.HandleFunc("/pw2", pw2Page)
	mux.HandleFunc("/pw3", pw3Page)
	mux.HandleFunc("/pw4", pw4Page)
	mux.HandleFunc("/pw5", pw5Page)
	mux.HandleFunc("/pw6", pw6Page)

	mux.HandleFunc("/pw1/calc1", pw1Calc1)
	mux.HandleFunc("/pw1/calc2", pw1Calc2)
	mux.HandleFunc("/pw2/calc", pw2Calc)
	mux.HandleFunc("/pw3/calc", pw3Calc)
	mux.HandleFunc("/pw4/calc", pw4Calc)
	mux.HandleFunc("/pw5/calc", pw5Calc)
	mux.HandleFunc("/pw6/calc", pw6Calc)

	fmt.Println("Server started at http://localhost:" + port)

	http.ListenAndServe(":"+port, mux)
}
