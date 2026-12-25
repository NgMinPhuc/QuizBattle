---
name: session-handoff
description: Write a handoff note so the next session or another agent can continue without rereading the conversation. Use when the user says "bàn giao", "lưu lại để mai làm tiếp", or moves work between Claude and Antigravity. Also use when the user says to continue from a handoff ("làm tiếp từ bản bàn giao").
---
# Handoff

## Writing

Save to `.claude/handoffs/YYYY-MM-DD-HHmm-<topic>.md`, taking the time from `date`. One new file each time; never edit old ones.

Before writing, check the facts instead of relying on memory: unfinished plans in `.claude/plans/`, recently changed files (`ls -lt`), the latest check results. If a plan is in progress, update its checklist and Nhật ký section first.

Write it in Vietnamese, at most 40 lines, dropping empty sections:

```
# Bàn giao: <chủ đề> (YYYY-MM-DD HH:mm)
Plan: <link tới plan, đang ở bước nào>

## Đã xong
- <kết quả, lệnh chứng minh>
## Đang dở
- <file nào, dở tới đâu>
## Quyết định
- <chốt gì, vì sao>
## Câu hỏi còn mở
- <hỏi gì, ai trả lời được>
## Làm tiếp
1. <việc cụ thể: file, lệnh, kết quả mong đợi>
## Cần tránh
- <bẫy đã gặp>
```

- Link to what the plan already says; don't copy it.
- If something wasn't checked, write "chưa kiểm tra".
- No keys, tokens or passwords.

Show it to the user when done.

## Continuing

Read the newest file in `.claude/handoffs/` and the plan it links to. Compare with the real files before working, since the code may have changed. Then start from the first step under "Làm tiếp".
