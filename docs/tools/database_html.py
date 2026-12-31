"""Build docs/technical/database.html from the migrations and data.md."""
import glob, html, re, sys
from pathlib import Path

sys.dont_write_bytecode = True
from table_diagram import SVG, T

ROOT = Path(__file__).resolve().parents[2]
doc = (ROOT / 'docs/technical/data.md').read_text()
sql = ''.join(re.sub(r'--.*', '', Path(f).read_text())
              for f in sorted(glob.glob(str(ROOT / 'backend/game/migrations/*.up.sql'))))
THEME = (ROOT / 'docs/assets/theme.css').read_text()

GROUPS = [
    ('Người dùng', '#cdb6a8', ['users', 'refresh_tokens', 'password_resets', 'email_verifications']),
    ('Bộ câu hỏi', '#7a4a3e', ['quizzes', 'questions', 'choices', 'media']),
    ('Trận đấu', '#76625b', ['game_sessions', 'session_questions', 'session_members', 'attempts', 'session_answers']),
]
ABOUT = {
    'users': 'Tài khoản của mọi người, host và người chơi dùng chung.',
    'refresh_tokens': 'Các phiên đăng nhập.',
    'password_resets': 'Các link đặt lại mật khẩu đã gửi qua email.',
    'email_verifications': 'Các link xác nhận email đã gửi.',
    'quizzes': 'Bộ câu hỏi và chủ của nó.',
    'questions': 'Câu hỏi trong quiz.',
    'choices': 'Lựa chọn của từng câu. Câu điền chữ không dùng bảng này.',
    'media': 'Ảnh và video đã tải lên. Làm ở nhóm A.',
    'game_sessions': 'Mỗi lần mở quiz là một dòng.',
    'session_questions': 'Bản chụp câu hỏi lúc tạo trận.',
    'session_members': 'Ai ở trong trận, vai người chơi hay người xem.',
    'attempts': 'Một lượt chơi, dùng cho cả live và async.',
    'session_answers': 'Từng câu trả lời.',
}
COMMON = {'id': 'Mã của dòng, UUIDv7.', 'created_at': 'Lúc tạo.', 'updated_at': 'Lúc sửa gần nhất.'}
# Columns that share one bullet in data.md get their own wording here.
OWN = {
    'users.password_hash': 'Mật khẩu đã băm bằng bcrypt.',
    'refresh_tokens.user_id': 'Phiên này của ai.',
    'refresh_tokens.token_hash': 'Bản băm của token, duy nhất. Không lưu token gốc.',
    'refresh_tokens.expires_at': 'Lúc hết hạn.',
    'refresh_tokens.used_at': 'Lúc đã đổi sang token mới.',
    'refresh_tokens.revoked_at': 'Lúc bị thu hồi.',
    'password_resets.user_id': 'Link này của ai.',
    'password_resets.token_hash': 'Bản băm của mã trong link. Không lưu mã gốc.',
    'password_resets.expires_at': 'Lúc hết hạn, 30 phút sau khi tạo.',
    'password_resets.used_at': 'Lúc đã dùng hoặc bị thay bằng link mới.',
    'email_verifications.user_id': 'Link này của ai.',
    'email_verifications.token_hash': 'Bản băm của mã trong link. Không lưu mã gốc.',
    'email_verifications.expires_at': 'Lúc hết hạn, 24 giờ sau khi tạo.',
    'email_verifications.used_at': 'Lúc đã dùng hoặc bị thay bằng link mới.',
    'questions.quiz_id': 'Thuộc quiz nào.',
    'questions.answer_config': 'Các đáp án chấp nhận, chỉ có ở câu điền chữ.',
    'questions.explanation': 'Lời giải thích, hiện sau khi câu đóng.',
    'questions.media_id': 'Ảnh hoặc video của câu.',
    'choices.question_id': 'Thuộc câu nào.',
    'choices.content': 'Nội dung lựa chọn.',
    'media.mime_type': 'Loại file.',
    'media.size_bytes': 'Dung lượng.',
    'media.width': 'Chiều rộng, có sau khi xử lý.',
    'media.height': 'Chiều cao, có sau khi xử lý.',
    'media.duration_ms': 'Độ dài video, bắt buộc khi đã `ready`.',
    'media.variants': 'Địa chỉ các bản đã xử lý.',
    'media.error_code': 'Lý do khi xử lý lỗi.',
    'media.ready_at': 'Lúc xử lý xong.',
    'game_sessions.quiz_id': 'Mở từ quiz nào.',
    'game_sessions.host_id': 'Ai mở trận.',
    'game_sessions.min_players': 'Số người chơi ít nhất để bắt đầu.',
    'game_sessions.max_players': 'Số người chơi tối đa.',
    'game_sessions.max_spectators': 'Số người xem tối đa. Async luôn là 0.',
    'game_sessions.class_label': 'Nhãn lớp.',
    'game_sessions.started_at': 'Lúc trận thật sự chạy.',
    'game_sessions.ended_at': 'Lúc trận kết thúc hoặc bị huỷ.',
    'game_sessions.shuffle_questions': 'Có xáo câu hỏi không.',
    'game_sessions.shuffle_choices': 'Có xáo đáp án không.',
    'game_sessions.powerups_enabled': 'Có bật power-up không.',
    'session_questions.session_id': 'Thuộc trận nào.',
    'session_questions.choices': 'Các lựa chọn, không kèm đáp án đúng.',
    'session_questions.answer_key': 'Đáp án đúng. Không gửi cho người chơi khi câu còn mở.',
    'session_questions.explanation': 'Lời giải thích, chép từ `questions`.',
    'session_questions.media_id': 'Ảnh hoặc video, chép từ `questions`.',
    'session_members.session_id': 'Trận nào.',
    'session_members.user_id': 'Người nào. Mỗi người một dòng trong mỗi trận.',
    'session_members.joined_at': 'Lúc vào trận.',
    'session_members.left_at': 'Lúc chủ động rời khi trận đang chạy. Rời ở sảnh thì xoá dòng.',
    'attempts.session_id': 'Lượt thuộc trận nào.',
    'attempts.user_id': 'Lượt của ai.',
    'attempts.attempt_no': 'Lượt thứ mấy. Live luôn là 1.',
    'attempts.score': 'Tổng điểm của lượt, cập nhật sau mỗi câu.',
    'attempts.correct_count': 'Số câu đúng.',
    'attempts.total_time_ms': 'Tổng thời gian trả lời, dùng khi bằng điểm.',
    'attempts.started_at': 'Lúc bắt đầu lượt.',
    'attempts.ended_at': 'Lúc kết thúc lượt.',
    'session_answers.attempt_id': 'Câu trả lời thuộc lượt nào.',
    'session_answers.question_id': 'Trả lời câu nào. Mỗi lượt chỉ có một dòng cho mỗi câu.',
    'session_answers.opened_at': 'Lúc câu mở, do server ghi.',
    'session_answers.deadline_at': 'Hạn trả lời, do server ghi.',
    'session_answers.choice_ids': 'Các lựa chọn đã chọn, với câu có lựa chọn.',
    'session_answers.answer_text': 'Chữ đã nhập, với câu điền chữ.',
    'session_answers.is_correct': 'Đúng hay sai.',
    'session_answers.response_ms': 'Thời gian trả lời.',
    'session_answers.points': 'Điểm nhận được, mặc định 0. Đã gồm thưởng đúng liên tiếp (nhóm A).',
    'session_answers.powerup': 'Power-up đã dùng.',
    'session_answers.is_suspicious': 'Đánh dấu trả lời nhanh bất thường.',
}
KEY_POINTS = [
    ('Quyền', 'Chủ quiz là <code>quizzes.owner_id</code>, host là <code>game_sessions.host_id</code>, người chơi hay người xem là <code>session_members.role</code>.'),
    ('Người xem không thể có điểm', 'Chỉ vai <code>player</code> mới tạo được lượt chơi, và câu trả lời phải thuộc một lượt.'),
    ('Đáp án đúng', 'Nằm ở <code>session_questions.answer_key</code>. Không gửi cho người chơi khi câu còn mở.'),
    ('Sửa hay xoá quiz', 'Không ảnh hưởng trận đã tạo, vì trận đọc bản chụp <code>session_questions</code>.'),
]


