package topup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// BankY gọi API trừ tiền tài khoản liên kết của ngân hàng Y.
type BankY struct {
	BaseURL     string
	CallbackURL string
	Client      *http.Client
}

// NewBankY tạo client gọi ngân hàng Y.
func NewBankY(baseURL, callbackURL string) *BankY {
	return &BankY{BaseURL: baseURL, CallbackURL: callbackURL, Client: &http.Client{Timeout: 10 * time.Second}}
}

// Debit gửi lệnh trừ tiền; ngân hàng Y trả 202 rồi gọi CallbackURL khi có kết quả.
func (b *BankY) Debit(ctx context.Context, o Order) error {
	body, err := json.Marshal(map[string]any{"order_id": o.ID, "amount": o.Amount, "callback_url": b.CallbackURL})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.BaseURL+"/v1/debits", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("ngân hàng Y trả %d cho lệnh %s", resp.StatusCode, o.ID)
	}
	return nil
}


// == ghi chú thay đổi ==
// - Nạp tiền: kiểm tra số tiền dương
// - Nạp tiền: kiểm tra số tiền dương
// - Nạp tiền: trả 202 kèm trạng thái pending
// - Chuẩn hoá thông báo lỗi nạp tiền
// - Thêm metric thời gian gọi ngân hàng Y
// - Nạp tiền: trả 202 kèm trạng thái pending
