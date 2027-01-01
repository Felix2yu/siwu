package store

import "testing"

func TestNotifyDeliveryRecordAndList(t *testing.T) {
	st := openTest(t)

	rows := []NotifyDelivery{
		{SourceID: 1, TargetIDs: "3,4", EntryID: 10, Kind: "new_entry", Status: "ok", Title: "新公告"},
		{SourceID: 1, TargetIDs: "3,4", EntryID: 0, Kind: "failure", Status: "error", Title: "抓取失败", Error: "超时"},
		{SourceID: 2, TargetIDs: "", EntryID: 0, Kind: "silent_empty", Status: "ok", Title: "无更新"},
	}
	for _, d := range rows {
		if err := st.RecordNotifyDelivery(d); err != nil {
			t.Fatal(err)
		}
	}

	all, err := st.ListNotifyDeliveries(0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("应列出 3 条，实际 %d: %v", len(all), all)
	}
	if all[0].Status != "ok" || all[0].Error != "" || all[0].Title != "无更新" {
		t.Fatalf("最新一条不符: %+v", all[0])
	}

	only, err := st.ListNotifyDeliveries(1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(only) != 2 {
		t.Fatalf("按源过滤应得 2 条，实际 %d", len(only))
	}
	if only[0].EntryID != 0 || only[0].Kind != "failure" || only[0].Error != "超时" {
		t.Fatalf("失败记录不符: %+v", only[0])
	}
	if only[1].EntryID != 10 || only[1].Kind != "new_entry" {
		t.Fatalf("内容记录不符: %+v", only[1])
	}
}

func TestNotifyDeliveryPrune(t *testing.T) {
	st := openTest(t)

	for i := 0; i < notifyDeliveryCap+30; i++ {
		if err := st.RecordNotifyDelivery(NotifyDelivery{SourceID: 1, Kind: "new_entry", Status: "ok"}); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM notify_deliveries`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != notifyDeliveryCap {
		t.Fatalf("超出上限应裁剪到 %d 条，实际 %d", notifyDeliveryCap, n)
	}
}
