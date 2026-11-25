# usage: build_heldout.py <scratch> <outdir>; <scratch> holds heldout/shas.txt, ext/<owner>__<name>.csv|.err (extract.go output), ann.txt, ann_supp.txt
import csv, glob, os, sys, collections
base, out = sys.argv[1], sys.argv[2]
shas = {}
for l in open(f'{base}/heldout/shas.txt'):
    p = l.split()
    if len(p) == 2: shas[p[0]] = p[1]
SUPP = {'grafana/dskit': ('middleware/', 'server/'), 'kubernetes-sigs/controller-runtime': ('pkg/webhook/',)}
def load(path):
    rows = []
    for r in csv.DictReader(open(path)): rows.append(r)
    return rows
cap = collections.defaultdict(set); supp = collections.defaultdict(set); totals = {}
for f in glob.glob(f'{base}/ext/*.csv'):
    repo = os.path.basename(f)[:-4].replace('__', '/', 1)
    totals[repo] = int(open(f[:-4] + '.err').read().split()[-1])
    for r in csv.DictReader(open(f)):
        k = (r['file'], int(r['line']))
        if int(r['idx']) <= 30: cap[repo].add(k)
        elif repo in SUPP and r['file'].startswith(SUPP[repo]): supp[repo].add(k)
FIELDS = ['repo','sink_file','sink_line','sink_api','label','origin_category','origin_detail','structure','flow_features','guard','verdict','reason','origin_permalink','sink_permalink','v1_in_scope','v1_reason','sinks_config']
def build(annfile, sites, outname):
    rows, used, errs = [], collections.defaultdict(set), []
    for ln in open(annfile):
        ln = ln.rstrip('\n')
        if not ln or ln.startswith('#'): continue
        p = ln.split('|')
        if len(p) != 17: errs.append(('fields', len(p), ln[:80])); continue
        repo, sfile, slines, sink, label, origin, oapi, struct, flow, guard, verdict, ofile, oline, reason, ins, inr, cfg = p
        if verdict not in ('bounded','unbounded','unclear') or ins not in ('true','false'): errs.append(('enum', ln[:80])); continue
        cand = [(fl, int(x)) for fl in sfile.split(',') for x in slines.split(',') if (fl, int(x)) in sites[repo]]
        if not cand: errs.append(('nomatch', repo, sfile, slines)); continue
        sha = shas[repo]
        for fl, l in sorted(cand):
            used[repo].add((fl, l))
            rows.append(dict(zip(FIELDS, [repo, fl, l, sink, label, origin, oapi, struct, flow, guard, verdict, reason,
                f'https://github.com/{repo}/blob/{sha}/{ofile}#L{oline}', f'https://github.com/{repo}/blob/{sha}/{fl}#L{l}', ins, inr, cfg])))
    for repo in sites:
        miss = sites[repo] - used[repo]
        if miss: errs.append(('uncovered', repo, sorted(miss)[:8], len(miss)))
    for e in errs: print('ERR', outname, e)
    rows.sort(key=lambda r: (r['repo'].lower(), r['sink_file'], r['sink_line'], r['label']))
    with open(f'{out}/{outname}', 'w', newline='') as fh:
        w = csv.DictWriter(fh, fieldnames=FIELDS); w.writeheader(); w.writerows(rows)
    print(outname, 'rows', len(rows), 'sites', sum(len(v) for v in used.values()))
    return rows
r1 = build(f'{base}/ann.txt', cap, 'callsites.csv')
r2 = build(f'{base}/ann_supp.txt', supp, 'callsites_supplement.csv')
for repo in sorted(totals, key=str.lower): print(repo, totals[repo], len(cap[repo]), len(supp.get(repo, ())))
