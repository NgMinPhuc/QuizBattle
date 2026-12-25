---
name: daily-report
description: Draft the daily work report for the user to send, and save it to docs/nhat-ky/index.html. Use when the user says "báo cáo hôm nay", "daily", "nhật ký".
---
# Daily report

1. Get the time with `date '+%F %H:%M'`. The user reports at 11:00 every day, so the report dated D covers 11:00 of D-1 to 11:00 of D; work after 11:00 goes into the next day's report. Collect work in that window from the plans of both days (use their log times), `git log --since` / `--until` and the conversation.
2. Give the draft in a code block for the user to copy. Don't save a file yet.
3. Once the user approves, add it to `docs/nhat-ky/index.html` as a new `<article id="YYYY-MM-DD"><pre>` at the top of the list. The page adds the date, the window and the copy button; the `<pre>` holds exactly the report text, with `<`, `>` and `&` escaped.

Write the report in Vietnamese, with this template:

```
Việc đã làm:

- ...

- ...

Đang dở:

- ...

Ngày mai:

- ...
```

Style:

- In the voice of the person who did the work, short sentences, 4–6 lines for finished work. No icons, no bold. Casual wording as in the saved reports: "docs", "config", "BE", "FE", "mấy", "1 tin". Leave a blank line between bullets.
- Only real work. For work not started write "chưa làm", not "chưa xong".
- Merge small items; drop details such as function names or line counts.
- Outside the code block, point out anything that contradicts the previous day's report.
