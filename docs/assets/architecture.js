// Shared diagram source: docs/technical/realtime-map.html and docs/images/architecture.html.
// Edit here then run: make diagrams NAME=architecture
// Full deploy system, expanding both Centrifugo nodes to show internals. Two versions:
// - actual (default): 4 Redis, 1 PostgreSQL, matching compose.yaml
// - target (?ban=mong-muon): 5 Redis, 2 PostgreSQL, for reference only, not implemented
const WANT=new URLSearchParams(location.search).get('ban')=='mong-muon';
const FR1=[[20,322,492,252,'Centrifugo 1'],[752,322,492,252,'Centrifugo 2']];
const ZN1=[...WANT?[[20,632,492,120,'Cặp Redis 1 · realtime'],[752,632,492,120,'Cặp Redis 2 · realtime']]:[[20,632,706,120,'Realtime'],[242,640,266,104,'Redis phụ'],[752,632,492,120,'Ảnh, video']],[20,846,1224,122,'Theo dõi hệ thống']];
const VB1=[0,6,1264,1002];
const NODES1={
d1:[36,16,140,50,'Chi','phòng 7350','Người chơi phòng 7350, đang nối vào Centrifugo 1.'],
b1:[196,16,140,50,'An','phòng 4821','Người chơi phòng 4821, đang nối vào Centrifugo 1. Gửi đáp án qua REST, nhận câu hỏi qua WebSocket.'],
b2:[928,16,140,50,'Bình','phòng 4821','Người chơi phòng 4821, đang nối vào Centrifugo 2.'],
d2:[1088,16,140,50,'Dũng','phòng 7350','Người chơi phòng 7350, đang nối vào Centrifugo 2.'],
t:[36,108,1192,46,'Traefik','cửa vào duy nhất','Cửa vào duy nhất: WebSocket vào Centrifugo, /api vào game-api, còn lại vào web. Bỏ qua Centrifugo đang chết.'],
w:[36,208,140,50,'web','trang React','Trả các file giao diện cho trình duyệt.'],
a:[557,208,150,50,'game-api','luật chơi, điểm','Giữ thời gian, luật chơi và điểm. Không tin giờ hay điểm do trình duyệt gửi lên.'],
rg:[330,208,160,50,'Redis game','trạng thái ván','Chỉ game-api dùng: trạng thái ván, PIN, giới hạn số lần thử. Tách khỏi Redis của realtime để app khác không ảnh hưởng tới ván chơi. Không có bản phụ: chết thì Docker bật lại, đọc dữ liệu từ đĩa.'],
g:[557,362,150,118,'Gateway','token, duyệt chat','Nơi duy nhất ngoài Centrifugo giữ khoá Centrifugo. Quyền chat được lưu ở Redis của realtime.'],
p:[557,504,150,50,'PostgreSQL','dữ liệu, River','Tài khoản, bộ câu hỏi, ván chơi, điểm và hàng đợi River. Redis mất tin thì dữ liệu gốc vẫn ở đây.'],
ml:[1088,208,140,50,'Gmail SMTP','gửi email','game-api gửi email xác nhận và link đặt lại mật khẩu qua đây. Dịch vụ ngoài.'],
m:[557,632,150,50,'media-worker','ảnh, video','Lấy việc từ hàng đợi River trong PostgreSQL, xử lý bằng FFmpeg. Nhóm A, chưa có code.'],
f:[557,712,150,50,'SeaweedFS','kho file','Giữ file gốc ở khu riêng tư, file đã xử lý ở khu công khai. Nhóm A, chưa có trong Compose.'],
r1:[256,674,240,54,'Redis 1','chính · quyền chat, kênh','Giữ quyền chat và một phần kênh: lịch sử tin, ai online.'],
q1:[36,674,160,54,'Redis 1 phụ','chép theo','Chép theo Redis 1, lên thay khi Redis 1 chết.'],
r2:[768,674,240,54,'Redis 2','chính · kênh','Giữ phần kênh còn lại: lịch sử tin, ai online. Centrifugo tự chia theo tên kênh, mỗi kênh chỉ nằm ở một Redis chính.'],
q2:[1068,674,160,54,'Redis 2 phụ','chép theo','Chép theo Redis 2, lên thay khi Redis 2 chết.'],
s:[36,784,1192,46,'Sentinel','3 bản, canh Redis của realtime','Ít nhất 2 bản đồng ý thì mới đổi Redis chính. Mỗi Redis chính đổi riêng. Câu hỏi không đi qua đây.'],
ex:[36,882,200,50,'Exporter','Redis, PostgreSQL','redis_exporter và postgres_exporter cho Prometheus đọc số liệu của mọi Redis và PostgreSQL. Đường nối không vẽ.'],
pm:[284,882,200,50,'Prometheus','số đo','Lấy số đo đều đặn, kể cả từ hai Centrifugo: số kết nối, tin mỗi giây, độ trễ.'],
gf:[532,882,200,50,'Grafana','xem tất cả','Trang xem chung cho số đo, log và đường đi của yêu cầu.'],
lk:[780,882,200,50,'Loki, Tempo','log, đường đi yêu cầu','Loki lưu log. Tempo lưu đường đi của một yêu cầu qua game-api và gateway.'],
ot:[1028,882,200,50,'OpenTelemetry','nhận từ code','Collector nhận log và trace từ game-api, gateway rồi gửi sang Loki và Tempo. Đường nối từ code không vẽ.']};
const PG='Tài khoản, bộ câu hỏi, ván chơi, điểm và hàng đợi River. Redis mất tin thì dữ liệu gốc vẫn ở đây.';
Object.assign(NODES1,WANT?{
p:[782,208,150,50,'PostgreSQL','của game',PG+' Chỉ game-api và media-worker dùng.'],
p2:[557,504,150,50,'PostgreSQL','của realtime','Giữ lệnh báo tin chờ gửi của mọi app. Chỉ gateway ghi vào, Centrifugo lấy ra. App không nối thẳng vào đây.']
}:{
r1:[36,674,180,54,'Redis 1','chính · quyền chat',NODES1.r1[6]],
r2:[534,674,180,54,'Redis 2','chính · kênh',NODES1.r2[6]],
q1:[254,674,116,54,'Phần 1','chép Redis 1','Nửa đầu của container Redis phụ, chép theo Redis 1 và lên thay khi Redis 1 chết. Phải chia hai phần vì một Redis chỉ chép được theo một Redis chính.'],
q2:[380,674,116,54,'Phần 2','chép Redis 2','Nửa sau của container Redis phụ, chép theo Redis 2 và lên thay khi Redis 2 chết.'],
m:[780,674,190,54,'media-worker','ảnh, video',NODES1.m[6]],
f:[1026,674,190,54,'SeaweedFS','kho file',NODES1.f[6]]});
// Dashed border: no code yet or external service
const LATER1=[...WANT?['p2']:[],'w','a','ml','g','m','f'];
// Static labels next to connectors
const TEXT1=[[116,186,'giao diện'],[642,186,'/api'],[276,300,'WebSocket'],[1008,300,'WebSocket'],[642,300,'gRPC'],[24,996,'Ô viền đứt: chưa có code hoặc là dịch vụ ngoài. Đường nét đứt: làm sau.']];
const EDGES1={'d1-t':'M106 66V108','b1-t':'M266 66V108','b2-t':'M998 66V108','d2-t':'M1158 66V108','t-w':'M106 154V208','t-a':'M632 154V208','a-g':'M632 258V362','a-p':'M707 240H730V529H707','a-ml':'M707 224H1088','a-rg':'M557 233H490','g-r1':'M557 470H534V701H496','p-m':'M632 554V632','m-f':'M632 682V712',
'r1-q1':'M256 701H196','r2-q2':'M1008 701H1068','s-r1':'M376 784V728','s-q1':'M116 784V728','s-r2':'M888 784V728','s-q2':'M1148 784V728',
'ex-pm':'M236 907H284','pm-gf':'M484 907H532','lk-gf':'M780 907H732','ot-lk':'M1028 907H980'};
[['1',36,196,356],['2',1088,928,768]].forEach(([n,out,mid,inn])=>{const L=n=='1',m=mid+70,X=L?x=>x:x=>1264-x;
 const put=(k,x,y,a,b,i)=>NODES1[k+n]=[x,y,140,46,a,b,i];
 put('au',out,362,'Authentication','5 · xem token','Kiểm tra token kết nối và token kênh, đều sống 15 phút. Token do gateway cấp.');
 put('c',mid,362,'Connection','1 · giữ kết nối',L?'Connection Manager: đang giữ An và Chi.':'Connection Manager: đang giữ Bình và Dũng.');
 put('px',inn,362,'Proxy','7 · hỏi quyền chat','Có người gửi chat thì hỏi gateway trước khi phát.');
 put('ob',out,506,'Observability','8 · số đo','Đưa số đo ra /metrics cho Prometheus.');
 put('cf',mid,434,'Channel','6 · luật kênh','Channel Features: quiz giữ 100 tin trong 5 phút, quizstate giữ 1 tin mới nhất, chat giữ 50 tin.');
 put('sa',inn,434,'Server API','3 · nhận lệnh','Chỉ gateway có API key để gọi.');
 put('en',mid,506,'Engine','2 · nối Redis','Lưu và phát tin qua Redis. Hỏi Sentinel để biết Redis nào đang là chính.');
 put('as',inn,506,'Consumer','4 · tự lấy tin','Built-in consumer: tự lấy lệnh báo tin từ một bảng trong PostgreSQL. Hai bản cùng bật, mỗi lệnh chỉ một bản xử lý.');
 const e=(k,q)=>EDGES1[k]='M'+q.map(([x,y])=>X(x)+' '+y).join('L');
 e(`t-c${n}`,[[266,154],[266,362]]);e(`c${n}-au${n}`,[[196,376],[176,376]]);e(`c${n}-px${n}`,[[336,385],[356,385]]);e(`px${n}-g`,[[496,385],[557,385]]);e(`g-sa${n}`,[[557,457],[496,457]]);
 e(`sa${n}-cf${n}`,[[356,457],[336,457]]);e(`c${n}-cf${n}`,[[266,408],[266,434]]);e(`cf${n}-en${n}`,[[266,480],[266,506]]);e(`en${n}-c${n}`,[[196,529],[186,529],[186,396],[196,396]]);
 e(`as${n}-cf${n}`,[[380,506],[320,480]]);e(`p-as${n}`,[[557,529],[496,529]]); EDGES1[`ob${n}-pm`]=L?'M36 529H8V952H384V932':'M1228 529H1256V952H384V932';
 });
