package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestFormHandler_GET_renders_form(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	formHandler(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Result().StatusCode)
	}
	if !strings.Contains(w.Body.String(), "Binomial Probability Calculator") {
		t.Error("expected title in body")
	}
	if !strings.Contains(w.Body.String(), `href="/cdf"`) {
		t.Error("expected CDF tab link in body")
	}
	if !strings.Contains(w.Body.String(), `href="/pvalue"`) {
		t.Error("expected p-value tab link in body")
	}
}

func TestCalculateHandler_valid_input_shows_result_and_preserves_form(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"10"}, "k": {"3"}}
	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	calculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "0.1171875") {
		t.Errorf("expected result in body, got:\n%s", body)
	}
	if !strings.Contains(body, `value="0.5"`) {
		t.Errorf("expected p pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="10"`) {
		t.Errorf("expected n pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="3"`) {
		t.Errorf("expected k pre-filled, got:\n%s", body)
	}
}

func TestCalculateHandler_invalid_p_shows_error_and_preserves_form(t *testing.T) {
	form := url.Values{"p": {"abc"}, "n": {"10"}, "k": {"3"}}
	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	calculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "Invalid value for p") {
		t.Errorf("expected error message, got:\n%s", body)
	}
	if !strings.Contains(body, `value="abc"`) {
		t.Errorf("expected p pre-filled on error, got:\n%s", body)
	}
	if !strings.Contains(body, `value="10"`) {
		t.Errorf("expected n pre-filled on error, got:\n%s", body)
	}
}

func TestCalculateHandler_calc_error_shows_error_and_preserves_form(t *testing.T) {
	// k > n is invalid for binomial probability
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"10"}}
	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	calculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, `value="0.5"`) {
		t.Errorf("expected p pre-filled on calc error, got:\n%s", body)
	}
	if !strings.Contains(body, "class=\"error\"") {
		t.Errorf("expected error message div, got:\n%s", body)
	}
	// no result card should appear
	if strings.Contains(body, "result-value") {
		t.Errorf("expected no result card on error, got:\n%s", body)
	}
}

func TestCDFFormHandler_GET_renders_form(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/cdf", nil)
	w := httptest.NewRecorder()
	cdfFormHandler(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Result().StatusCode)
	}
	if !strings.Contains(w.Body.String(), "Cumulative Distribution") {
		t.Error("expected title in body")
	}
}

func TestCDFCalculateHandler_valid_input_shows_result_and_table(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/cdf/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	cdfCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "0.5000000000") {
		t.Errorf("expected cumulative result in body, got:\n%s", body)
	}
	if !strings.Contains(body, "0.125000") {
		t.Errorf("expected P(X=0) term in table, got:\n%s", body)
	}
	if !strings.Contains(body, `value="0.5"`) {
		t.Errorf("expected p pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="3"`) {
		t.Errorf("expected n pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="1"`) {
		t.Errorf("expected k pre-filled, got:\n%s", body)
	}
}

func TestCDFCalculateHandler_invalid_p_shows_error_and_preserves_form(t *testing.T) {
	form := url.Values{"p": {"abc"}, "n": {"3"}, "k": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/cdf/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	cdfCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "Invalid value for p") {
		t.Errorf("expected error message, got:\n%s", body)
	}
	if !strings.Contains(body, `value="abc"`) {
		t.Errorf("expected p pre-filled on error, got:\n%s", body)
	}
}

func TestCDFCalculateHandler_calc_error_shows_error(t *testing.T) {
	// k > n is invalid
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"10"}}
	req := httptest.NewRequest(http.MethodPost, "/cdf/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	cdfCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, `class="error"`) {
		t.Errorf("expected error div, got:\n%s", body)
	}
	if strings.Contains(body, "0.5000000000") {
		t.Errorf("expected no result on error, got:\n%s", body)
	}
}

func TestPValueFormHandler_GET_renders_form(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/pvalue", nil)
	w := httptest.NewRecorder()
	pvalueFormHandler(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Result().StatusCode)
	}
	if !strings.Contains(w.Body.String(), "P-Value") {
		t.Error("expected title in body")
	}
}

