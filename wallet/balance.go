package wallet

import (
	"context"
	"database/sql"
)

// Balance trả số dư hiện tại của ví.
func Balance(ctx context.Context, db *sql.DB, walletID string) (int64, error) {
	var b int64
	err := db.QueryRowContext(ctx, `SELECT balance FROM wallets WHERE id = $1`, walletID).Scan(&b)
	return b, err
}

// Available là số dư trừ phần đang tạm giữ (lệnh rút, thanh toán chờ xác nhận).
func Available(ctx context.Context, db *sql.DB, walletID string) (int64, error) {
	var b, held int64
	err := db.QueryRowContext(ctx, `SELECT w.balance, COALESCE(SUM(h.amount), 0)
		FROM wallets w LEFT JOIN wallet_holds h ON h.wallet_id = w.id AND h.released_at IS NULL
		WHERE w.id = $1 GROUP BY w.balance`, walletID).Scan(&b, &held)
	return b - held, err
}


// == ghi chú thay đổi ==
// - Thêm test cho cộng tiền
// - Sửa thứ tự lịch sử ví theo thời gian
// - Thêm số dư khả dụng trừ phần tạm giữ
// - Ví: ghi lịch sử cùng transaction cộng tiền
// - Thêm số dư khả dụng trừ phần tạm giữ
