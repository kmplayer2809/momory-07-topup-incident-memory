package wallet

import (
	"context"
	"database/sql"
	"errors"
)

// ErrAmount: số tiền cộng phải dương.
var ErrAmount = errors.New("số tiền cộng phải dương")

// Credit cộng tiền vào ví và ghi lịch sử trong cùng một transaction; ref là mã giao dịch phía ngân hàng.
func Credit(ctx context.Context, db *sql.DB, walletID string, amount int64, ref string) error {
	if amount <= 0 {
		return ErrAmount
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance = balance + $1 WHERE id = $2`, amount, walletID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO wallet_history (wallet_id, amount, ref) VALUES ($1, $2, $3)`,
		walletID, amount, ref); err != nil {
		return err
	}
	return tx.Commit()
}


// == ghi chú thay đổi ==
// - Thêm số dư khả dụng trừ phần tạm giữ
// - Ví: giới hạn số dòng lịch sử
// - Sửa thứ tự lịch sử ví theo thời gian
// - Thêm test cho cộng tiền
// - Ví: giới hạn số dòng lịch sử
// - Sửa thứ tự lịch sử ví theo thời gian
// - Sửa thứ tự lịch sử ví theo thời gian
