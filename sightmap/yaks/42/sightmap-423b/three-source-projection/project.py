"""Three-source projection experiment (Burrito, SwiftUI).
P side (no SDK): in-process accessibility tree from the injected probe (+ layer frames when needed).
L side (lidar):  FS snapshot (lens=full) projected by the candidate rule.
Both are reduced to the same normalized tree: nodes {kind, id, text, kids}."""
import json,re,sys
TRAIT={1:'button',2:'link',4:'img',8:'selected',64:'text',128:'summary',256:'disabled',512:'updates',2048:'adjustable',4096:'direct',65536:'header'}
def kind_from_traits(tr):
    tr=tr or 0
    if tr&1: return 'button'
    if tr&2: return 'link'
    if tr&64: return 'text'
    if tr&65536: return 'heading'
    if tr&4: return 'img'
    return None
# ---------- P: probe a11y ----------
def load_p(path):
    meta=json.load(open(path))['result']['meta']; sw,sh=meta['screen']['w'],meta['screen']['h']
    def inscreen(f): return f and f[2]>0 and f[3]>0 and f[0]<sw and f[1]<sh and f[0]+f[2]>0 and f[1]+f[3]>0
    def conv(n):
        cls=n.get('cls','').split('.')[-1]; ident=n.get('id','') or ''; label=n.get('label','') or ''
        kids=[]
        for k in n.get('kids',[]): kids+=conv(k)
        tr=n.get('tr') if 'tr' in n else n.get('traits')
        is_ax=cls=='AccessibilityNode' or cls in('UILabel','UIButton','UITextField','UISwitch') or n.get('el') or ident or label
        if not is_ax: return kids
        if ident in ('AdditionalDimmingOverlay',) or 'scroll bar' in label or cls=='_UIScrollViewScrollIndicatorView': return kids
        f=n.get('f')
        kind=kind_from_traits(tr)
        if cls=='_UITabButton': kind='tab'
        if cls in ('UITabBar',): kind='tablist'
        if cls=='UIKitNavigationBar': kind='navigation'
        if cls in('UIImageView',): kind='img'
        if cls=='UITextField': kind='textbox'
        if cls=='UISwitch': kind='switch'
        node=dict(kind=kind or ('group' if kids or ident else 'text' if label else 'group'),id=ident,text=label,kids=kids,f=f)
        return [node]
    roots=[]
    for r in meta['ax']: roots+=conv(r)
    def prune(n):
        n['kids']=[prune(k) for k in n['kids']]; n['kids']=[k for k in n['kids'] if k]
        return n
    # drop off-screen and exact duplicates (same kind/id/text/frame)
    def clean(n):
        seen=set(); out=[]
        byfl={}
        for k in n['kids']:
            fk=(k['kind'],k['text'],tuple(round(x) for x in (k['f'] or [])))
            if k['f'] and fk in byfl:
                j=byfl[fk]
                if k['id'] and not j['id']: j['id']=k['id']
                continue
            byfl[fk]=k
        for k in list(byfl.values()) if False else n['kids']:
            if k['f'] and not any(k is v for v in byfl.values()): continue
            if k['f'] and not inscreen(k['f']): continue
            key=(k['kind'],k['id'],k['text'],tuple(round(x) for x in (k['f'] or [])))
            if key in seen: continue
            seen.add(key); out.append(clean(k))
        n['kids']=out; return n
    top=dict(kind='root',id='',text='',kids=roots,f=None)
    return clean(prune(top))
