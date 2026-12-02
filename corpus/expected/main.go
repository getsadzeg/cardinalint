// Command expected builds the scorecard's expected findings, marking each
// labelled row in or out of v1 scope. Usage: go run ./corpus/expected
//
// It writes corpus/expected.json (study set: research/callsites.csv plus
// corpus/anchors.json), corpus/expected_heldout.json (held-out set:
// research/heldout/callsites.csv plus callsites_supplement.csv), both with
// the origins of origins.json and origins_heldout.json, and
// research/heldout/callsites_scope.csv (each held-out row's scope under the
// current rules next to its original v1_in_scope, which is left untouched).
//
// v1 scope: a label value whose origin is client-controlled data of an
// incoming server request (net/http, gorilla, chi, gin, echo, fasthttp,
// fiber, gf, and gRPC incoming metadata) reaching a Prometheus or
// OpenTelemetry label, within one package (through maps, slices, struct
// fields, closures, funcs stored in fields and branches), across packages
// through concrete (non-interface) functions and methods on either side
// (a helper in another package of the module or a dependency that returns
// a source value, or that passes a parameter to a sink), or across an
// interface only when repos.json supplies a -sinks entry. Sources:
//   - raw URL path and Host;
//   - URL path parameters (mux.Vars, chi.URLParam, gin/echo c.Param, fiber
//     c.Params, r.PathValue, gf path params);
//   - any request header (User-Agent, Referer, X-Forwarded-*, custom ones);
//   - gRPC incoming metadata (metadata.FromIncomingContext,
//     ValueFromIncomingContext);
//   - client IP (RemoteAddr, ClientIP/RealIP/IP accessors);
//   - fiber c.Route().Path inside a function registered as the app's
//     ErrorHandler (raw path or "/" for unmatched requests), unless a branch
//     replaces it with a constant for every status code of a request that
//     matched no route (400, 404, 405, 408, 413, 431, 501, 502). Elsewhere
//     (handlers, middleware) it is a route template.
//
// Out of scope: query parameters, bodies, domain IDs, err.Error(), RPC
// method names, gRPC values other than incoming metadata (peer address,
// request messages), other RPC frameworks (drpc, dubbo, go-micro), outgoing
// client requests, Kubernetes fields, config-only dimensions, and values
// that reach the request only through an interface defined in another repo
// or module (a source-side interface hop, which -sinks cannot bridge).
//
// Every row whose origin is client-controlled (raw request data, route
// template, ID, or any unbounded row) must be decided by an explicit rule;
// the other categories are out of scope by origin.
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

// byOrigin gives the scope of every row of an origin category that is not
// client-controlled.
var byOrigin = map[string]string{
	"constant/literal":          "constant value",
	"bounded internal value":    "bounded internal value (status code, method, enum)",
	"config/startup value":      "config/startup value",
	"external-system data":      "external-system data (Kubernetes fields, DB rows, peers, outgoing targets), not incoming-request data",
	"unknown":                   "unknown origin (user callback or metrics abstraction)",
	"error text":                "error text (err.Error()) is out of v1 scope",
	"timestamp/time formatting": "timestamp",
}

// clientControlled reports whether a row needs an explicit rule.
func clientControlled(r map[string]string) bool {
	switch r["origin_category"] {
	case "raw request data", "route template", "ID (plain string)", "ID":
		return true
	}
	return r["verdict"] == "unbounded"
}

type decision struct {
	repo, label string // label matches when it has this prefix
	file        string // if set, the row's sink_file must equal it
	inScope     bool
	reason      string
	used        bool
}

