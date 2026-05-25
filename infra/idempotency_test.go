package infra

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestComputeSagaID_SameInputSameWindow(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 0, 0, 0, time.UTC)
	k1 := GenerateSagaIDAt("A", "B", 100, now)
	k2 := GenerateSagaIDAt("A", "B", 100, now.Add(2*time.Minute))
	assert.Equal(t, k1, k2, "same 5-minute window should produce same key")
}

func TestComputeSagaID_DifferentWindows(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 0, 0, 0, time.UTC)
	k1 := GenerateSagaIDAt("A", "B", 100, now)
	k2 := GenerateSagaIDAt("A", "B", 100, now.Add(6*time.Minute))
	assert.NotEqual(t, k1, k2, "different 5-minute windows should produce different keys")
}

func TestComputeSagaID_DifferentAmounts(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 0, 0, 0, time.UTC)
	k1 := GenerateSagaIDAt("A", "B", 100, now)
	k2 := GenerateSagaIDAt("A", "B", 200, now)
	assert.NotEqual(t, k1, k2)
}

func TestComputeSagaID_DifferentAccounts(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 0, 0, 0, time.UTC)
	k1 := GenerateSagaIDAt("A", "B", 100, now)
	k2 := GenerateSagaIDAt("A", "C", 100, now)
	assert.NotEqual(t, k1, k2)
}

func TestComputeSagaID_Now(t *testing.T) {
	k := GenerateSagaID("A", "B", 100)
	assert.NotEmpty(t, k)
}
