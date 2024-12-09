package topup

import (
	"context"
	"errors"
	"time"
)

// Channels là các ngân hàng đang nhận nạp tiền.
var Channels = map[string]bool{"bank_x": true, "bank_y": true}

// ErrChannel: kênh nạp chưa mở.
var ErrChannel = errors.New("kênh nạp không hỗ trợ")

// ErrBankDown: breaker của ngân hàng đang mở (callback/breaker.ini).
var ErrBankDown = errors.New("ngân hàng đang gián đoạn, vui lòng thử lại sau")

// Gate là breaker của một kênh nạp (callback.Breaker).
type Gate interface {
	Allow(now time.Time) bool
}

// Breakers theo kênh, nạp lúc khởi động từ callback/breaker.ini.
var Breakers = map[string]Gate{}

// Order là một lệnh nạp tiền vào ví.
type Order struct {
	ID       string    `json:"id"`
	WalletID string    `json:"wallet_id"`
	Amount   int64     `json:"amount"`
	Channel  string    `json:"channel"`
	Status   string    `json:"status"` // pending, success, failed
	Created  time.Time `json:"created"`
}

// Bank là phần client ngân hàng mà service cần.
type Bank interface {
	Debit(ctx context.Context, o Order) error
}

// Create kiểm tra kênh rồi gọi ngân hàng trừ tiền tài khoản liên kết; kết quả cuối về qua callback.
func Create(ctx context.Context, bank Bank, o Order) (Order, error) {
	if !Channels[o.Channel] {
		return o, ErrChannel
	}
	if g, ok := Breakers[o.Channel]; ok && !g.Allow(time.Now()) {
		return o, ErrBankDown
	}
	o.Status = "pending"
	if err := bank.Debit(ctx, o); err != nil {
		o.Status = "failed"
		return o, err
	}
	return o, nil
}


// == ghi chú thay đổi ==
// - Thêm metric thời gian gọi ngân hàng Y
// - Chuẩn hoá thông báo lỗi nạp tiền
// - Thêm metric thời gian gọi ngân hàng Y
// - Log mã lệnh khi ngân hàng Y từ chối
// - Log mã lệnh khi ngân hàng Y từ chối
// - Thêm metric thời gian gọi ngân hàng Y
// - Chuẩn hoá thông báo lỗi nạp tiền
// - Nạp tiền: kiểm tra số tiền dương
// - Chuẩn hoá thông báo lỗi nạp tiền