// rules decide the client-controlled rows, first match wins.
var rules = []*decision{
	// ---- study set ----
	{repo: "zsais/go-gin-prometheus", label: "url", inScope: true, reason: "incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)"},
	{repo: "zsais/go-gin-prometheus", label: "host", inScope: true, reason: "incoming c.Request.Host copied verbatim (same function)"},
	{repo: "labstack/echo-contrib", label: "host", inScope: true, reason: "incoming c.Request().Host (same function)"},
	{repo: "labstack/echo-contrib", label: "url", inScope: true, reason: "echo c.Path() with raw URL.Path fallback for unmatched routes (same function)"},
	{repo: "gogf/gf", label: "server.address", inScope: true, reason: "incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks"},
	{repo: "gogf/gf", label: "http.route", inScope: true, reason: "ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks"},
	{repo: "restic/rest-server", label: "repo", inScope: true, reason: "incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)"},
	{repo: "ansrivas/fiberprometheus", label: "path", inScope: true, reason: "fiber c.Route().Path in middleware (bounded), with a raw c.Path() fallback that is guarded by membership in registeredRoutes built from app.GetRoutes(); must not be flagged"},
	{repo: "gofiber/contrib", label: "http.route", inScope: true, reason: "fiber v3 c.Route().Path in middleware (bounded) via routePattern(), which also returns \"\" unless c.Matched() and the route has handlers; must not be flagged"},
	{repo: "gofiber/contrib", label: "path", inScope: true, reason: "fiber v3 c.Route().Path in middleware (bounded) via pathLabel(), which also returns the configured unmatched constant unless c.Matched() and the route has handlers; must not be flagged"},
	{repo: "go-kratos/kratos", label: "operation", reason: "kratos Transporter.Operation(): gorilla route template or protobuf operation constant; the raw-path fallback is unreachable for middleware and sits behind kratos' transport interface"},
	{repo: "beego/beego", label: "pattern", reason: "beego registered router pattern, constant when unmatched (route template, not a source)"},
	{repo: "beego/beego", label: "path", reason: "outgoing client request URL"},
	{repo: "zeromicro/go-zero", label: "path (rest server)", reason: "go-zero route path captured at registration (route template, not a source)"},
	{repo: "zeromicro/go-zero", label: "path (httpc client)", reason: "outgoing client request URL"},
	{repo: "SpecterOps/BloodHound", label: "handler", reason: "gorilla route template normalized to a constant for unmatched/unmarked routes (not a source)"},
	{repo: "open-telemetry/opentelemetry-go-contrib", label: "rpc.method", reason: "gRPC method name (RPC method names are out of scope)"},
	{repo: "scionproto/scion", label: "", reason: "gRPC peer address or gRPC request message field (v1 gRPC sources are incoming metadata only)"},
	{repo: "sei-protocol/sei-chain", label: "method_namespace", reason: "RPC method name from the JSON-RPC request body"},
	{repo: "TheLunarCompany/lunar", label: "url (discovery", reason: "normalized URL read back from the aggregation file, not a request"},
	{repo: "TheLunarCompany/lunar", label: "url/consumer_tag", reason: "normalized URL read back from the aggregation file, not a request"},
	{repo: "TheLunarCompany/lunar", label: "url", reason: "proxied URL arrives as an HAProxy SPOE message (negasus/haproxy-spoe-go), not a supported server request; the interface hop is on the source side (APICallMetricsProviderI.GetURL), so -sinks cannot help"},
	{repo: "TheLunarCompany/lunar", label: "consumer_tag", reason: "x-lunar-consumer-tag header of a request that arrives as an HAProxy SPOE message, read through lunar's provider interface or stored entries (source-side hop, not a supported server request)"},
	{repo: "TheLunarCompany/lunar", label: "request_/response_", reason: "configured header dimensions of HAProxy SPOE messages (not a supported server request)"},
	{repo: "TheLunarCompany/lunar", label: "<custom labels>", reason: "configured payload extraction (body)"},
	{repo: "TheLunarCompany/lunar", label: "group_id", reason: "configured grouping header of an HAProxy SPOE message, obfuscated (not a supported server request)"},
	{repo: "SaiDotFun/nibiru", label: "peer_id", reason: "p2p peer ID (domain ID from a non-HTTP protocol)"},
	{repo: "element-hq/dendrite", label: "room_id", reason: "Matrix room ID from a JetStream message header (domain ID, not an incoming server request)"},
	{repo: "kubernetes/kubernetes", label: "controller_name", reason: "Kubernetes API object field (Job.spec.managedBy), not an incoming server request"},

	// ---- held-out set (scored only; never tuned against) ----
	{repo: "anyproto/any-sync", label: "rpc", reason: "drpc method name (RPC method names are out of scope)"},
	{repo: "apache/dubbo-go", label: "method", reason: "dubbo RPC method name (RPC method names are out of scope)"},
	{repo: "goravel/framework", label: "", reason: "request data read through goravel's contracts/http.ContextRequest interface whose gin/fiber driver lives in another module (source-side interface hop)"},
	{repo: "micro/go-micro", label: "service", reason: "Micro-Service header of go-micro's own RPC transport, read through the server.Request interface (not a v1 source framework)"},
	{repo: "strukturag/nextcloud-spreed-signaling", label: "type", reason: "field of a websocket JSON message (body)"},
	{repo: "grafana/dskit", label: "request_cluster_validation_label", file: "middleware/grpc_cluster.go", inScope: true, reason: "gRPC incoming metadata read in package clusterutil (GetClusterFromIncomingContext) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list"},
	{repo: "grafana/dskit", label: "request_cluster_validation_label", file: "middleware/http_cluster.go", inScope: true, reason: "net/http request header read in package clusterutil (GetClusterFromRequest) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list"},
	{repo: "grafana/dskit", label: "protocol/method", reason: "gRPC FullMethodName (RPC method names are out of scope)"},
	{repo: "grafana/dskit", label: "protocol/route", reason: "dskit route name from the gorilla mux RouteInjector (route template), \"<unknown-route>\" otherwise"},
	{repo: "grafana/dskit", label: "route", reason: "dskit route name from the gorilla mux RouteInjector (route template), \"notfound\"/\"other\" otherwise"},
	{repo: "milvus-io/milvus", label: "db_name/collection_id", reason: "database name and server-assigned collection ID (domain ID)"},
}

