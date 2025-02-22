package callback

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// Wallet là phần ví mà callback cần để cộng tiền.
type Wallet interface {
	Credit(walletID string, amount int64, ref string) error
}

// Idempotency chạy fn đúng một lần cho mỗi khoá; bản trùng trả nil mà không chạy lại.
// Bản Postgres ghi khoá vào bảng topup_callbacks (unique bank_ref) trong cùng transaction với fn.
type Idempotency interface {
	Do(key string, fn func() error) error
}

// Payload là body callback ngân hàng Y gửi về.
type Payload struct {
	OrderID  string `json:"order_id"`
	WalletID string `json:"wallet_id"`
	Amount   int64  `json:"amount"`
	BankRef  string `json:"bank_ref"`
	Status   string `json:"status"` // success | failed
}

// Handler nhận callback kết quả nạp tiền từ ngân hàng Y.
type Handler struct {
	Wallet Wallet
	Waiter *Waiter
	Secret []byte
	Once   Idempotency
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		http.Error(w, "không đọc được body", http.StatusBadRequest)
		return
	}
	if err := Verify(r, body, h.Secret, time.Now()); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var p Payload
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, "payload không hợp lệ", http.StatusBadRequest)
		return
	}
	if p.Status == "success" {
		// Ngân hàng Y gửi lại callback khi không nhận được 200 trong 5 giây:
		// mỗi bank_ref chỉ cộng tiền một lần (INC-2024-048).
		credit := func() error { return h.Wallet.Credit(p.WalletID, p.Amount, p.BankRef) }
		if err := h.Once.Do(p.BankRef, credit); err != nil {
			http.Error(w, "cộng tiền thất bại", http.StatusInternalServerError)
			return
		}
	}
	h.Waiter.Deliver(Result{OrderID: p.OrderID, OK: p.Status == "success", BankRef: p.BankRef})
	w.WriteHeader(http.StatusOK)
}


// == ghi chú thay đổi ==
// - Callback: trả 401 khi sai chữ ký
// - Callback: không chặn khi có kết quả trùng
// - Callback: không chặn khi có kết quả trùng
// - Log bank_ref khi nhận callback
// - Callback: giới hạn kích thước body
// - Callback: trả 401 khi sai chữ ký
// - Callback: trả 401 khi sai chữ ký
// - Thêm metric số callback trễ
// - Callback: trả 401 khi sai chữ ký
