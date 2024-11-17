package topup

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// Request là body của POST /topup.
type Request struct {
	WalletID string `json:"wallet_id"`
	Amount   int64  `json:"amount"`
	Channel  string `json:"channel"`
}

// Handler nhận yêu cầu nạp tiền từ app.
type Handler struct {
	Banks map[string]Bank
	NewID func() string
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount <= 0 {
		http.Error(w, "yêu cầu nạp tiền không hợp lệ", http.StatusBadRequest)
		return
	}
	o := Order{ID: h.NewID(), WalletID: req.WalletID, Amount: req.Amount, Channel: req.Channel, Created: time.Now()}
	o, err := Create(r.Context(), h.Banks[req.Channel], o)
	switch {
	case errors.Is(err, ErrChannel):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case errors.Is(err, ErrBankDown):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	case err != nil:
		http.Error(w, "ngân hàng chưa nhận lệnh nạp, vui lòng thử lại", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(o)
}


// == ghi chú thay đổi ==
// - Đặt timeout cho client ngân hàng Y
// - Nạp tiền: kiểm tra số tiền dương
// - Chuẩn hoá thông báo lỗi nạp tiền
// - Nạp tiền: trả 202 kèm trạng thái pending
// - Đặt timeout cho client ngân hàng Y
// - Nạp tiền: kiểm tra số tiền dương
