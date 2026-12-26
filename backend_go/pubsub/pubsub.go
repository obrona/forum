package pubsub

import (
	"backend_go/db"
	"strconv"
	"strings"
	"sync"
)

func drain[T any](c chan T) {
	for {
		select {
		case <-c:
		default:
			return
		}
	}
}

type Event[V any] struct {
	val    V
	resync bool
}

func (e Event[V]) Value() V       { return e.val }
func (e Event[V]) IsResync() bool { return e.resync }

type PubSub[K comparable, V any] struct {
	rwmu     sync.RWMutex
	subs     map[K]map[chan Event[V]]bool
	chanSize int
}

func NewPubSub[K comparable, V any](sz int) *PubSub[K, V] {
	return &PubSub[K, V]{
		sync.RWMutex{},
		make(map[K]map[chan Event[V]]bool),
		sz,
	}
}

func (pubsub *PubSub[K, V]) Publish(key K, val V) {
	pubsub.rwmu.RLock()
	defer pubsub.rwmu.RUnlock()

	sets, ok := pubsub.subs[key]
	if !ok {
		return
	}

	for k := range sets {
		event := Event[V]{val, false}

	retry:
		for {
			select {
			case k <- event:
				break retry
			default:
				drain(k)
				event.resync = true
			}
		}
	}
}

func (pubsub *PubSub[K, V]) Subscribe(key K) (chan Event[V], func()) {
	pubsub.rwmu.Lock()
	defer pubsub.rwmu.Unlock()

	sets, ok := pubsub.subs[key]
	if !ok {
		sets = make(map[chan Event[V]]bool)
		pubsub.subs[key] = sets
	}

	c := make(chan Event[V], pubsub.chanSize)
	sets[c] = true

	clear := func() {
		pubsub.rwmu.Lock()
		defer pubsub.rwmu.Unlock()

		delete(sets, c)
		if len(sets) == 0 {
			delete(pubsub.subs, key)
		}
	}

	return c, clear
}

var PostsPubSub = NewPubSub[string, db.Post](20)

func PostsPubSubKey(topicID int64, page int) string {
	return strconv.FormatInt(topicID, 10) + " " + strconv.Itoa(page)
}

var CommentsPubSub = NewPubSub[string, db.Comment](20)

func CommentsPubSubKey(postID int64, page int, parentCommentID *int64) string {
	var pid int64
	if parentCommentID == nil {
		pid = -1
	} else {
		pid = *parentCommentID
	}

	parts := []string{strconv.FormatInt(postID, 10), strconv.Itoa(page), strconv.FormatInt(pid, 10)}
	return strings.Join(parts, " ")
}
