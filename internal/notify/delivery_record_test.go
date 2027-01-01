package notify

import (
	"context"
	"testing"

	"github.com/Felix2yu/siwu/internal/model"
)

func TestDeliveryRecordsOnSend(t *testing.T) {
	n, st, src := newTestNotifier(t)
	fs := &fakeSender{}
	n.Send = fs.send
	e := insertEntry(t, st, src.ID, "投递记录条目")

	warns := n.Dispatch(context.Background(), Event{
		Source: *src, Entries: []model.Entry{e}, Status: "ok",
	})
	if len(warns) != 0 {
		t.Fatalf("不应有告警: %v", warns)
	}

	rows, err := st.ListNotifyDeliveries(src.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("应落 1 条投递记录，实际 %d: %+v", len(rows), rows)
	}
	rec := rows[0]
	if rec.Status != "ok" || rec.Kind != KindNew || rec.EntryID != e.ID ||
		rec.TargetIDs == "" || rec.Error != "" {
		t.Fatalf("成功记录字段不符: %+v", rec)
	}
}

func TestDeliveryRecordsOnError(t *testing.T) {
	n, st, src := newTestNotifier(t)
	fs := &fakeSender{err: context.DeadlineExceeded}
	n.Send = fs.send
	e := insertEntry(t, st, src.ID, "必然失败条目")

	warns := n.Dispatch(context.Background(), Event{
		Source: *src, Entries: []model.Entry{e}, Status: "ok",
	})
	if len(warns) == 0 {
		t.Fatal("发送失败应有告警")
	}

	rows, err := st.ListNotifyDeliveries(src.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("失败也应落 1 条记录，实际 %d: %+v", len(rows), rows)
	}
	if rows[0].Status != "error" || rows[0].Error == "" {
		t.Fatalf("失败记录字段不符: %+v", rows[0])
	}
}
