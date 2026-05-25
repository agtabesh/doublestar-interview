package breaker

import (
	"errors"
	"testing"
	"time"

	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecute_Success(t *testing.T) {
	cb := New[string]("test-success")
	result, err := cb.Execute(func() (string, error) {
		return "hello", nil
	})
	require.NoError(t, err)
	assert.Equal(t, "hello", result)
}

func TestExecute_Error(t *testing.T) {
	cb := New[string]("test-error")
	_, err := cb.Execute(func() (string, error) {
		return "", errors.New("some error")
	})
	require.Error(t, err)
	assert.Equal(t, "some error", err.Error())
}

func TestExecute_ZeroValueOnError(t *testing.T) {
	cb := New[int]("test-zero-int")
	result, err := cb.Execute(func() (int, error) {
		return 42, errors.New("fail")
	})
	require.Error(t, err)
	assert.Equal(t, 0, result)
}

func TestExecute_StructType(t *testing.T) {
	type result struct {
		X int
		Y string
	}
	cb := New[result]("test-struct")
	res, err := cb.Execute(func() (result, error) {
		return result{X: 1, Y: "a"}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, res.X)
	assert.Equal(t, "a", res.Y)
}

func TestCircuitBreaker_OpensAndRecovers(t *testing.T) {
	cb := NewWithSettings[string]("test-open", gobreaker.Settings{
		Interval:    1 * time.Minute,
		Timeout:     5 * time.Millisecond,
		MaxRequests: 1,
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.TotalFailures >= 3
		},
	})

	for range 3 {
		_, err := cb.Execute(func() (string, error) {
			return "", errors.New("fail")
		})
		require.Error(t, err)
	}

	_, err := cb.Execute(func() (string, error) {
		return "ok", nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")

	time.Sleep(10 * time.Millisecond)

	result, err := cb.Execute(func() (string, error) {
		return "recovered", nil
	})
	require.NoError(t, err)
	assert.Equal(t, "recovered", result)
}

func TestCircuitBreaker_NeedsMinSamples(t *testing.T) {
	cb := NewWithSettings[string]("test-min-samples", gobreaker.Settings{
		Interval:    1 * time.Minute,
		Timeout:     10 * time.Second,
		MaxRequests: 1,
		ReadyToTrip: func(c gobreaker.Counts) bool {
			const minSamples = 5
			if c.Requests < minSamples {
				return false
			}
			return float64(c.TotalFailures)/float64(c.Requests) >= 0.50
		},
	})

	// 4 failures (below minSamples=5, not enough to trip)
	for range 4 {
		_, err := cb.Execute(func() (string, error) {
			return "", errors.New("fail")
		})
		require.Error(t, err)
		assert.Equal(t, "fail", err.Error(), "should pass through, not circuit open")
	}

	// 5th failure reaches minSamples, trips after returning the error
	_, err := cb.Execute(func() (string, error) {
		return "", errors.New("fail")
	})
	require.Error(t, err)
	assert.Equal(t, "fail", err.Error(), "fifth call still returns inner error, then transitions to open")

	// 6th call is rejected by the now-open circuit
	_, err = cb.Execute(func() (string, error) {
		return "ok", nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "circuit breaker is open")
}
