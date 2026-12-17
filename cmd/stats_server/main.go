package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"time"

	bu "github.com/ojsung/basic_stats_calculator/pkg/bigutils"
	"github.com/ojsung/basic_stats_calculator/pkg/calculator"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

var formTmpl = template.Must(template.ParseFS(templateFS, "templates/base.html", "templates/form.html"))

var cdfTmpl = template.Must(template.ParseFS(templateFS, "templates/base.html", "templates/cdf.html"))

var pvalueTmpl = template.Must(template.ParseFS(templateFS, "templates/base.html", "templates/pvalue.html"))

type formData struct {
	P, N, K   string
	Error     string
	Result    string
	Pct       string
	ActiveTab string
}

type termRow struct {
	K           string
	Probability string
	Cumulative  string
}

// A 10,000-row table is about 1 MB of HTML; a million rows would be 80 MB, more than a browser handles comfortably.
const maxTableRows = 10_000

type cdfData struct {
	P, N, K       string
	Error         string
	Cumulative    string
	CumulativePct string
	Terms         []termRow
	TableOmitted  bool
	ActiveTab     string
}

type pvalueData struct {
	P, N, K   string
	Tail      string
	Error     string
	PValue    string
	PValuePct string
	ActiveTab string
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	formTmpl.Execute(w, formData{ActiveTab: "binomial"}) //nolint:errcheck
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		formTmpl.Execute(w, formData{Error: "Could not parse form.", ActiveTab: "binomial"}) //nolint:errcheck
		return
	}
	d := formData{P: r.FormValue("p"), N: r.FormValue("n"), K: r.FormValue("k"), ActiveTab: "binomial"}
	p, ok := new(big.Float).SetString(d.P)
	if !ok {
		d.Error = "Invalid value for p — must be a decimal number between 0 and 1."
		formTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	n, err := strconv.ParseInt(d.N, 10, 64)
	if err != nil {
		d.Error = "Invalid value for n — must be a whole number."
		formTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	k, err := strconv.ParseInt(d.K, 10, 64)
	if err != nil {
		d.Error = "Invalid value for k — must be a whole number."
		formTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	result, calcErr := calculator.CalculateBinomialProbability(p, n, k)
	if calcErr != nil {
		d.Error = calcErr.Error()
		formTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	pctFloat := bu.PrecFloat().Mul(&result, big.NewFloat(100))
	d.Result = bu.ToStr(&result, 10)
	d.Pct = bu.ToStr(pctFloat, 4)
	formTmpl.Execute(w, d) //nolint:errcheck
}

func cdfFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cdfTmpl.Execute(w, cdfData{ActiveTab: "cdf"}) //nolint:errcheck
}

func cdfCalculateHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		cdfTmpl.Execute(w, cdfData{Error: "Could not parse form.", ActiveTab: "cdf"}) //nolint:errcheck
		return
	}
	d := cdfData{P: r.FormValue("p"), N: r.FormValue("n"), K: r.FormValue("k"), ActiveTab: "cdf"}
	p, ok := new(big.Float).SetString(d.P)
	if !ok {
		d.Error = "Invalid value for p — must be a decimal number between 0 and 1."
		cdfTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	n, err := strconv.ParseInt(d.N, 10, 64)
	if err != nil {
		d.Error = "Invalid value for n — must be a whole number."
		cdfTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	k, err := strconv.ParseInt(d.K, 10, 64)
	if err != nil {
		d.Error = "Invalid value for k — must be a whole number."
		cdfTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	cumulative, terms, calcErr := calculator.CumulativeBinomialProbability(p, n, k)
	if calcErr != nil {
		d.Error = calcErr.Error()
		cdfTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	pctFloat := new(big.Float).Mul(&cumulative, big.NewFloat(100))
	d.Cumulative = bu.ToStr(&cumulative, 10)
	d.CumulativePct = bu.ToStr(pctFloat, 4)
	if len(terms) > maxTableRows {
		d.TableOmitted = true
		cdfTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	runningSum := bu.PrecFloat().SetInt64(0)
	d.Terms = make([]termRow, len(terms))
	for i, term := range terms {
		prob := new(big.Float).Copy(&term)
		runningSum.Add(runningSum, prob)
		d.Terms[i] = termRow{
			K:           strconv.FormatInt(int64(i), 10),
			Probability: bu.ToStr(prob, 6),
			Cumulative:  bu.ToStr(runningSum, 6),
		}
	}
	cdfTmpl.Execute(w, d) //nolint:errcheck
}

func pvalueFormHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pvalueTmpl.Execute(w, pvalueData{ActiveTab: "pvalue"}) //nolint:errcheck
}

func pvalueCalculateHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		pvalueTmpl.Execute(w, pvalueData{Error: "Could not parse form.", ActiveTab: "pvalue"}) //nolint:errcheck
		return
	}
	d := pvalueData{
		P: r.FormValue("p"), N: r.FormValue("n"), K: r.FormValue("k"),
		Tail: r.FormValue("tail"), ActiveTab: "pvalue",
	}
	if d.Tail == "" {
		d.Tail = "two"
	}
	p, ok := new(big.Float).SetString(d.P)
	if !ok {
		d.Error = "Invalid value for p — must be a decimal number between 0 and 1."
		pvalueTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	n, err := strconv.ParseInt(d.N, 10, 64)
	if err != nil {
		d.Error = "Invalid value for n — must be a whole number."
		pvalueTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	k, err := strconv.ParseInt(d.K, 10, 64)
	if err != nil {
		d.Error = "Invalid value for k — must be a whole number."
		pvalueTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	pval, calcErr := calculator.BinomialPValue(p, n, k, d.Tail)
	if calcErr != nil {
		d.Error = calcErr.Error()
		pvalueTmpl.Execute(w, d) //nolint:errcheck
		return
	}
	pctFloat := bu.PrecFloat().Mul(&pval, big.NewFloat(100))
	d.PValue = bu.ToStr(&pval, 10)
	d.PValuePct = bu.ToStr(pctFloat, 4)
	pvalueTmpl.Execute(w, d) //nolint:errcheck
}

// Every calculation is capped well under a second, so this only trips if something is badly wrong; it keeps a visitor's
// wait inside 10 s either way.
const calculationTimeout = 10 * time.Second

// The forms only send p, n, k and a tail, so 4 KB is generous.
const maxBodyBytes = 4 << 10

func newHandler() http.Handler {
	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))
	mux.HandleFunc("/{$}", formHandler)
	mux.HandleFunc("/calculate", calculateHandler)
	mux.HandleFunc("/cdf", cdfFormHandler)
	mux.HandleFunc("/cdf/calculate", cdfCalculateHandler)
	mux.HandleFunc("/pvalue", pvalueFormHandler)
	mux.HandleFunc("/pvalue/calculate", pvalueCalculateHandler)
	return withLimits(mux, calculationTimeout)
}

func withLimits(next http.Handler, timeout time.Duration) http.Handler {
	limited := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
	return http.TimeoutHandler(limited, timeout, "The calculation took too long.")
}

func newServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      calculationTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Listening on :%s\n", port)
	if err := newServer(":" + port).ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
