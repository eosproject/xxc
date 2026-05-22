package helpers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"runtime"
	"time"
)

type ContextKey string

func WithContext(ctx context.Context, fn func() error) error {
	done := make(chan error, 1)

	go func() {
		defer RecoverErrorChannel(done)
		done <- fn()
	}()

	select {
	case <-ctx.Done():
		go func() { <-done }()
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func New[T any](t T) *T {
	return &t
}

func Launch(fn func() error) <-chan error {
	ch := make(chan error)
	go func() {
		ch <- fn()
	}()
	return ch
}
func LaunchContext(fn func(context.Context) error, ctx context.Context) <-chan error {
	ch := make(chan error)
	go func() {
		ch <- fn(ctx)
	}()
	return ch
}

type StackTraceEntry struct {
	Func string `json:"func"`
	File string `json:"file"`
	Line int    `json:"line"`
}

func CaptureStack(skip int) (entries []StackTraceEntry) {
	const maxDepth = 32
	var pcs [maxDepth]uintptr
	n := runtime.Callers(skip+2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])

	entries = make([]StackTraceEntry, 0, n)

	for {
		frame, more := frames.Next()
		entries = append(entries, StackTraceEntry{
			Func: frame.Function,
			File: frame.File,
			Line: frame.Line,
		})
		if !more {
			break
		}
	}
	return entries
}

func PrettyJSONCopy(dst io.Writer, src io.Reader) error {
	var m json.RawMessage
	if err := json.NewDecoder(src).Decode(&m); err != nil {
		return fmt.Errorf("json read and decode: %w", err)
	}
	e := json.NewEncoder(dst)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		return fmt.Errorf("json encode: %w", err)
	}
	return nil
}

func PrettyJSON(dst io.Writer, v any) error {
	e := json.NewEncoder(dst)
	e.SetIndent("", "  ")
	if err := e.Encode(v); err != nil {
		return fmt.Errorf("json encode: %w", err)
	}
	return nil
}

func NewRandomNDigitTokenNumber(n int) (number *big.Int, err error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid digit length: %d", n)
	}
	min := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n-1)), nil)
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	max = max.Sub(max, min)

	num, err := rand.Int(rand.Reader, max)
	if err != nil {
		return nil, fmt.Errorf("rand int: %w", err)
	}

	return num.Add(num, min), nil
}

func HumanReadableDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	if d < time.Hour {
		minutes := int(d.Minutes())
		if minutes == 1 {
			return "1 minute"
		}
		return fmt.Sprintf("%d minutes", minutes)
	}
	if d < 24*time.Hour {
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour"
		}
		return fmt.Sprintf("%d hours", hours)
	}
	days := int(d.Hours() / 24)
	if days == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", days)
}

type recursionContextKey struct{}

func IncrementRecursion(ctx context.Context) (newCtx context.Context) {
	if i, ok := ctx.Value(recursionContextKey{}).(int); ok {
		return context.WithValue(ctx, recursionContextKey{}, i+1)
	}
	return context.WithValue(ctx, recursionContextKey{}, 1)
}

func RecursionGrade(ctx context.Context) int {
	if i, ok := ctx.Value(recursionContextKey{}).(int); ok {
		return i
	}
	return 0
}

func Coalesce[T any](vals ...*T) *T {
	for _, v := range vals {
		if v != nil {
			return v
		}
	}

	return nil
}

func MapsDeepClone[K comparable, V any](i map[K]*V) map[K]*V {
	res := map[K]*V{}
	for k, v := range i {
		v2 := *v
		res[k] = &v2
	}

	return res
}
