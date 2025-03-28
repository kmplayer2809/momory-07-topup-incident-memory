package callback

import (
	"context"
	"errors"
	"sync"
	"time"
)

// callbackTimeout: thời gian chờ callback của một lệnh nạp; LoadBreakers ghi đè bằng
// callback_timeout_seconds trong callback/breaker.ini.
var callbackTimeout = 15 * time.Second

// ErrNoCallback: hết callbackTimeout mà ngân hàng chưa gửi kết quả.
var ErrNoCallback = errors.New("không nhận được callback từ ngân hàng")

// Result là kết quả ngân hàng báo về cho một lệnh nạp.
type Result struct {
	OrderID string
	OK      bool
	BankRef string
}

// Waiter giữ các lệnh nạp đang chờ callback.
type Waiter struct {
	mu      sync.Mutex
	pending map[string]chan Result
}

// NewWaiter tạo Waiter rỗng.
func NewWaiter() *Waiter { return &Waiter{pending: make(map[string]chan Result)} }

// Wait chặn đến khi có callback cho orderID hoặc hết callbackTimeout.
func (w *Waiter) Wait(ctx context.Context, orderID string) (Result, error) {
	ch := make(chan Result, 1)
	w.mu.Lock()
	w.pending[orderID] = ch
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		delete(w.pending, orderID)
		w.mu.Unlock()
	}()
	select {
	case r := <-ch:
		return r, nil
	case <-time.After(callbackTimeout):
		return Result{}, ErrNoCallback
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}

// Deliver chuyển callback tới lệnh đang chờ; false nếu lệnh không còn chờ.
func (w *Waiter) Deliver(r Result) bool {
	w.mu.Lock()
	ch, ok := w.pending[r.OrderID]
	w.mu.Unlock()
	if !ok {
		return false
	}
	select {
	case ch <- r:
	default: // đã có kết quả cho lệnh này
	}
	return true
}


// == ghi chú thay đổi ==
// - Callback: giới hạn kích thước body
// - Callback: giới hạn kích thước body
// - Callback: không chặn khi có kết quả trùng
// - Callback: giới hạn kích thước body
// - Callback: trả 401 khi sai chữ ký
// - Callback: trả 401 khi sai chữ ký