// Both Centrifugo nodes connect to every primary Redis
Object.assign(EDGES1,{'en1-r1':'M296 552V674','en2-r1':'M944 552V592H440V674','en1-r2':'M322 552V612H908V674','en2-r2':'M968 552V674',
'en1-q1':'M216 552V622H160V674','en2-q1':'M1048 552V602H182V674','en1-q2':'M216 552V602H1124V674','en2-q2':'M1048 552V622H1148V674'});
if(WANT){
 Object.assign(EDGES1,{'a-p':'M707 240H782','a-ml':'M707 222H744V174H1158V208','p-m':'M857 258V292H730V657H707','g-p2':'M632 480V504','p2-as1':EDGES1['p-as1'],'p2-as2':EDGES1['p-as2']});
 delete EDGES1['p-as1'];delete EDGES1['p-as2'];
}else{
 Object.assign(EDGES1,{'p-m':'M632 554V618H875V674','m-f':'M970 701H1026','g-r1':'M557 470H534V598H166V674',
 'en1-r1':'M206 552V674','en2-r1':'M944 552V584H126V674','en1-r2':'M322 552V610H580V674','en2-r2':'M968 552V598H660V674',
 'r1-q1':'M216 701H254','r2-q2':'M534 701H496','s-r1':'M126 784V728','s-q1':'M312 784V728','s-q2':'M438 784V728','s-r2':'M624 784V728',
 'en1-q1':'M296 552V674','en2-q1':'M1048 552V591H330V674','en1-q2':'M310 552V624H420V674','en2-q2':'M984 552V604H460V674'});
}
// Shown only when the standby Redis has taken over
const HID1=['en1-q1','en2-q1','en1-q2','en2-q2'];

