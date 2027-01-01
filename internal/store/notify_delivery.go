// 通知投递记录的读写：notify 包每次实际发送（含系统汇总与逐条内容消息）
// 都落一条，API 侧按源过滤、倒序分页展示。保留上限与 entries 生命周期解耦，
// 用固定条数裁剪，避免长期运行无限增长。
package store

import "time"

// 通知投递记录的保留上限。
const notifyDeliveryCap = 500

// NotifyDelivery 一次实际通知发送的记录。
type NotifyDelivery struct {
	ID        int64  `json:"id"`
	SourceID  int64  `json:"source_id"`
	TargetIDs string `json:"target_ids"` // 逗号分隔的目标 ID；空表示全部目标
	EntryID   int64  `json:"entry_id"`   // 0 = 系统汇总类消息
	Kind      string `json:"kind"`
	Status    string `json:"status"` // ok / error
	Title     string `json:"title"`
	Error     string `json:"error"`
	CreatedAt int64  `json:"created_at"`
}

// RecordNotifyDelivery 追加一条投递记录，并裁掉超出上限的旧行。
func (s *Store) RecordNotifyDelivery(d NotifyDelivery) error {
	if _, err := s.db.Exec(`INSERT INTO notify_deliveries
		(source_id, target_ids, entry_id, kind, status, title, error, created_at)
		VALUES (?,?,?,?,?,?,?,?)`,
		d.SourceID, d.TargetIDs, d.EntryID, d.Kind, d.Status, d.Title, d.Error, time.Now().Unix()); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM notify_deliveries WHERE id NOT IN (
		SELECT id FROM notify_deliveries ORDER BY id DESC LIMIT ?)`, notifyDeliveryCap)
	return err
}

// ListNotifyDeliveries 列出投递记录；sourceID 为 0 时列全部源，按时间倒序。
func (s *Store) ListNotifyDeliveries(sourceID int64, limit int) ([]NotifyDelivery, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	query := `SELECT id, source_id, target_ids, entry_id, kind, status, title, error, created_at
		FROM notify_deliveries`
	args := []any{}
	if sourceID > 0 {
		query += ` WHERE source_id = ?`
		args = append(args, sourceID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]NotifyDelivery, 0, limit)
	for rows.Next() {
		var d NotifyDelivery
		if err := rows.Scan(&d.ID, &d.SourceID, &d.TargetIDs, &d.EntryID, &d.Kind, &d.Status, &d.Title, &d.Error, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
