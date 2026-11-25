import csv, sys, os, collections
base, out = sys.argv[1], sys.argv[2]
meta = {}
for f in ('sys_meta.tsv', 'mw_all_meta.tsv', 'mw_meta.tsv'):
    for l in open(f'{base}/heldout/{f}'):
        p = l.rstrip('\n').split('\t'); meta[p[0].lower()] = p
shas = dict(l.split() for l in open(f'{base}/heldout/shas.txt') if len(l.split()) == 2)
info = {l.split('|')[0]: l.rstrip('\n').split('|') for l in open(f'{base}/heldout/repoinfo.txt')}
sysl = [l.strip() for l in open(f'{base}/heldout/sys.txt')]
mwl = [l.strip() for l in open(f'{base}/heldout/mw_eligible.txt')]
T = {'mw': 'HTTP/gRPC middleware or framework library', 'app': 'application/service', 'infra': 'infrastructure/operator/exporter', 'other': 'other'}
typ = {'milvus-io/milvus':'infra','civitai/civitai':'app','storj/storj':'infra','anyproto/any-sync':'other','golang/exp':'other',
       'strukturag/nextcloud-spreed-signaling':'app','flanksource/canary-checker':'infra'}
ownfw = {'micro/go-micro':'go-micro server (own RPC transport)','encoredev/encore':'encore runtime (own router)','apache/dubbo-go':'dubbo-go (own RPC/triple)',
         'goravel/framework':'goravel contracts/http (driver in separate module)','grafana/dskit':'dskit server (gorilla/mux + grpc)'}
ownma = {'encoredev/encore':'encore.dev/metrics (own)'}
supp = {'grafana/dskit': 29, 'kubernetes-sigs/controller-runtime': 4}
SEL = ['grafana/dskit','kubernetes-sigs/controller-runtime','goravel/framework','micro/go-micro','apache/dubbo-go','encoredev/encore']
rows = []
for repo in sysl + mwl:
    m = meta[repo.lower()]
    total = int(open(f'{base}/ext/{repo.replace("/","__",1)}.err').read().split()[-1])
    if repo in sysl:
        sel = 'systematic (every 30th of study search pool by stars, starting at #6)'
        status = 'analyzed' if total else 'excluded: no metric-label call sites found in non-test, non-generated code'
    else:
        sel = 'purposive middleware/framework stratum'
        if repo in SEL: status = 'analyzed'
        elif total: status = 'not selected: label call sites only outside HTTP/RPC request instrumentation (otelsql)'
        else: status = 'not selected: no metric-label call sites found in non-test, non-generated code'
    analyzed = status == 'analyzed'
    i = info.get(repo, [repo, '', ''])
    fw = [x for x in i[1].split(';') if x]
    if repo in ownfw: fw.insert(0, ownfw[repo])
    ma = [x for x in i[2].split(';') if x]
    if repo in ownma: ma.insert(0, ownma[repo])
    rows.append(dict(repo=repo, url=f'https://github.com/{repo}', stars=m[1], pushed_at=m[2],
        type=T['mw' if repo in mwl else typ[repo]] if analyzed else '', selection=sel, commit_sha=shas[repo],
        http_frameworks=';'.join(fw) if analyzed else '', metrics_apis=';'.join(ma) if analyzed else '',
        label_callsites_total=total, label_callsites_analyzed=min(total, 30) if analyzed else 0,
        label_callsites_supplement=supp.get(repo, 0), status=status))
rows.sort(key=lambda r: (r['status'] != 'analyzed', r['repo'].lower()))
with open(f'{out}/repos.csv', 'w', newline='') as fh:
    w = csv.DictWriter(fh, fieldnames=list(rows[0].keys())); w.writeheader(); w.writerows(rows)
print(len(rows), sum(r['status']=='analyzed' for r in rows))