const NS='http://www.w3.org/2000/svg',mk=(t,at,p,x)=>{const e=document.createElementNS(NS,t);for(const k in at)e.setAttribute(k,at[k]);if(x)e.textContent=x;if(p)p.append(e);return e};
document.head.insertAdjacentHTML('beforeend',`<style>
/* Soft pink for realtime, cream white for the rest */
svg{--cv:#b98577;--fv:var(--main-soft);--cn:#d3bfb2;--fn:var(--card);
--ln:#8a7267;font-family:system-ui,Helvetica,Arial,sans-serif}
.node{--c:var(--cn);--f:var(--fn)}.kv{--c:var(--cv);--f:var(--fv)}
.bx{fill:var(--f);stroke:var(--c);stroke-width:1.8}.in .bx{fill:var(--card);stroke-opacity:.55;stroke-width:1.4}
.nm{text-anchor:middle;fill:var(--ink);font-size:19px;font-weight:650}.sub{text-anchor:middle;font-size:15px;fill:var(--mute)}
.fr{fill:var(--fv);fill-opacity:.55;stroke:var(--cv);stroke-opacity:.7;stroke-width:1.8}.frt{fill:var(--main);font-size:18px;font-weight:700}
.fr.o{fill:var(--mute);fill-opacity:.07;stroke:var(--cn)}.frt.o{fill:var(--mute)}
.zn{fill:var(--mute);fill-opacity:.07}.znt{fill:var(--mute);font-size:16px;font-weight:650}
.later .bx{stroke-dasharray:7 5}
.ov{fill:none;stroke:var(--ln);stroke-width:2;stroke-linejoin:round}.ov.ds{stroke-dasharray:6 5}
.lb{font-size:15px;fill:var(--mute)}
</style>`);
const kind=k=>k=='g'?'v':/^(au|c|px|ob|cf|sa|en|as)[12]$/.test(k)?'v in':'n';
// Round corners on polyline paths
function soft(d){const q=[];let x=0,y=0;for(const[,c,a]of d.matchAll(/([MLHV])([^MLHV]*)/g)){const n=a.trim().split(/[ ,]+/).map(Number);if(c=='H')x=n[0];else if(c=='V')y=n[0];else[x,y]=n;q.push([x,y])}
 let o='M'+q[0].join(' ');for(let i=1;i<q.length-1;i++){const[p,c,n]=[q[i-1],q[i],q[i+1]],to=(t)=>{const l=Math.hypot(t[0]-c[0],t[1]-c[1]),r=Math.min(10,l/2);return[c[0]+(t[0]-c[0])*r/l,c[1]+(t[1]-c[1])*r/l].join(' ')};o+=`L${to(p)}Q${c.join(' ')} ${to(n)}`}
 return o+'L'+q[q.length-1].join(' ')}