def inline(text):
    text = html.escape(text, quote=False)
    text = re.sub(r'`([^`]+)`', r'<code>\1</code>', text)
    return re.sub(r'\*\*([^*]+)\*\*', r'<b>\1</b>', text)


def split_top(body):
    parts, depth, cur, quote = [], 0, '', False
    for ch in body:
        quote ^= ch == "'"
        if not quote:
            depth += (ch == '(') - (ch == ')')
            if ch == ',' and depth == 0:
                parts.append(cur.strip()); cur = ''
                continue
        cur += ch
    return parts + [cur.strip()]


def descriptions(table):
    """Map column -> text, reading the bullets under the table's heading in data.md."""
    m = re.search(r'\*\*`%s`\*\*(.*?)(?=\n\*\*`|\n##)' % table, doc, re.S)
    out, later = {}, set()
    for bullet in re.findall(r'^- (.*)$', m.group(1), re.M):
        for part in re.split(r'(?<=\.) (?=`\w+`: )', bullet):
            head, sep, text = part.partition(': ')
            if not sep or not head.startswith('`'):
                head, text = part, part
            text = text[:1].upper() + text[1:]
            for name in re.findall(r'`(\w+)`', head):
                out.setdefault(name, text)
                if '(A)' in head:
                    later.add(name)
    known = set(r[0] for r in T[table]['rows'])
    for key, text in OWN.items():
        t, name = key.split('.')
        if t == table:
            if name not in known:
                sys.exit(f'{key}: no such column')
            out[name] = text
    return out, later


