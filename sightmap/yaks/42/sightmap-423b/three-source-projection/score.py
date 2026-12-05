import sys; sys.path.insert(0,'.')
from project import *
SCR=[('01-signin','../dumps/01-signin.json','../matrix/D-v4-fs/scan/f4000.fresh.txt'),
     ('02-menu','../dumps/02-menu.json','../matrix/D-v4-fs/scan/f13000.txt'),
     ('03-orders','../dumps/03-orders.json','../matrix/D-v4-fs/scan/f20500.txt'),
     ('04-account','../dumps/04-account.json','../matrix/D-v4-fs/scan/f27000.txt'),
     ('05-cart','../dumps/05-cart.json','../matrix/D-v4-fs/scan/f40000.txt')]
def flat(n,d=0,out=None):
    if out is None: out=[]
    if n['kind']!='root': out.append((d,n['kind'],n['id'],n['text']))
    for k in n['kids']: flat(k,d+(0 if n['kind']=='root' else 1),out)
    return out
def key(t): return ('id',t[2]) if t[2] else (('text',t[3]) if t[3] else None)
def run(show_diff=True):
    tot=[0,0,0]
    for name,pp,lp in SCR:
        p=fold(load_p(pp)); l=fold(L_to_norm(parse_l(lp))[0])
        pf=flat(p); lf=flat(l)
        pk=[key(t) for t in pf if key(t)]; lk=[key(t) for t in lf if key(t)]
        from collections import Counter
        cp,cl=Counter(pk),Counter(lk)
        both=sum((cp&cl).values()); onlyp=cp-cl; onlyl=cl-cp
        print(f"{name:<11} P nodes {len(pf):>3}  L nodes {len(lf):>3}  | named/texted: common {both:>3}  P-only {sum(onlyp.values()):>2}  L-only {sum(onlyl.values()):>2}")
        if show_diff:
            if onlyp: print('   P only:',[f"{i or ''}|{t[:16]}" for (i,t) in list(onlyp)[:8]])
            if onlyl: print('   L only:',[f"{i or ''}|{t[:16]}" for (i,t) in list(onlyl)[:8]])
        tot[0]+=both; tot[1]+=sum(onlyp.values()); tot[2]+=sum(onlyl.values())
    print('TOTAL common',tot[0],'P-only',tot[1],'L-only',tot[2])
if __name__=='__main__': run()
