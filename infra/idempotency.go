package infra

import (
	"crypto/sha256"
	"fmt"
	"time"
)

func GenerateSagaID(from, to string, amount int64) string {
	return GenerateSagaIDAt(from, to, amount, time.Now())
}

func GenerateSagaIDAt(from, to string, amount int64, t time.Time) string {
	window := t.Unix() / 300
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%d|%d", from, to, amount, window)
	return fmt.Sprintf("%x", h.Sum(nil))
}