TYPES = {'uuid': 'uuid', 'timestamptz': 'thời điểm', 'boolean': 'đúng/sai', 'jsonb': 'jsonb', 'uuid[]': 'danh sách uuid',
         'smallint': 'số nguyên nhỏ', 'integer': 'số nguyên', 'bigint': 'số nguyên lớn', 'text': 'chữ', 'bytea': 'byte'}


def parse(table):
    m = re.search(r'CREATE TABLE %s \((.*?)\n\)[^\n]*;' % table, sql, re.S)
    if not m:
        return None
    cols, pk, fk = [], set(), {}
    for item in split_top(m.group(1)):
        item = ' '.join(item.split())
        if item.startswith('PRIMARY KEY'):
            pk |= set(re.findall(r'\w+', item[11:]))
        elif item.startswith('FOREIGN KEY'):
            a, target, b = re.match(r'FOREIGN KEY \((.*?)\) REFERENCES (\w+) \((.*?)\)', item).groups()
            fk.update({c: target for c in a.split(', ')})
        elif not re.match(r'(UNIQUE|CHECK)\b', item):
            name, typ, rest = re.match(r'(\w+) ([\w\[\]]+(?:\(\d+\))?)(.*)', item).groups()
            if 'PRIMARY KEY' in rest:
                pk.add(name)
            ref = re.search(r'REFERENCES (\w+)', rest)
            if ref:
                fk[name] = ref.group(1)
            cols.append((name, typ, 'NOT NULL' not in rest and 'PRIMARY KEY' not in rest))
    return cols, pk, fk


def row(name, typ, optional, keys, text, later=False):
    v = re.match(r'varchar\((\d+)\)', typ)
    shown = f'chữ, tối đa {v.group(1)}' if v else TYPES.get(typ, typ)
    if optional:
        shown += '<small>có thể trống</small>'
    if later:
        keys += '<span class="tag">nhóm A</span>'
    return (f'<tr{" class=later" if later else ""}><th scope="row"><code>{name}</code>{keys}</th>'
            f'<td class="type" title="{typ}">{shown}</td><td>{inline(text)}</td></tr>')


sections, count = [], 0
for group, color, tables in GROUPS:
    cards = []
    for t in tables:
        desc, later = descriptions(t)
        parsed, drawn = parse(t), [r[0] for r in T[t]['rows']]
        rows = []
        if parsed:
            cols, pk, fk = parsed
            names = [c[0] for c in cols]
            extra = [c for c in drawn if c not in names]
            if set(names) - set(drawn) or set(extra) - later:
                sys.exit(f'{t}: the diagram does not match the migration')
            for name, typ, optional in cols:
                keys = '<span class="tag pk">khoá chính</span>' if name in pk else ''
                if name in fk:
                    keys += f'<a class="tag" href="#{fk[name]}">→ {fk[name]}</a>'
                text = desc.get(name) or COMMON.get(name)
                if not text:
                    sys.exit(f'{t}.{name}: no description in data.md')
                rows.append(row(name, typ, optional, keys, text))
        else:
            extra = drawn
        for name in extra:
            rows.append(row(name, '', False, '', desc.get(name) or COMMON.get(name) or '', True)
                        .replace('<td class="type" title=""></td>', '<td class="type">thêm sau</td>'))
        count += 1
        cards.append(f'<article id="{t}" style="--c:{color}"><h3>{t}</h3><p>{ABOUT[t]}</p>'
                     f'<div class="scroll"><table><thead><tr><th>Cột</th><th>Kiểu</th><th>Ý nghĩa</th></tr></thead>'
                     f'<tbody>{"".join(rows)}</tbody></table></div></article>')
    sections.append(f'<section><h2>{group}</h2>{"".join(cards)}</section>')

