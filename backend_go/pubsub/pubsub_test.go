package pubsub

import (
	"sync"
	"testing"
	"time"
)

func TestPubSubSimple(t *testing.T) {
	pubsub := NewPubSub[int, int](2)
	sub_cnt := 4
	pub_cnt := 2
	key := 11
	val := 69

	var signal, wg sync.WaitGroup
	signal.Add(sub_cnt)
	for range sub_cnt {
		wg.Go(func() {
			c, close := pubsub.Subscribe(key)
			signal.Done()
			defer close()

			ti := time.NewTimer(5 * time.Second)
			defer ti.Stop()

			select {
			case ev := <-c:
				if ev.resync {
					t.Error()
				} else if ev.val != val {
					t.Error()
				}
			case <-ti.C:
				t.Error()
			}
		})
	}

	signal.Wait()
	for range pub_cnt {
		wg.Go(func() {
			pubsub.Publish(key, val)
		})
	}

	wg.Wait()
}

func TestPubSubResync(t *testing.T) {
	pubsub := NewPubSub[int, int](1)

	c, unsubscribe := pubsub.Subscribe(11)
	defer unsubscribe()

	pubsub.Publish(11, 69) // Fill the buffer
	pubsub.Publish(11, 70) // Trigger resync

	select {
	case ev := <-c:
		if !ev.resync {
			t.Errorf("expected resync, got %+v", ev)
		}
	default:
		t.Fatal("expected a resync event, got nothing")
	}
}
