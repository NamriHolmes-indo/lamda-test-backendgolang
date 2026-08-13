package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// dailyWriter menulis ke <prefix>-YYYY-MM-DD.log, rotasi otomatis ganti tanggal.
type dailyWriter struct {
	mu      sync.Mutex
	dir     string
	prefix  string
	curDate string
	file    *os.File
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	today := time.Now().Format("2006-01-02")
	if today != w.curDate {
		if w.file != nil {
			w.file.Close()
		}
		name := filepath.Join(w.dir, fmt.Sprintf("%s-%s.log", w.prefix, today))
		f, err := os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return 0, err
		}
		w.file, w.curDate = f, today
	}
	return w.file.Write(p)
}

// fanout meneruskan record log ke beberapa handler sekaligus.
type fanout []slog.Handler

func (f fanout) Enabled(ctx context.Context, lvl slog.Level) bool {
	for _, h := range f {
		if h.Enabled(ctx, lvl) {
			return true
		}
	}
	return false
}

func (f fanout) Handle(ctx context.Context, r slog.Record) error {
	for _, h := range f {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f fanout) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make(fanout, len(f))
	for i, h := range f {
		out[i] = h.WithAttrs(attrs)
	}
	return out
}

func (f fanout) WithGroup(name string) slog.Handler {
	out := make(fanout, len(f))
	for i, h := range f {
		out[i] = h.WithGroup(name)
	}
	return out
}

// Setup: stdout + file semua log + file error terpisah (rotasi harian).
func Setup(dir string) *slog.Logger {
	_ = os.MkdirAll(dir, 0o755)
	info := &slog.HandlerOptions{Level: slog.LevelInfo}
	errOpt := &slog.HandlerOptions{Level: slog.LevelError}
	logger := slog.New(fanout{
		slog.NewJSONHandler(os.Stdout, info),
		slog.NewJSONHandler(&dailyWriter{dir: dir, prefix: "app"}, info),
		slog.NewJSONHandler(&dailyWriter{dir: dir, prefix: "error"}, errOpt),
	})
	slog.SetDefault(logger)
	return logger
}