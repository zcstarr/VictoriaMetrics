package datasource

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/VictoriaMetrics/VictoriaMetrics/lib/prompb"
)

func TestPromInstant_UnmarshalPositive(t *testing.T) {
	f := func(data string, exp []Metric) {
		t.Helper()
		var pi promInstant
		err := pi.Unmarshal([]byte(data))
		if err != nil {
			t.Fatalf("unexpected unmarshal err %v; \n %v", err, string(data))
		}
		got, _ := pi.metrics()
		if !reflect.DeepEqual(got, exp) {
			t.Fatalf("expected to get:\n%v\ngot instead:\n%v", exp, got)
		}
	}

	f(`[{"metric":{"__name__":"up"},"value":[1583780000,"42"]}]`, []Metric{
		{
			Labels:     []prompb.Label{{Name: "__name__", Value: "up"}},
			Timestamps: []int64{1583780000},
			Values:     []float64{42},
		},
	})
	f(`[
{"metric":{"__name__":"up"},"value":[1583780000,"42"]},
{"metric":{"__name__":"foo"},"value":[1583780001.123,"7"]},
{"metric":{"__name__":"baz", "instance":"bar"},"value":[1.583780002E9,"8"]}]`, []Metric{
		{
			Labels:     []prompb.Label{{Name: "__name__", Value: "up"}},
			Timestamps: []int64{1583780000},
			Values:     []float64{42},
		},
		{
			Labels:     []prompb.Label{{Name: "__name__", Value: "foo"}},
			Timestamps: []int64{1583780001},
			Values:     []float64{7},
		},
		{
			Labels:     []prompb.Label{{Name: "__name__", Value: "baz"}, {Name: "instance", Value: "bar"}},
			Timestamps: []int64{1583780002},
			Values:     []float64{8},
		},
	})
}

func TestPromInstant_UnmarshalNegative(t *testing.T) {
	f := func(data string) {
		t.Helper()
		var pi promInstant
		err := pi.Unmarshal([]byte(data))
		if err == nil {
			t.Fatalf("expected to get an error; got nil instead")
		}
	}
	f(``)
	f(`foo`)
	f(`[{"metric":{"__name__":"up"},"value":[1583780000,"42"]},`)
	f(`[{"metric":{"__name__"},"value":[1583780000,"42"]},`)
	// no `metric` object
	f(`[{"value":[1583780000,"42"]}]`)
	// no `value` object
	f(`[{"metric":{"__name__":"up"}}]`)
	// less than 2 values in `value` object
	f(`[{"metric":{"__name__":"up"},"value":["42"]}]`)
	f(`[{"metric":{"__name__":"up"},"value":[1583780000]}]`)
	// non-numeric sample value
	f(`[{"metric":{"__name__":"up"},"value":[1583780000,"foo"]}]`)
	// non-numeric timestamp
	f(`[{"metric":{"__name__":"up"},"value":["foo","42"]}]`)
}

func TestParsePrometheusResponse_Failure(t *testing.T) {
	f := func(parse func(*http.Response) (Result, error), body string) {
		t.Helper()
		resp := &http.Response{Body: io.NopCloser(strings.NewReader(body))}
		if _, err := parse(resp); err == nil {
			t.Fatalf("expected to get an error for %s; got nil instead", body)
		}
	}

	// scalar without a sample
	f(parsePrometheusInstantResponse, `{"status":"success","data":{"resultType":"scalar","result":null}}`)
	f(parsePrometheusInstantResponse, `{"status":"success","data":{"resultType":"scalar","result":[]}}`)
	// scalar with a non-string value
	f(parsePrometheusInstantResponse, `{"status":"success","data":{"resultType":"scalar","result":[1583780000,42]}}`)
	// scalar with a non-numeric timestamp
	f(parsePrometheusInstantResponse, `{"status":"success","data":{"resultType":"scalar","result":["1583780000","42"]}}`)

	// matrix with an empty sample
	f(parsePrometheusRangeResponse, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[]]}]}}`)
	// matrix with a null or non-string value
	f(parsePrometheusRangeResponse, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[1583780000,null]]}]}}`)
	f(parsePrometheusRangeResponse, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[1583780000,42]]}]}}`)
	// matrix with a non-numeric timestamp
	f(parsePrometheusRangeResponse, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[["1583780000","42"]]}]}}`)
}
