import csv, sys, collections, re
rows = list(csv.DictReader(open(sys.argv[1])))
repos = list(csv.DictReader(open(sys.argv[2])))
N = len(rows)
def pct(c, n): return f'{c} ({100*c/n:.1f}%)'
def show(title, counter, n):
    print(f'\n## {title} (n={n})')
    for k, v in counter.most_common(): print(f'- {k}: {pct(v, n)}')
def sinkapi(s):
    s2 = s
    for k in ['GetMetricWithLabelValues','WithLabelValues','MustCurryWith','CurryWith','ConstLabels','MustNewConstMetric','metric.WithAttributeSet','metric.WithAttributes']:
        if k in s2: return k
    if 'go-kit' in s2 or 'scion metrics' in s2: return 'go-kit-style With(k, v...)'
    if 'With(prometheus.Labels)' in s2 or 'With(map' in s2: return 'With(prometheus.Labels/map)'
    return s2
def guard(g):
    g = g.strip().lower()
    for k in ['yes','partial','implicit','no']:
        if g.startswith(k): return k
    return g
show('Origin category (label-value rows)', collections.Counter(r['origin_category'] for r in rows), N)
show('Verdict (label-value rows)', collections.Counter(r['verdict'] for r in rows), N)
show('Structure (label-value rows)', collections.Counter(r['structure'] for r in rows), N)
fl = collections.Counter()
for r in rows:
    for f in r['flow_features'].split(';'): fl[f.strip()] += 1
show('Flow features (multi-valued; label-value rows)', fl, N)
show('Guard (label-value rows)', collections.Counter(guard(r['guard']) for r in rows), N)
show('Sink API (label-value rows)', collections.Counter(sinkapi(r['sink_api']) for r in rows), N)
# site level
sites = collections.defaultdict(list)
for r in rows: sites[(r['repo'], r['sink_file'], r['sink_line'])].append(r)
S = len(sites)
def sv(rs):
    v = [r['verdict'] for r in rs]
    return 'unbounded' if 'unbounded' in v else 'unclear' if 'unclear' in v else 'bounded'
show('Call-site verdict (worst label per site)', collections.Counter(sv(v) for v in sites.values()), S)
show('Sink API (call sites)', collections.Counter(sinkapi(v[0]['sink_api']) for v in sites.values()), S)
# origin x verdict
print('\n## Origin x verdict (rows)')
ov = collections.Counter((r['origin_category'], r['verdict']) for r in rows)
for o in sorted(set(r['origin_category'] for r in rows)):
    print(f'- {o}: ' + ', '.join(f'{v}={ov[(o,v)]}' for v in ['bounded','unclear','unbounded'] if ov[(o,v)]))
# naive rule
naive = [r for r in rows if r['origin_category'] in ('raw request data','error text')]
print(f'\n## Naive rule: flag raw request data or error text (rows n={len(naive)})')
print(collections.Counter(r['verdict'] for r in naive))
for r in naive:
    if r['verdict'] != 'unbounded': print('  FP-candidate', r['verdict'], r['repo'], r['sink_file'], r['sink_line'], r['label'], '|', r['guard'][:70])
# naive at site level
nsites = {(r['repo'], r['sink_file'], r['sink_line']) for r in naive}
print('naive flagged sites', len(nsites), collections.Counter(sv(sites[s]) for s in nsites))
# unbounded
print('\n## Unbounded rows')
for r in rows:
    if r['verdict']=='unbounded': print(r['repo'], r['sink_file'], r['sink_line'], r['label'], r['origin_category'], '|', r['structure'], '|', r['flow_features'], '|', r['guard'])
print('\n## per repo verdicts')
pr = collections.defaultdict(collections.Counter)
for k, v in sites.items(): pr[k[0]][sv(v)] += 1
for k in sorted(pr): print(k, dict(pr[k]))
# repo stats
an = [r for r in repos if r['status']=='analyzed']
show('Repo type (analyzed repos)', collections.Counter(r['type'] for r in an), len(an))
fw = collections.Counter()
for r in an:
    for f in r['http_frameworks'].split(';'):
        if f: fw[f] += 1
show('HTTP/RPC frameworks imported (analyzed repos)', fw, len(an))
ma = collections.Counter()
for r in an:
    for f in r['metrics_apis'].split(';'):
        if f: ma[f] += 1
show('Metrics APIs imported (analyzed repos)', ma, len(an))
