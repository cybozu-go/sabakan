package etcd

import (
	"context"
	"os"
	"testing"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func TestLastRev(t *testing.T) {
	t.Parallel()

	d, _ := testNewDriver(t)

	dirName, err := os.MkdirTemp("", "sabakan-test")
	if err != nil {
		t.Fatal(err)
	}
	d.dataDir = dirName
	defer os.RemoveAll(dirName)

	rev := d.loadLastRev()
	if rev != 0 {
		t.Error("initial revision must be zero")
	}

	err = d.saveLastRev(123)
	if err != nil {
		t.Fatal(err)
	}

	rev = d.loadLastRev()
	if rev != 123 {
		t.Error("saved revision cannot be loaded")
	}

	err = d.saveLastRev(0)
	if err != nil {
		t.Fatal(err)
	}

	rev = d.loadLastRev()
	if rev != 0 {
		t.Error("failed to reset the revision")
	}
}

func TestPoolEventsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sendCh := make(chan EventPool)
	recvCh := make(chan EventPool)
	done := make(chan struct{})

	go func() {
		defer close(done)
		poolEvents(ctx, sendCh, recvCh)
	}()

	select {
	case recvCh <- EventPool{
		Rev:    1,
		Events: []*clientv3.Event{{}},
	}:
	case <-time.After(5 * time.Second):
		t.Fatal("failed to send events")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("poolEvents did not stop after cancellation")
	}
}
