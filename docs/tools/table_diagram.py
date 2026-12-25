"""Table diagram as SVG. Used by database_html.py."""
W,R,H=300,25,38
T={}
def t(n,x,y,c,rows):
    T[n]=dict(x=x,y=y,c=c,rows=[r.split('|') for r in rows.split()],h=H+R*len(rows.split())+8)
X=[70,520,970,1420]
B,G,P,O,A=('#3b82f6','#eff6ff'),('#10b981','#ecfdf5'),('#8b5cf6','#f5f3ff'),('#f59e0b','#fff7ed'),('#64748b','#f8fafc')
t('users',X[0],150,B,'id|PK username email email_verified_at password_hash total_score created_at updated_at deleted_at')
t('refresh_tokens',X[0],450,B,'id|PK user_id|FK family_id token_hash expires_at used_at revoked_at created_at')
t('password_resets',X[0],725,B,'id|PK user_id|FK token_hash expires_at used_at created_at')
t('email_verifications',X[0],950,B,'id|PK user_id|FK email token_hash expires_at used_at created_at')
t('media',X[0],1200,A,'id|PK owner_id|FK kind status mime_type size_bytes width height duration_ms raw_key variants error_code created_at ready_at')
t('quizzes',X[1],150,G,'id|PK owner_id|FK title status created_at updated_at deleted_at')
t('questions',X[1],430,G,'id|PK quiz_id|FK position type content time_limit_sec answer_config explanation|A media_id|FK,A created_at updated_at')
t('choices',X[1],815,G,'id|PK question_id|FK position content is_correct')
t('game_sessions',X[2],150,P,'id|PK quiz_id|FK host_id|FK title mode status pin class_label min_players max_players max_spectators max_attempts start_at closes_at shuffle_questions|A shuffle_choices|A powerups_enabled|A started_at ended_at cancel_reason created_at updated_at')
t('session_questions',X[2],815,P,'id|PK session_id|FK position type content time_limit_sec choices answer_key explanation|A media_id|FK,A')
t('session_members',X[3],150,O,'session_id|PK,FK user_id|PK,FK role nickname joined_at left_at')
t('attempts',X[3],400,O,'id|PK session_id|FK user_id|FK member_role|FK attempt_no status end_reason score correct_count total_time_ms final_rank shuffle_seed|A started_at ended_at')
t('session_answers',X[3],815,O,'attempt_id|PK,FK question_id|PK,FK session_id|FK opened_at deadline_at answered_at choice_ids answer_text is_correct response_ms points powerup|A is_suspicious|A')
s=[]
seen=set()
def ry(n,f): return T[n]['y']+H+R*[r[0] for r in T[n]['rows']].index(f)+R/2+3
def e(p,pf,ps,c,cf,cs,via,k=0):
    a=T[p]['x']+(W if ps=='r' else 0); b=T[c]['x']+(W if cs=='r' else 0)
    y1,y2=ry(p,pf)+k,ry(c,cf); pts=[(a,y1)]
    cur=y1
    for q in via:
        if q[0]=='x': pts.append((q[1],cur))
        else: cur=q[1]; pts.append((pts[-1][0],cur))
    pts+= [(pts[-1][0],y2),(b,y2)]
    col=T[p]['c'][0]
    s.append('<polyline fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round" points="%s"/>'%(col,' '.join('%g,%g'%z for z in pts)))
    for x,y,side,l in((a,y1,ps,'1'),(b,y2,cs,'n')):
        if l=='1':
            if (p,ps) in seen: continue
            seen.add((p,ps)); y=ry(p,pf)-(9 if p=='users' and ps=='r' else 0)
        s.append('<text x="%g" y="%g" font-size="14" font-weight="700" fill="%s" text-anchor="middle">%s</text>'%(x+(11 if side=='r' else -11),y-5,col,l))
L=lambda i,o:X[i]+W+o
e('users','id','l','refresh_tokens','user_id','l',[('x',40)])
e('users','id','l','password_resets','user_id','l',[('x',40)])
e('users','id','l','email_verifications','user_id','l',[('x',40)])
e('users','id','r','media','owner_id','r',[('x',L(0,30))],6)
e('users','id','r','quizzes','owner_id','l',[('x',L(0,75))])
e('users','id','r','game_sessions','host_id','l',[('x',L(0,55)),('y',110),('x',L(1,110))],-6)
e('users','id','r','session_members','user_id','l',[('x',L(0,40)),('y',85),('x',L(2,110))],-9)
e('quizzes','id','r','questions','quiz_id','r',[('x',L(1,35))],6)
e('quizzes','id','r','game_sessions','quiz_id','l',[('x',L(1,80))])
e('questions','id','l','choices','question_id','l',[('x',X[1]-35)])
e('media','id','r','questions','media_id','l',[('x',L(0,80))])
e('media','id','r','session_questions','media_id','l',[('x',L(0,55)),('y',1190),('x',L(1,55))],7)
e('game_sessions','id','l','session_questions','session_id','l',[('x',X[2]-62)],-6)
e('game_sessions','id','r','session_members','session_id','l',[('x',L(2,60))])
e('session_questions','id','r','session_answers','question_id','l',[('x',L(2,60))])
e('session_members','user_id','r','attempts','user_id','r',[('x',L(3,35))])
e('attempts','id','r','session_answers','attempt_id','r',[('x',L(3,55))])
for n,b in T.items():
    c,f=b['c'];x,y,h=b['x'],b['y'],b['h'];d=' stroke-dasharray="7 5"' if n=='media' else ''
    s.append(f'<a href="#{n}">')
    s.append(f'<rect x="{x}" y="{y}" width="{W}" height="{h}" rx="10" fill="#fff" stroke="{c}" stroke-width="2.5"{d}/><path d="M{x+2} {y+H}V{y+11}q0-9 9-9H{x+W-11}q9 0 9 9V{y+H}z" fill="{f}"/><text x="{x+14}" y="{y+26}" font-size="18" font-weight="700" fill="#1e293b">{n}</text>')
    if n=='media': s.append(f'<text x="{x+W-14}" y="{y+25}" font-size="14" text-anchor="end" fill="#64748b">nhóm A</text>')
    for i,r in enumerate(b['rows']):
        k=r[1] if len(r)>1 else ''; yy=y+H+R*i+21
        s.append(f'<text x="{x+14}" y="{yy}" font-size="15" fill="{"#64748b" if "A" in k else "#1e293b"}" font-weight="{600 if "PK" in k else 400}">{r[0]}</text><text x="{x+W-14}" y="{yy}" font-size="13" text-anchor="end" fill="#64748b">{k.replace(","," · ")}</text>')
    s.append('</a>')
s.append('<text x="70" y="45" font-size="16" fill="#334155">PK: khoá chính · FK: khoá ngoại · A: cột của nhóm A, thêm sau · 1 – n: một dòng bên này ứng với nhiều dòng bên kia</text>')
SVG='<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1800 1640" role="img" aria-label="Sơ đồ các bảng">'+''.join(s)+'</svg>'