# ---------- L: lidar ----------
CHROME=('uikit.','_ttcc5uikit','uisdf','uilayoutcontainer','uitransitionview','uiviewcontrollerwrapper','uidropshadow','cabackdrop','_uimaterial','glassgroup','uiimageview#Additional','navigationbar','_uinavigationbar','_ttc5uikit','_uicollectionviewlistseparator','_uicollectionviewlistlayoutsection','uiapplication')
def parse_l(path):
    root={'role':'root','kids':[],'d':-1}; st=[root]
    for l in open(path).read().split('\n'):
        m=re.match(r'^(\s*)\[(\S+) (\d+)\](?: "([^"]*)")?((?: masked| excluded| selected| checked| unchecked| disabled)*)(?: bounds=\S+)? selector=(.*)$',l)
        if not m: continue
        sel=m.group(6); i=re.search(r'#([^\[\s]+)',sel)
        n={'d':len(m.group(1))//2,'role':m.group(2),'text':(m.group(4) or '').replace('^',' '),'flags':m.group(5).strip(),'sel':sel,'id':i.group(1) if i else '','kids':[]}
        while st[-1]['d']>=n['d']: st.pop()
        st[-1]['kids'].append(n); st.append(n)
    return root

# ---------- the candidate rule, applied to either side ----------
CONTROL={'button','tab','link','textbox','switch','slider','checkbox','radio'}
def L_to_norm(n):
    """lidar node -> list of normalized nodes."""
    kids=[]
    for k in n['kids']: kids+=L_to_norm(k)
    if n['role']=='root': return [dict(kind='root',id='',text='',kids=kids)]
    if any(c in n['sel'] for c in CHROME) and not (n['id'] or n['text']): return kids
    if n['id']=='AdditionalDimmingOverlay': return kids
    role=n['role']; ident=n['id']; text=n['text']
    sem=role in CONTROL or role in ('text','heading','img','list','tablist','navigation','link')
    if not (ident or text or sem): return kids
    if '_uitabbutton' in n['sel'] and role=='button': role='tab'
    if role[:1].isupper(): role='swiftui'   # a corpus component name replaced the node's role
    kind={'region':'group','swiftui':'group','modifiedcontent':'group','hstack':'group','vstack':'group'}.get(role,role)
    if kind=='group' and text and not kids and not ident: kind='text'
    return [dict(kind=kind,id=ident,text=text,kids=kids)]
def fold(n):
    """The shared structural rules (thesis), applied identically to both sides.
    R1 an id-only wrapper over exactly one node hands its id to that node and disappears.
    R2 a control whose only content is a single text node takes the text and drops the node.
    R3 a node with no id and no own text whose only child is the same kind collapses into it.
    R4 drop an exact duplicate sibling (same kind, id, text)."""
    kk=[]
    for k in n['kids']:
        k=fold(k)
        kk+= k['kids'] if k['kind']=='splice' else [k]
    n['kids']=kk
    # R8 a control's icon child (img with no id) is part of the control, not a component
    if n['kind'] in CONTROL: n['kids']=[k for k in n['kids'] if not (k['kind']=='img' and not k['id'] and not k['kids'])]
    seen=[]; out=[]
    for k in n['kids']:
        key=(k['kind'],k['id'],k['text'])
        if key in seen and not k['kids']: continue
        seen.append(key); out.append(k)
    n['kids']=out
    n['kids']=[k for k in n['kids'] if not (k['kind'] in ('text',n['kind']) and not k['kids'] and not k['id'] and k['text']==n['text'] and n['kind']!='root')]
    # R2
    if n['kind'] in CONTROL and not n['text'] and len(n['kids'])==1 and n['kids'][0]['kind']=='text' and not n['kids'][0]['kids'] and not n['kids'][0]['id']:
        n['text']=n['kids'][0]['text']; n['kids']=[]
    # R1
    if n['kind']=='group' and n['id'] and not n['text'] and len(n['kids'])==1 and not n['kids'][0]['id']:
        c=n['kids'][0]; c['id']=n['id']; return c
    # same id parent/child
    if n['id'] and len(n['kids'])==1 and n['kids'][0]['id']==n['id']:
        c=n['kids'][0]
        if not c['text'] and n['text']: c['text']=n['text']
        return c
    # R3a: parent and sole child with same kind and same text/empty text are one node
    if len(n['kids'])==1 and n['kids'][0]['kind']==n['kind'] and n['kids'][0]['text'] in ('',n['text']) and not (n['id'] and n['kids'][0]['id'] and n['id']!=n['kids'][0]['id']):
        c=n['kids'][0]; c['id']=c['id'] or n['id']; c['text']=c['text'] or n['text']; return c
    # R9 an unnamed, untexted group is scaffolding: splice its children up
    if n['kind']=='group' and not n['id'] and not n['text'] and n['kids']:
        return dict(kind='splice',id='',text='',kids=n['kids'])
    # R10 a navigation bar takes its title from its heading/text child
    if n['kind']=='navigation' and not n['text'] and any(k['kind']=='heading' for k in n['kids']):
        h=[k for k in n['kids'] if k['kind']=='heading'][0]; n['text']=h['text']; n['kids']=[k for k in n['kids'] if k is not h]
    if n['kind']=='navigation': n['kids']=[k for k in n['kids'] if not (k['kind']=='navigation' and k['text']==n['text'])]
    # R11 a leaf group with id and text is a text node (SwiftUI Text carrying .accessibilityIdentifier)
    if n['kind']=='group' and n['id'] and n['text'] and not n['kids']: n['kind']='text'
    # R12 an id-bearing group over buttons that are all one control (same label or unnamed) is that control
    if n['kind']=='group' and n['id'] and n['kids'] and all(k['kind']=='button' and not k['kids'] for k in n['kids']):
        t={k['text'] for k in n['kids']}-{''}
        if len(t)<=1: return dict(kind='button',id=n['id'],text=(t.pop() if t else n['text']),kids=[])
    # R5 unnamed list/section scaffolding is not an accessibility node: splice children up (a lone text keeps its text)
    if n['kind'] in ('list','section') and not n['id']:
        return dict(kind='splice',id='',text='',kids=n['kids']) if n['kids'] else (dict(kind='text',id='',text=n['text'],kids=[]) if n['text'] else dict(kind='splice',id='',text='',kids=[]))
    # R6 an id-bearing group whose sole child is a control with the same label hands its id to the control
    if n['kind']=='group' and n['id'] and len(n['kids'])==1 and n['kids'][0]['kind'] in CONTROL and n['kids'][0]['text']==n['text']:
        c=n['kids'][0]; c['id']=n['id']; return c
    # R7 an unnamed control wrapping a single control collapses into it
    if n['kind'] in CONTROL and not n['id'] and not n['text'] and len(n['kids'])==1 and n['kids'][0]['kind'] in CONTROL: return n['kids'][0]
    # R3
    if not n['id'] and not n['text'] and len(n['kids'])==1 and n['kids'][0]['kind']==n['kind']:
        return n['kids'][0]
    # bare group wrapper with one child: collapse
    if n['kind']=='group' and not n['id'] and not n['text'] and len(n['kids'])==1:
        return n['kids'][0]
    return n
def show(n,d=0,out=None):
    if out is None: out=[]
    if n['kind']!='root':
        out.append('  '*d+f"{n['kind']}"+(f"[{n['id']}]" if n['id'] else '')+(f' "{n["text"][:26]}"' if n['text'] else ''))
    for k in n['kids']: show(k,d+(0 if n['kind']=='root' else 1),out)
    return out
def count(n): return sum(1+count(k) for k in n['kids'])
