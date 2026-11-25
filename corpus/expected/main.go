// Command expected builds corpus/expected.json from the study's
// research/callsites.csv plus corpus/anchors.json, marking each row in or
// out of v1 scope. Usage: go run ./corpus/expected
//
// v1 scope: a label value whose origin is the URL path or Host header of an
// incoming server request (net/http, gorilla, chi, gin, echo, fasthttp,
// fiber, gf) reaching a Prometheus or OpenTelemetry label, within one package
// or across an interface only when repos.json supplies a -sinks entry.
// Out of scope: domain IDs, Kubernetes fields, err.Error(), outgoing client
// URLs, config-only dimensions.
package main

import (
	"cmp"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
)

// byOrigin gives the scope of every row of an origin category, except
// "raw request data" and the route-template rows listed in byLabel.
var byOrigin = map[string]string{
	"constant/literal":          "constant value",
	"bounded internal value":    "bounded internal value (status code, method, enum)",
	"config/startup value":      "config/startup value",
	"external-system data":      "external-system data (Kubernetes fields, DB rows, peers), not request URL/Host",
	"unknown":                   "unknown origin (user callback or metrics abstraction)",
	"route template":            "registered route template, not the raw path",
	"error text":                "error text (err.Error()) is out of v1 scope",
	"ID (plain string)":         "domain ID, not request URL/Host",
	"timestamp/time formatting": "timestamp",
}

type decision struct {
	repo, label string // label matches when it has this prefix
	inScope     bool
	reason      string
}

// byLabel decides rows whose origin touches request data, one rule per
// (repo, label prefix). Every "raw request data" row must match a rule.
var byLabel = []decision{
	{"zsais/go-gin-prometheus", "url", true, "incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)"},
	{"zsais/go-gin-prometheus", "host", true, "incoming c.Request.Host copied verbatim (same function)"},
	{"labstack/echo-contrib", "host", true, "incoming c.Request().Host (same function)"},
	{"labstack/echo-contrib", "url", true, "echo c.Path() with raw URL.Path fallback for unmatched routes (same function)"},
	{"gogf/gf", "server.address", true, "incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks"},
	{"gogf/gf", "http.route", true, "ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks"},
	{"restic/rest-server", "repo", true, "incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)"},
	{"ansrivas/fiberprometheus", "path", true, "fiber Ctx.Path() raw fallback guarded by the registeredRoutes allowlist; must not be flagged"},
	{"beego/beego", "path", false, "outgoing client request URL"},
	{"zeromicro/go-zero", "path (httpc client)", false, "outgoing client request URL"},
	{"open-telemetry/opentelemetry-go-contrib", "rpc.method", false, "gRPC method name, not URL path/Host"},
	{"scionproto/scion", "", false, "gRPC peer address or request field, not URL path/Host"},
	{"sei-protocol/sei-chain", "method_namespace", false, "RPC method name from the request body, not URL path/Host"},
	{"TheLunarCompany/lunar", "url (discovery", false, "normalized URL read back from the aggregation file, not a request"},
	{"TheLunarCompany/lunar", "url/consumer_tag", false, "normalized URL read back from the aggregation file, not a request"},
	{"TheLunarCompany/lunar", "url", false, "proxied URL arrives as an HAProxy SPOE message (negasus/haproxy-spoe-go), not a supported server request; the interface hop is on the source side (APICallMetricsProviderI.GetURL), so -sinks cannot help"},
	{"TheLunarCompany/lunar", "consumer_tag", false, "request header other than Host, opt-in by config"},
	{"TheLunarCompany/lunar", "request_/response_", false, "configured header dimensions"},
	{"TheLunarCompany/lunar", "<custom labels>", false, "configured payload extraction"},
	{"TheLunarCompany/lunar", "group_id", false, "configured client-group key"},
}

// extraMatch adds locations where a diagnostic also counts for a study sink:
// with a -sinks entry the analyzer reports at the interface call, not inside
// the adapter that the study recorded as the sink.
var extraMatch = map[string][]corpus.Location{
	// gf: every gmetric call in ghttp carrying server.address / http.route.
	"gogf/gf contrib/metric/otelmetric/otelmetric_util.go:38": ghttpCalls,
	"gogf/gf contrib/metric/otelmetric/otelmetric_util.go:71": ghttpCalls,
}

