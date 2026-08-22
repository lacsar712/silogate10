package chute

import (
	"errors"
	"testing"
)

// This test pins the silo-chute fanout summary contract described by the
// production symptom: when a single target fails during a multi-chute parallel
// fan-out, the batch-level summary status (done) must report failure and carry
// the reason, so upstream layers cannot read done=true and believe the whole
// batch finished. done and err must agree: done==true iff err==nil and every
// target succeeded.
func TestFanoutMarkSummaryMatchesSinglePointFailure(t *testing.T) {
	t.Run("all targets succeed -> summary done, no error", func(t *testing.T) {
		done, err := FanoutMark([]string{"a", "b", "c"}, func(string) error {
			return nil
		})
		if !done {
			t.Fatalf("done: want true (batch complete), got false")
		}
		if err != nil {
			t.Fatalf("err: want nil, got %v", err)
		}
	})

	t.Run("one target fails -> summary not done and carries reason", func(t *testing.T) {
		boom := errors.New("chute 5 blocked")
		done, err := FanoutMark([]string{"a", "b", "c"}, func(target string) error {
			if target == "b" {
				return boom
			}
			return nil
		})
		if done {
			t.Fatalf("done: want false (batch incomplete) on single-point failure, got true")
		}
		if err == nil {
			t.Fatalf("err: want non-nil carrying the failure reason, got nil")
		}
		if !errors.Is(err, boom) {
			t.Fatalf("err: want reason wrapped (%v), got %v", boom, err)
		}
	})

	t.Run("empty target set is trivially done", func(t *testing.T) {
		done, err := FanoutMark(nil, func(string) error { return nil })
		if !done || err != nil {
			t.Fatalf("(done,err): want (true,nil), got (%v,%v)", done, err)
		}
	})
}
