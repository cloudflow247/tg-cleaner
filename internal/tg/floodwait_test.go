package tg

import (
	"context"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tgerr"
)

// invokerFunc adapts a function to tg.Invoker for tests.
type invokerFunc func(ctx context.Context, input bin.Encoder, output bin.Decoder) error

func (f invokerFunc) Invoke(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
	return f(ctx, input, output)
}

func floodErr(seconds int) error {
	return &tgerr.Error{Code: 420, Type: tgerr.ErrFloodWait, Argument: seconds, Message: "FLOOD_WAIT"}
}

// withFakeSleep swaps floodSleep for a recorder that never actually sleeps,
// restoring the original when the test ends.
func withFakeSleep(t *testing.T) *[]time.Duration {
	t.Helper()
	var slept []time.Duration
	orig := floodSleep
	floodSleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}
	t.Cleanup(func() { floodSleep = orig })
	return &slept
}

func TestFloodWaitWaiter_RetriesThenSucceeds(t *testing.T) {
	slept := withFakeSleep(t)

	calls := 0
	next := invokerFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		if calls == 1 {
			return floodErr(3)
		}
		return nil
	})

	err := floodWaitWaiter(nil).Handle(next)(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("expected success after retry, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 invocations (1 flood + 1 retry), got %d", calls)
	}
	if len(*slept) != 1 || (*slept)[0] != 3*time.Second {
		t.Fatalf("expected one 3s sleep, got %v", *slept)
	}
}

func TestFloodWaitWaiter_FailsFastBeyondCap(t *testing.T) {
	slept := withFakeSleep(t)

	beyond := int(maxFloodWait/time.Second) + 60
	calls := 0
	next := invokerFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		return floodErr(beyond)
	})

	err := floodWaitWaiter(nil).Handle(next)(context.Background(), nil, nil)
	if _, ok := tgerr.AsFloodWait(err); !ok {
		t.Fatalf("expected flood-wait error surfaced past cap, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected no retry past cap, got %d invocations", calls)
	}
	if len(*slept) != 0 {
		t.Fatalf("expected no sleep past cap, got %v", *slept)
	}
}

func TestFloodWaitWaiter_PassesThroughOtherErrors(t *testing.T) {
	withFakeSleep(t)

	sentinel := context.DeadlineExceeded
	calls := 0
	next := invokerFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		return sentinel
	})

	err := floodWaitWaiter(nil).Handle(next)(context.Background(), nil, nil)
	if err != sentinel {
		t.Fatalf("expected sentinel error passed through, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected single invocation for non-flood error, got %d", calls)
	}
}

func TestFloodWaitWaiter_NotifiesOnWait(t *testing.T) {
	withFakeSleep(t)

	var notified []time.Duration
	calls := 0
	next := invokerFunc(func(context.Context, bin.Encoder, bin.Decoder) error {
		calls++
		if calls == 1 {
			return floodErr(30)
		}
		return nil
	})

	notify := func(d time.Duration) { notified = append(notified, d) }
	if err := floodWaitWaiter(notify).Handle(next)(context.Background(), nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(notified) != 1 || notified[0] != 30*time.Second {
		t.Fatalf("expected notify(30s), got %v", notified)
	}
}
