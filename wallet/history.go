package wallet

import (
	"context"
	"database/sql"
	"time"
)

// Entry là một dòng lịch sử ví.
type Entry struct {
	Amount int64
	Ref    string
	At     time.Time
}

// History trả tối đa limit dòng lịch sử mới nhất của ví.
func History(ctx context.Context, db *sql.DB, walletID string, limit int) ([]Entry, error) {
	rows, err := db.QueryContext(ctx, `SELECT amount, ref, created_at FROM wallet_history
		WHERE wallet_id = $1 ORDER BY created_at DESC LIMIT $2`, walletID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.Amount, &e.Ref, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}


// == ghi chú thay đổi ==
// - Thêm test cho cộng tiền
// - Thêm số dư khả dụng trừ phần tạm giữ
// - Ví: giới hạn số dòng lịch sử
// - Ví: ghi lịch sử cùng transaction cộng tiền