function node(k,[x,y,w,h,a,b],p,cls=''){const m=x+w/2,g=mk('g',{class:`node box k${kind(k)} ${cls}`},p);mk('rect',{class:'bx',x,y,width:w,height:h,rx:11},g);
 if(a)mk('text',{x:m,y:y+(b?h/2-1:h/2+7),class:'nm'},g,a);
 return{g,s:mk('text',{x:m,y:y+(a?h/2+17:h/2+5),class:'sub'},g,b)}}
function frames(fr,p,cls='fr',tc='frt'){for(const[x,y,w,h,n,c='']of fr){mk('rect',{class:cls+c,x,y,width:w,height:h,rx:16},p);mk('text',{class:tc+c,x:x+16,y:y+25},p,n)}}

// Diagram background: frames, regions and static labels
function base(p){frames(ZN1,p,'zn','znt');frames(FR1,p);for(const[x,y,t]of TEXT1)mk('text',{x,y,class:'lb'},p,t)}
const later=k=>LATER1.includes(k)?'later':'',dash=k=>/^p2?-as/.test(k)?' ds':'';
// Static diagram for PNG: no animation so it uses arrows
function still(svg){svg.setAttribute('viewBox',VB1.join(' '));
 const mm=mk('marker',{id:'ar',viewBox:'0 0 10 10',refX:9,refY:5,markerWidth:5,markerHeight:5,orient:'auto'},mk('defs',{},svg));mk('path',{d:'M0 0L10 5L0 10z',style:'fill:var(--ln)'},mm);
 base(svg);
 for(const k in EDGES1)if(!HID1.includes(k))mk('path',{d:soft(EDGES1[k]),class:'ov'+dash(k),'marker-end':'url(#ar)'},svg);
 for(const k in NODES1)node(k,NODES1[k],svg,later(k))}
