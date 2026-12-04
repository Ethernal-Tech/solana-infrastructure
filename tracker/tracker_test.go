package tracker

import (
	"testing"
	"time"

	"github.com/Ethernal-Tech/solana-infrastructure/sendtx/skyline_program"
	"github.com/stretchr/testify/require"
)

func TestGetSlotsToQueryBlocks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		input     []uint64
		threshold uint64
		expected  []uint64
	}{
		{
			name:      "includes exact threshold slots",
			input:     []uint64{100, 101, 102, 200, 201, 300},
			threshold: 100,
			expected:  []uint64{100, 200, 300},
		},
		{
			name:      "includes last block before next threshold when boundary slot missing",
			input:     []uint64{95, 99, 101, 150, 199, 205},
			threshold: 100,
			expected:  []uint64{99, 199},
		},
		{
			name:      "does not duplicate when next slot is exact threshold",
			input:     []uint64{98, 99, 100, 101},
			threshold: 100,
			expected:  []uint64{100},
		},
		{
			name:      "empty input",
			input:     []uint64{},
			threshold: 100,
			expected:  []uint64{},
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := getSlotsToQueryBlocks(tc.input, tc.threshold)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestChainHeadCatchUpWait(t *testing.T) {
	t.Parallel()

	const (
		target      = defaultChainHeadTargetBlockCount
		avgSlotTime = defaultAvgSlotTime
	)

	t.Run("enough blocks needs no wait", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, time.Duration(0), chainHeadCatchUpWait(30, target, avgSlotTime))
		require.Equal(t, time.Duration(0), chainHeadCatchUpWait(33, target, avgSlotTime))
	})

	t.Run("partial batch waits for remaining slots", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, 3818*time.Millisecond, chainHeadCatchUpWait(7, target, avgSlotTime))
	})

	t.Run("empty result waits for full target", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, 4980*time.Millisecond, chainHeadCatchUpWait(0, target, avgSlotTime))
	})

	t.Run("wait scales with the configured slot time", func(t *testing.T) {
		t.Parallel()
		// The same shortfall on a chain running twice as fast is half the wait.
		require.Equal(t, 1909*time.Millisecond, chainHeadCatchUpWait(7, target, avgSlotTime/2))
	})

	t.Run("wait scales with the configured target", func(t *testing.T) {
		t.Parallel()
		require.Equal(t, 1660*time.Millisecond, chainHeadCatchUpWait(0, 10, avgSlotTime))
		require.Equal(t, time.Duration(0), chainHeadCatchUpWait(10, 10, avgSlotTime))
	})
}

func TestWithoutHotWalletIncrementsBesideBatch(t *testing.T) {
	t.Parallel()

	event := func(discriminator [8]byte, topLevelIndex int) readyEvent {
		return readyEvent{emitted: emittedEvent{data: append(discriminator[:], 1, 2, 3), topLevelIndex: topLevelIndex}}
	}

	increment := event(skyline_program.Event_HotWalletIncrementEvent, 0)
	executed := event(skyline_program.Event_TransactionExecutedEvent, 1)
	request := event(skyline_program.Event_BridgeRequestEvent, 2)
	laterIncrement := event(skyline_program.Event_HotWalletIncrementEvent, 3)

	testCases := []struct {
		name     string
		input    []readyEvent
		expected []readyEvent
	}{
		{
			name:     "drops increments beside a batch",
			input:    []readyEvent{increment, executed, request, laterIncrement},
			expected: []readyEvent{executed, request},
		},
		{
			name:     "keeps increments when no batch is ready, none emitted or skipped",
			input:    []readyEvent{increment, request, laterIncrement},
			expected: []readyEvent{increment, request, laterIncrement},
		},
		{
			name:     "keeps a batch alone",
			input:    []readyEvent{executed},
			expected: []readyEvent{executed},
		},
		{
			name:     "no events",
			input:    nil,
			expected: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expected, withoutHotWalletIncrementsBesideBatch(tc.input))
		})
	}
}
