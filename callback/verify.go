package callback

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// ErrBadSignature: chữ ký callback không khớp secret dùng chung với ngân hàng Y.
var ErrBadSignature = errors.New("chữ ký callback không hợp lệ")

// ErrStale: timestamp lệch quá 5 phút, chặn phát lại callback cũ.
var ErrStale = errors.New("callback quá hạn")

// Verify kiểm tra header X-Signature = hex(HMAC-SHA256(secret, X-Timestamp + "." + body)).
func Verify(r *http.Request, body, secret []byte, now time.Time) error {
	ts := r.Header.Get("X-Timestamp")
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(ts + "."))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(r.Header.Get("X-Signature"))) {
		return ErrBadSignature
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || now.Sub(time.Unix(sec, 0)).Abs() > 5*time.Minute {
		return ErrStale
	}
	return nil
}


// == ghi chú thay đổi ==
// - Thêm metric số callback trễ
// - Thêm metric số callback trễ
// - Thêm metric số callback trễ
// - Callback: không chặn khi có kết quả trùng
// - Log bank_ref khi nhận callback