func TestPValueCalculateHandler_left_tail_shows_result(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"1"}, "tail": {"left"}}
	req := httptest.NewRequest(http.MethodPost, "/pvalue/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	pvalueCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "0.5000000000") {
		t.Errorf("expected p-value in body, got:\n%s", body)
	}
	if !strings.Contains(body, `value="0.5"`) {
		t.Errorf("expected p pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="3"`) {
		t.Errorf("expected n pre-filled, got:\n%s", body)
	}
	if !strings.Contains(body, `value="1"`) {
		t.Errorf("expected k pre-filled, got:\n%s", body)
	}
}

func TestPValueCalculateHandler_right_tail_shows_result(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"1"}, "tail": {"right"}}
	req := httptest.NewRequest(http.MethodPost, "/pvalue/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	pvalueCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "0.8750000000") {
		t.Errorf("expected p-value in body, got:\n%s", body)
	}
}

func TestPValueCalculateHandler_invalid_p_shows_error(t *testing.T) {
	form := url.Values{"p": {"abc"}, "n": {"3"}, "k": {"1"}, "tail": {"two"}}
	req := httptest.NewRequest(http.MethodPost, "/pvalue/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	pvalueCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "Invalid value for p") {
		t.Errorf("expected error message, got:\n%s", body)
	}
	if !strings.Contains(body, `value="abc"`) {
		t.Errorf("expected p pre-filled on error, got:\n%s", body)
	}
}

func TestPValueCalculateHandler_calc_error_shows_error(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"3"}, "k": {"10"}, "tail": {"two"}}
	req := httptest.NewRequest(http.MethodPost, "/pvalue/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	pvalueCalculateHandler(w, req)
	body := w.Body.String()
	if !strings.Contains(body, `class="error"`) {
		t.Errorf("expected error div, got:\n%s", body)
	}
	if strings.Contains(body, "result-value") {
		t.Errorf("expected no result on error, got:\n%s", body)
	}
}

func postCDF(t *testing.T, n, k string) string {
	t.Helper()
	form := url.Values{"p": {"0.5"}, "n": {n}, "k": {k}}
	req := httptest.NewRequest(http.MethodPost, "/cdf/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	cdfCalculateHandler(w, req)
	return w.Body.String()
}

func TestCDFCalculateHandler_shows_table_up_to_10000_rows(t *testing.T) {
	body := postCDF(t, "20000", "9999")
	if !strings.Contains(body, "distribution-table") {
		t.Error("expected the per-term table for 10,000 rows")
	}
}

func TestCDFCalculateHandler_omits_table_over_10000_rows(t *testing.T) {
	body := postCDF(t, "20000", "10000")
	if strings.Contains(body, "distribution-table") {
		t.Error("expected no per-term table for 10,001 rows")
	}
	if !strings.Contains(body, "10,000 rows") {
		t.Errorf("expected a note about the omitted table, got:\n%s", body)
	}
	if !strings.Contains(body, "result-value") {
		t.Error("expected the cumulative result to still be shown")
	}
}

func TestCalculateHandler_huge_n_is_fast(t *testing.T) {
	form := url.Values{"p": {"0.5"}, "n": {"1000000000000"}, "k": {"477600000000"}}
	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	start := time.Now()
	calculateHandler(w, req)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %v", elapsed)
	}
	if !strings.Contains(w.Body.String(), "0.0000000000") {
		t.Errorf("expected a result that rounds to zero, got:\n%s", w.Body.String())
	}
}

func TestHandler_unknown_path_is_404(t *testing.T) {
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestHandler_root_still_serves_the_form(t *testing.T) {
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<form") {
		t.Errorf("expected the form with 200, got %d", w.Code)
	}
}

func TestHandler_rejects_oversized_bodies(t *testing.T) {
	form := url.Values{"p": {"0." + strings.Repeat("1", 10_000)}, "n": {"3"}, "k": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), "Could not parse form.") {
		t.Errorf("expected the oversized form to be rejected, got:\n%s", w.Body.String())
	}
}

func TestWithLimits_times_out_slow_requests(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(200 * time.Millisecond) })
	w := httptest.NewRecorder()
	withLimits(slow, 10*time.Millisecond).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestNewServer_sets_timeouts(t *testing.T) {
	s := newServer(":0")
	if s.ReadHeaderTimeout == 0 || s.ReadTimeout == 0 || s.WriteTimeout == 0 || s.IdleTimeout == 0 {
		t.Errorf("expected every timeout to be set, got %+v", s)
	}
	if s.WriteTimeout <= calculationTimeout {
		t.Errorf("write timeout %v must outlast the calculation timeout %v so the timeout message is sent", s.WriteTimeout, calculationTimeout)
	}
}
