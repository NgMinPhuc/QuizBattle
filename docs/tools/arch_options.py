"""Draws "River only" next to "River + Kafka" as one HTML page. Usage: python3 arch_options.py > out.html, then screenshot at 2400x1285."""
s=[]
C=dict(b=('#3b82f6','#eff6ff'),g=('#10b981','#ecfdf5'),p=('#8b5cf6','#f5f3ff'),o=('#f59e0b','#fff7ed'),r=('#e11d48','#fff1f2'),n=('#94a3b8','#f8fafc'))
def tx(x,y,t,z=20,w=400,c='#1e293b',a='start'): s.append(f'<text x="{x}" y="{y}" font-size="{z}" font-weight="{w}" fill="{c}" text-anchor="{a}">{t}</text>')
def box(x,y,w,h,t,sub,c,d=0):
    k,f=C[c]; s.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="14" fill="{f}" stroke="{k}" stroke-width="3"{" stroke-dasharray=\"9 6\"" if d else ""}/>')
    y0=y+h/2-(len(sub)*22)/2+8; tx(x+w/2,y0,t,22,700,a='middle')
    for i,l in enumerate(sub): tx(x+w/2,y0+25+i*22,l,17,400,'#64748b','middle')
def ar(p,l='',lx=0,ly=0,c='#475569'):
    s.append(f'<polyline points="{p}" fill="none" stroke="{c}" stroke-width="3" marker-end="url(#{"k" if c!="#475569" else "a"})"/>')
    if l: tx(lx,ly,l,17,500,'#334155','middle')
def zone(y,h,t,f,k): s.append(f'<rect x="20" y="{y}" width="1130" height="{h}" rx="18" fill="{f}"/>'); tx(40,y+32,t,19,700,k)
def panel(ox,title,sub,kafka,notes):
    s.append(f'<g transform="translate({ox},0)"><rect x="0" y="20" width="1170" height="1245" rx="24" fill="#fff" stroke="#cbd5e1" stroke-width="2"/>')
    tx(40,70,title,30,700); tx(40,102,sub,19,400,'#64748b')
    zone(125,440,'Đường live: hai phương án giống hệt nhau','#f1f7ff','#1d4ed8')
    box(40,180,200,100,'Trình duyệt',['React'],'b'); box(310,180,200,100,'Traefik',['cửa vào duy nhất'],'n')
    box(590,180,220,100,'game-api',['luật, giờ, điểm'],'g'); box(890,180,225,100,'Redis',['trạng thái tạm','của trận'],'o')
    box(310,420,200,110,'Centrifugo',['giữ WebSocket'],'p'); box(590,420,220,110,'realtime-gateway',['chỉ truyền tin'],'p')
    box(890,420,225,110,'PostgreSQL',['tài khoản, quiz, kết quả']+(['+ việc River + outbox'] if kafka else ['+ việc River']),'o')
    ar('240,230 307,230'); ar('510,230 587,230','/api',548,220); ar('810,215 887,215')
    ar('410,280 410,417','/connection',360,350); ar('700,280 700,417','gRPC',730,350)
    ar('590,455 513,455','gửi tin',551,445); ar('510,500 587,500','duyệt chat',550,550)
    ar('810,250 850,250 850,475 887,475')
    zone(585,430,'Việc nền (nhóm A): chỉ phần này khác nhau','#fffaf0','#b45309')
    ar('1002,530 1002,642')
    box(890,645,225,100,'River',['hàng đợi việc, nằm sẵn','trong PostgreSQL'],'o'); box(590,645,220,100,'media-worker',['xử lý ảnh, video'],'g',1); box(310,645,200,100,'SeaweedFS',['kho file'],'o',1)
    ar('890,695 813,695'); ar('590,695 513,695')
    if kafka:
        R='#e11d48'
        ar('1115,475 1140,475 1140,855 1118,855',c=R)
        box(890,805,225,100,'outbox relay',['goroutine trong game-api'],'g',1); ar('890,855 813,855',c=R)
        box(590,805,220,100,'KAFKA',['quiz.session.finished'],'r',1); ar('590,840 513,840',c=R)
        box(310,790,200,90,'stats-consumer',['xếp hạng chung'],'g',1)
        ar('590,885 550,885 550,945 513,945',c=R); box(310,905,200,80,'consumer khác',['thêm sau nếu cần'],'n',1)
        tx(590,950,'Kafka chết: sự kiện nằm chờ ở outbox,',17,500,'#be123c'); tx(590,974,'trận live vẫn chạy bình thường.',17,500,'#be123c')
    else:
        ar('890,725 850,725 850,855 813,855'); box(590,805,220,100,'stats-worker',['xếp hạng chung,','khi tính trực tiếp chậm'],'g',1)
        tx(40,850,'Không thêm service hàng đợi nào.',17,500,'#047857'); tx(40,874,'Việc được ghi cùng transaction kết thúc trận,',17,500,'#047857'); tx(40,898,'nên không cần outbox riêng.',17,500,'#047857')
    y=1062
    for h,c,ls in notes:
        tx(40,y,h,20,700,c); y+=30
        for l in ls: tx(56,y,'• '+l,18,400,'#334155'); y+=27
        y+=12
    s.append('</g>')
panel(15,'Phương án 1: chỉ River (đang chọn)','Đúng như docs hiện tại. River là thư viện Go, dùng luôn PostgreSQL làm hàng đợi.',0,[
 ('Được','#047857',['Ít thứ phải vận hành nhất, không tốn thêm RAM cho broker','Đủ cho mọi tính năng đang có trong PRD','Thử lại từng việc, hợp với chuyển mã video']),
 ('Mất','#be123c',['Mỗi việc chỉ một worker nhận; thêm bên nhận thì phải ghi thêm việc','Không trình diễn được Kafka'])])
panel(1215,'Phương án 2: River + Kafka phụ (để sau)','Mô hình 2 đã rút gọn. Nét đỏ là phần thêm so với phương án 1.',1,[
 ('Được','#047857',['Nhiều consumer cùng đọc một sự kiện, thêm bên nhận không sửa game-api','Đọc lại được sự kiện cũ trong thời hạn lưu','Học và demo được Kafka']),
 ('Mất','#be123c',['Thêm Kafka, bảng outbox, relay, consumer và chống xử lý trùng','RAM thêm khoảng 0,35–1,2 GB (ước tính, chưa đo); máy có 8 GB'])])
print('<!doctype html><meta charset="utf-8"><style>body{margin:0;background:#f8fafc}svg{display:block;font-family:Helvetica,Arial,sans-serif}</style><svg width="2400" height="1285" viewBox="0 0 2400 1285"><defs>'+''.join(f'<marker id="{i}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10z" fill="{c}"/></marker>' for i,c in(('a','#475569'),('k','#e11d48')))+'</defs>'+''.join(s)+'</svg>')
