import csv, sys, os, glob
base = sys.argv[1]
meta = {l.split('\t')[0]: l.rstrip('\n').split('\t') for l in open(f'{base}/sample_meta.tsv')}
meta = {k.lower(): v for k, v in meta.items()}
info = {l.split('|')[0]: l.rstrip('\n').split('|') for l in open(f'{base}/repoinfo.txt')}
sys_sel = [l.strip() for l in open(f'{base}/search/sys.txt')]
T = {'mw': 'HTTP/gRPC middleware or framework library', 'app': 'application/service', 'infra': 'infrastructure/operator/exporter', 'other': 'other'}
typ = {
 'grpc-ecosystem/go-grpc-middleware':'mw','open-telemetry/opentelemetry-go-contrib':'mw','zeromicro/go-zero':'mw','go-kratos/kratos':'mw','cloudwego/kitex':'mw','gogf/gf':'mw','kataras/iris':'mw','beego/beego':'mw','ansrivas/fiberprometheus':'mw','gofiber/contrib':'mw','labstack/echo-contrib':'mw','zsais/go-gin-prometheus':'mw',
 'restic/rest-server':'app','owenthereal/upterm':'app','element-hq/dendrite':'app','anywherelan/awl':'app','criyle/go-judge':'app','TheLunarCompany/lunar':'app','kalbasit/ncps':'app','DoWithLogic/golang-clean-architecture':'app','grafana/tns':'app','cerbos/cerbos':'app','SpecterOps/BloodHound':'app',
 'kubernetes/kubernetes':'infra','thanos-io/thanos':'infra','grafana/tempo':'infra','fission/fission':'infra','matrixorigin/matrixone':'infra','ytsaurus/ytsaurus':'infra','scionproto/scion':'infra','mulgadc/spinifex':'infra',
 'redis/go-redis':'other','sei-protocol/sei-chain':'other','SaiDotFun/nibiru':'other'}
ownfw = {'zeromicro/go-zero':'go-zero rest (own router)','go-kratos/kratos':'kratos transport (gorilla/mux based)','cloudwego/kitex':'kitex (own RPC)','gogf/gf':'gf ghttp (own router)','kataras/iris':'iris (own router)','beego/beego':'beego web (own router)'}
rows=[]
for repo in sorted(info, key=str.lower):
    _, sha, fw, ma = info[repo]
    m = meta[repo.lower()]
    ext = f'{base}/ext/{repo.replace("/","__",1)}.csv'
    total = int(open(ext[:-4]+'.err').read().split()[-1])
    fwl = [x for x in fw.split(';') if x]
    if repo in ownfw: fwl.insert(0, ownfw[repo])
    sel = 'systematic (every 10th of search pool by stars)' if repo in sys_sel else 'purposive middleware/framework stratum'
    status = 'analyzed' if total else 'excluded: no metric-label call sites found in non-test, non-generated code'
    rows.append(dict(repo=repo, url=f'https://github.com/{repo}', stars=m[1], pushed_at=m[2], type=T[typ[repo]], selection=sel,
        commit_sha=sha, http_frameworks=';'.join(fwl), metrics_apis=ma.strip(';'), label_callsites_total=total,
        label_callsites_analyzed=min(total,30), status=status))
with open(sys.argv[2],'w',newline='') as fh:
    w=csv.DictWriter(fh, fieldnames=list(rows[0].keys())); w.writeheader(); w.writerows(rows)
print(len(rows))