nav = ''.join(f'<div style="--c:{c}"><b>{g}</b>' + ''.join(f'<a href="#{t}">{t}</a>' for t in ts) + '</div>' for g, c, ts in GROUPS)
points = ''.join(f'<li><b>{a}.</b> {b}</li>' for a, b in KEY_POINTS)
page = f'''<!doctype html>
<html lang="vi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Database Quiz Battle</title>
<!-- Generated by `make db-html`. Do not edit by hand. -->
<style>
{THEME}
html{{scroll-behavior:smooth;scroll-padding-top:16px}}
input{{width:100%;margin:0 0 18px;padding:9px 11px;font:inherit;font-size:15px;border:1px solid var(--line);border-radius:8px;background:var(--bg);color:inherit}}
nav div b{{color:var(--mute)}}.site nav div a{{border-left:3px solid var(--c);border-radius:0 8px 8px 0}}
.points{{margin:0 0 24px;padding-left:20px}}.points li{{margin:6px 0}}
.map{{background:#fdf6ec;border:1px solid var(--line);border-radius:12px;overflow:auto}}.map svg{{display:block;width:100%;min-width:900px}}.map a:hover rect{{stroke-width:4.5}}
.site article{{border-top:4px solid var(--c)}}article:target{{outline:2px solid var(--c)}}h3{{margin:0;font:700 19px ui-monospace,Menlo,monospace}}article p{{margin:2px 0 12px;color:var(--mute)}}
.scroll{{overflow-x:auto}}table{{width:100%;border-collapse:collapse;font-size:15px;min-width:620px}}
th,td{{text-align:left;vertical-align:top;padding:8px 12px 8px 0;border-top:1px solid var(--line);font-weight:400}}
thead th{{border:0;font-size:13px;color:var(--mute)}}tbody th{{width:31%}}tbody th>code{{font-weight:650}}.type{{width:19%;color:var(--mute)}}
small{{display:block;font-size:13px}}code{{font:.92em ui-monospace,Menlo,monospace}}
.site .tag{{display:inline-block;margin:0 0 0 7px;padding:0 7px;border:1px solid var(--line);border-radius:99px;font-size:12px;color:var(--mute);text-decoration:none;white-space:nowrap}}
.site a.tag:hover,.site .pk{{border-color:var(--c);color:var(--ink)}}
@media(max-width:800px){{nav div{{display:none}}table{{min-width:0}}thead{{display:none}}tbody tr{{display:block;padding:9px 0;border-top:1px solid var(--line)}}tbody th,tbody td,tbody .type{{display:block;width:auto;border:0;padding:1px 0}}small{{display:inline}}small::before{{content:' · '}}}}
</style></head><body class="site side">
<nav><a class="back" href="../index.html">‹ Trang chung</a><h1>Database</h1><input id="q" type="search" placeholder="Tìm bảng hoặc cột" aria-label="Tìm bảng hoặc cột">{nav}</nav>
<main><p class="lead">{count} bảng PostgreSQL. Bấm vào một bảng trong sơ đồ để xem chi tiết.</p>
<div id="top"><ul class="points">{points}</ul><div class="map">{SVG}</div></div>
<p id="none" hidden>Không tìm thấy bảng hay cột nào.</p>{"".join(sections)}</main>
<script>
const q=document.getElementById('q'),arts=[...document.querySelectorAll('article')];
q.addEventListener('input',()=>{{const s=q.value.trim().toLowerCase();let any=false;
 for(const a of arts){{const whole=a.id.includes(s);let hit=false;
  for(const r of a.querySelectorAll('tbody tr')){{const ok=whole||r.textContent.toLowerCase().includes(s);r.hidden=!ok;hit=hit||ok}}
  a.hidden=!hit;any=any||hit}}
 document.querySelectorAll('section').forEach(x=>x.hidden=!x.querySelector('article:not([hidden])'));
 document.getElementById('top').hidden=!!s;document.getElementById('none').hidden=any}});
document.querySelectorAll('a[href^="#"]').forEach(a=>a.addEventListener('click',()=>{{if(q.value){{q.value='';q.dispatchEvent(new Event('input'))}}}}));
</script></body></html>
'''
(ROOT / 'docs/technical/database.html').write_text(page)
print('Đã tạo docs/technical/database.html')

# Source page of docs/images/table-relations.png, screenshot by `make diagrams`.
(ROOT / 'docs/images/table-relations.html').write_text(f'''<!doctype html>
<html lang="vi">
<meta charset="utf-8">
<title>Sơ đồ các bảng</title>
<style>body{{margin:0}}svg{{display:block;width:1800px;height:1640px;background:#fdf6ec;font-family:Helvetica,Arial,sans-serif}}</style>
{SVG}
</html>
''')
print('Đã tạo docs/images/table-relations.html')
