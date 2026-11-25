import csv, glob, os, sys, collections
base = sys.argv[1]
shas = dict(l.split() for l in open(f'{base}/shas_ok.txt'))
sites = collections.defaultdict(set); totals = {}
for f in glob.glob(f'{base}/ext/*.csv'):
    repo = os.path.basename(f)[:-4].replace('__', '/', 1)
    for r in csv.DictReader(open(f)):
        if int(r['idx']) <= 30:
            sites[repo].add((r['file'], int(r['line'])))
    totals[repo] = int(open(f[:-4] + '.err').read().split()[-1])
rows = []; used = collections.defaultdict(set); errs = []
for ln in open(f'{base}/ann.txt'):
    ln = ln.rstrip('\n')
    if not ln or ln.startswith('#'): continue
    p = ln.split('|')
    if len(p) != 14: errs.append(('fields', len(p), ln[:80])); continue
    repo, sfile, slines, sink, label, origin, oapi, struct, flow, guard, verdict, ofile, oline, reason = p
    files = sfile.split(',')
    cand = []
    for fl in files:
        if slines == '*':
            cand += [(fl, l) for (f2, l) in sites[repo] if f2 == fl]
        else:
            cand += [(fl, int(x)) for x in slines.split(',') if (fl, int(x)) in sites[repo]]
    if not cand: errs.append(('nomatch', repo, sfile, slines)); continue
    for fl, l in sorted(cand):
        used[repo].add((fl, l))
        sha = shas[repo]
        rows.append(dict(repo=repo, sink_file=fl, sink_line=l, sink_api=sink, label=label,
            origin_category=origin, origin_detail=oapi, structure=struct, flow_features=flow,
            guard=guard, verdict=verdict, reason=reason,
            origin_permalink=f'https://github.com/{repo}/blob/{sha}/{ofile}#L{oline}',
            sink_permalink=f'https://github.com/{repo}/blob/{sha}/{fl}#L{l}'))
for repo in sites:
    miss = sites[repo] - used[repo]
    if miss: errs.append(('uncovered', repo, sorted(miss)[:6], len(miss)))
for e in errs: print('ERR', e)
with open(sys.argv[2], 'w', newline='') as fh:
    w = csv.DictWriter(fh, fieldnames=list(rows[0].keys())); w.writeheader(); w.writerows(rows)
print('rows', len(rows), 'sites analyzed', sum(len(v) for v in sites.values()))
for repo in sorted(totals): print(repo, totals[repo], len(sites[repo]))
