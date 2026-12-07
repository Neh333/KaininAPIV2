package bagcleanup

import (
	"context"
	"testing"
	"time"
)

type bagRepositoryStub struct {
	cutoffs chan time.Time
}

func (r *bagRepositoryStub) DeleteExpiredGuestBags(_ context.Context, cutoff time.Time) (int64, error) {
	r.cutoffs <- cutoff
	return 0, nil
}

func TestRunCleansUpExpiredBagsOnStart(t *testing.T) {
	repository := &bagRepositoryStub{cutoffs: make(chan time.Time, 1)}
	service := New(repository)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		service.Run(ctx)
		close(done)
	}()

	var cutoff time.Time
	select {
	case cutoff = <-repository.cutoffs:
	case <-time.After(time.Second):
		t.Fatal("expected cleanup to run on startup")
	}

	expectedCutoff := time.Now().UTC().Add(-bagRetentionPeriod)
	if cutoff.Before(expectedCutoff.Add(-time.Second)) || cutoff.After(expectedCutoff.Add(time.Second)) {
		t.Fatalf("cleanup cutoff = %s, expected close to %s", cutoff, expectedCutoff)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cleanup service did not stop after cancellation")
	}
}