// extraMatch adds locations where a diagnostic also counts for a study sink:
// with a -sinks entry the analyzer reports at the interface call, not inside
// the adapter that the study recorded as the sink.
var extraMatch = map[string][]corpus.Location{
	// gf: every gmetric call in ghttp carrying server.address / http.route.
	// Counters and up-down counters reach line 38 (generateAddOptions),
	// histograms line 71 (getDynamicOptionByMetricOption).
	"gogf/gf contrib/metric/otelmetric/otelmetric_util.go:38": ghttpCalls(215, 219, 237, 238, 242, 247),
	"gogf/gf contrib/metric/otelmetric/otelmetric_util.go:71": ghttpCalls(252),
}

func ghttpCalls(lines ...int) []corpus.Location {
	var ls []corpus.Location
	for _, l := range lines {
		ls = append(ls, corpus.Location{File: "net/ghttp/ghttp_server_metric.go", Line: l})
	}
	return ls
}

// rowOrigins is an entry of origins.json or origins_heldout.json: where the
// values of some rows are read from the request, taken from the hand labels
// and the pinned source, or why the rows can't be scored.
type rowOrigins struct {
	Rows     []string        `json:"rows"`
	Origins  []corpus.Origin `json:"origins"`
	Unscored string          `json:"unscored"`
	Disputed string          `json:"disputed"`
}

// addOrigins adds the origins in file to the rows of es. Every row in scope
// needs an entry.
func addOrigins(file string, es []corpus.Expected, errs *[]string) {
	b, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}
	var entries []rowOrigins
	if err := json.Unmarshal(b, &entries); err != nil {
		log.Fatalf("%s: %v", file, err)
	}
	rows := map[string]*corpus.Row{}
	for i := range es {
		for j := range es[i].Rows {
			r := &es[i].Rows[j]
			rows[r.ID] = r
		}
	}
	for _, e := range entries {
		if (len(e.Origins) > 0) == (e.Unscored != "") {
			*errs = append(*errs, fmt.Sprintf("%s: rows %s: want either origins or unscored", file, e.Rows))
		}
		for _, id := range e.Rows {
			r := rows[id]
			if r == nil || len(r.Origins) > 0 || r.Unscored != "" {
				*errs = append(*errs, fmt.Sprintf("%s: row %s is unknown or listed twice", file, id))
				continue
			}
			r.Origins, r.Unscored = e.Origins, e.Unscored
			if e.Disputed != "" {
				if r.Verdict != "bounded" {
					*errs = append(*errs, fmt.Sprintf("%s: row %s: only a bounded row can be disputed", file, id))
				}
				r.Verdict, r.Disputed = "unclear", e.Disputed
			}
		}
	}
	for id, r := range rows {
		if r.InScope && len(r.Origins) == 0 && r.Unscored == "" {
			*errs = append(*errs, fmt.Sprintf("%s: no entry for in-scope row %s (%s)", file, id, r.Label))
		}
	}
}

type source struct {
	path   string // relative to the repo root
	prefix string // row id prefix
}

