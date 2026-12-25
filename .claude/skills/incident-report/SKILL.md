---
name: incident-report
description: Write an incident report once the cause is known, covering impact, timeline, root cause and action items. Use when the user wants a postmortem, RCA or "báo cáo sự cố". To find and fix a bug, use the debug-root-cause skill.
---
> Not in use: the project is local, no real users yet. Delete this line to start using it.

# Incident report

1. If users are still affected, propose a mitigation first, such as rolling back or turning a feature off. The user runs any command on the live system.
2. Find the cause and fix it with the `debug-root-cause` skill.
3. Keep asking "why", usually about 5 times, until reaching the cause whose fix prevents this whole class of failure. Every answer has evidence: `file:line`, a log line or a measurement.
4. Separate what triggered it that day, the root cause, and contributing factors such as a missing test or alert.
5. Write the report in Vietnamese to `docs/postmortems/YYYY-MM-DD-<slug>.md`, at most 60 lines:

```
# Sự cố: <tên>
Ngày, mức độ (S1 tới S4), kéo dài bao lâu

## Tóm tắt
## Ảnh hưởng
<bao nhiêu người, trận, dữ liệu>
## Mốc thời gian
- HH:mm <lỗi đầu tiên, phát hiện, giảm thiệt hại, sửa, xác nhận>
## Nguyên nhân gốc
## Yếu tố góp phần
## Điều làm tốt, điều chưa tốt
## Việc cần làm
- <việc>, người làm, hạn (YYYY-MM-DD)
```

- Describe systems and decisions; never blame people.
- Action items cover both preventing a repeat and detecting it sooner.
- Mask personal data, tokens and PINs in quoted logs.
- If it can't be reproduced, state which evidence the conclusion rests on.
