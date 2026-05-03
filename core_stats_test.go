package core_stats_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	"core_stats"
)

type wrongJSONEncoder struct{}

func (e *wrongJSONEncoder) Encode(_ any) error {
	return errors.New("wrong json encoder") //nolint: goerr113
}

func newJSONEncoder(w io.Writer) core_stats.JSONEncoder {
	return json.NewEncoder(w)
}

func newWrongJSONEncoder(_ io.Writer) core_stats.JSONEncoder {
	return &wrongJSONEncoder{}
}

func TestNewStatisticsHandler(t *testing.T) {
	t.Parallel()

	_, err := core_stats.NewStatisticsHandler(nil)
	if err == nil {
		t.Fatal("expect occur an error")
	}

	sh, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		t.Fatal(err)
	} else if sh == nil {
		t.Fatal("value is nil")
	}

	if _, ok := sh.(*core_stats.StatisticsHandler); !ok {
		t.Fatal("failed to cast to StatisticsHandler")
	}
}

func TestStatisticsHandler_ServeHTTP(t *testing.T) {
	t.Parallel()

	h, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(h)
	defer srv.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal("failed to generate request")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal("failed to request")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatal("unexpect status code")
	} else if resp.ContentLength == 0 {
		t.Fatal("response body should not be empty")
	}
}

func TestStatisticsHandler_ServeHTTPWithError(t *testing.T) {
	t.Parallel()

	h, err := core_stats.NewStatisticsHandler(newWrongJSONEncoder)
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(h)
	defer srv.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal("failed to generate request")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal("failed to request")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatal("unexpect status code")
	} else if resp.ContentLength == 0 {
		t.Fatal("response body should not be empty")
	}
}

func TestStatisticsHandler_MeasureRuntime(t *testing.T) {
	t.Parallel()

	defer func() {
		if err := recover(); err != nil {
			t.Fatal("panic occurred")
		}
	}()

	h, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		t.Fatal(err)
	}

	hh, ok := h.(*core_stats.StatisticsHandler)
	if !ok {
		t.Fatal("failed to cast *core_stats.StatisticsHandler")
	}

	ss := make([]*core_stats.Statistics, 100000)
	for i := 0; i < len(ss); i++ {
		s := hh.MeasureRuntime()
		ss[i] = &s
	}
}

func TestStatisticsHandler_MeasureRuntimeWithGC(t *testing.T) {
	t.Parallel()

	defer func() {
		if err := recover(); err != nil {
			t.Fatal("panic occurred")
		}
	}()

	sh, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		t.Fatal(err)
	}

	for range 256 {
		runtime.GC()
	}

	hh, ok := sh.(*core_stats.StatisticsHandler)
	if !ok {
		t.Fatal("failed to cast to *core_stats.StatisticsHandler")
	}

	ss := make([]*core_stats.Statistics, 100000)
	for i := 0; i < len(ss); i++ {
		s := hh.MeasureRuntime()
		ss[i] = &s
	}
}

func BenchmarkStatisticsHandler_MeasureRuntime(b *testing.B) {
	h, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		b.Fatal(err)
	}

	hh, ok := h.(*core_stats.StatisticsHandler)
	if !ok {
		b.Fatal("failed to cast *core_stats.StatisticsHandler")
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		hh.MeasureRuntime()
	}
}

func ExampleNewStatisticsHandler() {
	sh, err := core_stats.NewStatisticsHandler(newJSONEncoder)
	if err != nil {
		fmt.Println(err)

		return
	}

	srv := httptest.NewServer(sh)

	defer srv.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	resp, err := srv.Client().Do(req)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			fmt.Println(err)

			return
		}
	}()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("unexpect status code:", resp.StatusCode)

		return
	}

	var stats core_stats.Statistics
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("status_code: %d, has_gorutine: %t", resp.StatusCode, stats.GoroutineNum > 0)

	// Output:
	// status_code: 200, has_gorutine: true
}