var ghttpCalls = func() []corpus.Location {
	var ls []corpus.Location
	for _, l := range []int{215, 219, 237, 238, 242, 247, 252} {
		ls = append(ls, corpus.Location{File: "net/ghttp/ghttp_server_metric.go", Line: l})
	}
	return ls
}()

func main() {
	log.SetFlags(0)
	root := corpus.Root()
	rows, err := readCSV(filepath.Join(root, "..", "research", "callsites.csv"))
	if err != nil {
		log.Fatal(err)
	}
	var anchors []corpus.Expected
	b, err := os.ReadFile(filepath.Join(root, "anchors.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(b, &anchors); err != nil {
		log.Fatalf("anchors.json: %v", err)
	}

	byLoc := map[string]*corpus.Expected{}
	var order []string
	var errs []string
	for i, r := range rows {
		id := "S" + strconv.Itoa(i+1)
		line, err := strconv.Atoi(r["sink_line"])
		if err != nil {
			log.Fatalf("%s: bad sink_line %q", id, r["sink_line"])
		}
		in, reason, ok := scope(r)
		if !ok {
			errs = append(errs, fmt.Sprintf("%s %s %q: no scope rule for raw request data", id, r["repo"], r["label"]))
			continue
		}
		key := fmt.Sprintf("%s %s:%d", r["repo"], r["sink_file"], line)
		e := byLoc[key]
		if e == nil {
			e = &corpus.Expected{Repo: r["repo"], File: r["sink_file"], Line: line, SinkAPI: r["sink_api"], Match: extraMatch[key]}
			byLoc[key] = e
			order = append(order, key)
		}
		e.Rows = append(e.Rows, corpus.Row{ID: id, Label: r["label"], Origin: r["origin_category"], Detail: r["origin_detail"],
			Verdict: r["verdict"], InScope: in, Reason: reason, StudyWhy: r["reason"]})
	}
	if len(errs) > 0 {
		log.Fatalf("scope rules incomplete:\n%s", strings.Join(errs, "\n"))
	}
	for k := range extraMatch {
		if byLoc[k] == nil {
			log.Fatalf("extraMatch key %q matches no study row", k)
		}
	}

	out := make([]corpus.Expected, 0, len(order)+len(anchors))
	for _, k := range order {
		out = append(out, *byLoc[k])
	}
	out = append(out, anchors...)
	for i := range out {
		finish(&out[i])
	}
	slices.SortStableFunc(out, func(a, b corpus.Expected) int {
		return cmp.Or(cmp.Compare(a.Repo, b.Repo), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	if err := corpus.WriteJSON(filepath.Join(root, "expected.json"), out); err != nil {
		log.Fatal(err)
	}

	n, in := 0, 0
	for _, e := range out {
		for _, r := range e.Rows {
			n++
			if r.InScope && r.Verdict == "unbounded" {
				in++
			}
		}
	}
	log.Printf("wrote %d sink locations, %d rows, %d in-scope unbounded findings", len(out), n, in)
}

func scope(r map[string]string) (bool, string, bool) {
	for _, d := range byLabel {
		if r["repo"] == d.repo && strings.HasPrefix(r["label"], d.label) &&
			(r["origin_category"] == "raw request data" || d.inScope) {
			return d.inScope, d.reason, true
		}
	}
	if reason, ok := byOrigin[r["origin_category"]]; ok {
		return false, reason, true
	}
	return false, "", false
}

// finish sets the location's worst verdict and whether any row is in scope.
func finish(e *corpus.Expected) {
	rank := map[string]int{"bounded": 0, "unclear": 1, "unbounded": 2}
	e.Verdict = "bounded"
	for _, r := range e.Rows {
		if rank[r.Verdict] > rank[e.Verdict] {
			e.Verdict = r.Verdict
		}
		e.InScope = e.InScope || r.InScope
	}
}

func readCSV(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []map[string]string
	for _, rec := range recs[1:] {
		m := map[string]string{}
		for i, h := range recs[0] {
			m[h] = rec[i]
		}
		out = append(out, m)
	}
	return out, nil
}
