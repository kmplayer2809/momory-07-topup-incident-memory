package callback

import (
	"sync"
	"time"

	"gopkg.in/ini.v1"
)

// Breaker ngắt kênh nạp của một ngân hàng khi callback lỗi liên tiếp: lệnh nạp mới bị từ chối ngay thay vì treo.
type Breaker struct {
	mu        sync.Mutex
	threshold int
	open      time.Duration
	failures  int
	openUntil time.Time
}

// LoadBreakers đọc callback/breaker.ini, mỗi mục là một ngân hàng.
func LoadBreakers(path string) (map[string]*Breaker, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}
	out := make(map[string]*Breaker)
	for _, sec := range cfg.Sections() {
		if sec.Name() == ini.DefaultSection {
			continue
		}
		out[sec.Name()] = &Breaker{
			threshold: sec.Key("failure_threshold").MustInt(),
			open:      time.Duration(sec.Key("open_seconds").MustInt()) * time.Second,
		}
		if s := sec.Key("callback_timeout_seconds").MustInt(); s > 0 {
			callbackTimeout = time.Duration(s) * time.Second
		}
	}
	return out, nil
}

// Allow trả false khi breaker đang mở.
func (b *Breaker) Allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !now.Before(b.openUntil)
}

// Record ghi kết quả một callback: thành công thì đếm lại từ đầu; đủ failure_threshold lỗi liên tiếp thì mở
// breaker open_seconds giây.
func (b *Breaker) Record(ok bool, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ok {
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.openUntil = now.Add(b.open)
		b.failures = 0
	}
}