func main() {
	log.SetFlags(0)
	root := corpus.Root()
	repoRoot := filepath.Dir(root)

	var anchors []corpus.Expected
	b, err := os.ReadFile(filepath.Join(root, "anchors.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(b, &anchors); err != nil {
		log.Fatalf("anchors.json: %v", err)
	}

	var errs []string
	study, _ := build([]source{{"research/callsites.csv", "S"}}, repoRoot, "", &errs)
	heldout, heldoutRows := build([]source{
		{"research/heldout/callsites.csv", "H"},
		{"research/heldout/callsites_supplement.csv", "HS"},
	}, repoRoot, corpus.SetHeldout, &errs)
	for _, d := range rules {
		if !d.used {
			errs = append(errs, fmt.Sprintf("rule %s %q matches no row", d.repo, d.label))
		}
	}
	for k := range extraMatch {
		if !slices.ContainsFunc(study, func(e corpus.Expected) bool { return key(e.Repo, e.File, e.Line) == k }) {
			errs = append(errs, fmt.Sprintf("extraMatch key %q matches no study row", k))
		}
	}
	study = append(study, anchors...)
	addOrigins(filepath.Join(root, "origins.json"), study, &errs)
	addOrigins(filepath.Join(root, "origins_heldout.json"), heldout, &errs)
	if len(errs) > 0 {
		log.Fatalf("scope rules or origins incomplete:\n%s", strings.Join(errs, "\n"))
	}

	for _, set := range []struct {
		file string
		es   []corpus.Expected
	}{{corpus.ExpectedFile, study}, {corpus.ExpectedHeldoutFile, heldout}} {
		for i := range set.es {
			finish(&set.es[i])
		}
		slices.SortStableFunc(set.es, func(a, b corpus.Expected) int {
			return cmp.Or(cmp.Compare(a.Repo, b.Repo), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
		})
		if err := corpus.WriteJSON(filepath.Join(root, set.file), set.es); err != nil {
			log.Fatal(err)
		}
		n, in := count(set.es)
		log.Printf("wrote %s: %d sink locations, %d rows, %d in-scope unbounded findings", set.file, len(set.es), n, in)
	}
	if err := writeScopeCSV(filepath.Join(repoRoot, "research", "heldout", "callsites_scope.csv"), heldoutRows); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote research/heldout/callsites_scope.csv: %d rows", len(heldoutRows))
}

type scopedRow struct {
	id  string
	csv map[string]string
	row corpus.Row
}

// build turns labelled CSV rows into expected sink locations.
func build(srcs []source, repoRoot, set string, errs *[]string) ([]corpus.Expected, []scopedRow) {
	byLoc := map[string]*corpus.Expected{}
	var order []string
	var all []scopedRow
	for _, src := range srcs {
		rows, err := readCSV(filepath.Join(repoRoot, src.path))
		if err != nil {
			log.Fatal(err)
		}
		for i, r := range rows {
			id := src.prefix + strconv.Itoa(i+1)
			line, err := strconv.Atoi(r["sink_line"])
			if err != nil {
				log.Fatalf("%s %s: bad sink_line %q", src.path, id, r["sink_line"])
			}
			in, reason, ok := scope(r)
			if !ok {
				*errs = append(*errs, fmt.Sprintf("%s %s %q (%s, %s): no scope rule for a client-controlled row", id, r["repo"], r["label"], r["origin_category"], r["verdict"]))
				continue
			}
			k := key(r["repo"], r["sink_file"], line)
			e := byLoc[k]
			if e == nil {
				e = &corpus.Expected{Repo: r["repo"], File: r["sink_file"], Line: line, SinkAPI: r["sink_api"], Set: set}
				if set == "" {
					e.Match = extraMatch[k]
				}
				byLoc[k] = e
				order = append(order, k)
			}
			row := corpus.Row{ID: id, Label: r["label"], Origin: r["origin_category"], Detail: r["origin_detail"],
				Verdict: r["verdict"], InScope: in, Reason: reason, StudyWhy: r["reason"]}
			e.Rows = append(e.Rows, row)
			all = append(all, scopedRow{id: id, csv: r, row: row})
		}
	}
	out := make([]corpus.Expected, 0, len(order))
	for _, k := range order {
		out = append(out, *byLoc[k])
	}
	return out, all
}

func key(repo, file string, line int) string { return fmt.Sprintf("%s %s:%d", repo, file, line) }

func scope(r map[string]string) (bool, string, bool) {
	if !clientControlled(r) {
		reason, ok := byOrigin[r["origin_category"]]
		return false, reason, ok
	}
	for _, d := range rules {
		if r["repo"] == d.repo && strings.HasPrefix(r["label"], d.label) && (d.file == "" || d.file == r["sink_file"]) {
			d.used = true
			return d.inScope, d.reason, true
		}
	}
	return false, "", false
}

// finish sets the location's worst verdict and whether any row is in scope.
func finish(e *corpus.Expected) {
	rank := map[string]int{"bounded": 0, "unclear": 1, "unbounded": 2}
	e.Verdict = "bounded"
	e.InScope = false
	for _, r := range e.Rows {
		if rank[r.Verdict] > rank[e.Verdict] {
			e.Verdict = r.Verdict
		}
		e.InScope = e.InScope || r.InScope
	}
}

func count(es []corpus.Expected) (rows, inScopeUnbounded int) {
	for _, e := range es {
		for _, r := range e.Rows {
			rows++
			if r.InScope && r.Verdict == "unbounded" {
				inScopeUnbounded++
			}
		}
	}
	return rows, inScopeUnbounded
}

// writeScopeCSV writes the held-out rows' scope under the current rules next
// to the original labels (the source CSVs are never rewritten).
func writeScopeCSV(path string, rows []scopedRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Write([]string{"id", "repo", "sink_file", "sink_line", "label", "origin_category", "verdict", "v1_in_scope", "in_scope", "in_scope_reason"})
	for _, r := range rows {
		w.Write([]string{r.id, r.csv["repo"], r.csv["sink_file"], r.csv["sink_line"], r.csv["label"], r.csv["origin_category"],
			r.csv["verdict"], r.csv["v1_in_scope"], strconv.FormatBool(r.row.InScope), r.row.Reason})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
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
