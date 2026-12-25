package api

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"backend_go/db"
	"backend_go/pubsub"

	"github.com/danielgtaylor/huma/v2/sse"
)

func TestStreamPostUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		input := &StreamPostUpdatesInput{TopicID: 1, Page: 2}
		key := pubsub.PostsPubSubKey(input.TopicID, input.Page)
		var messages []sse.Message
		done := make(chan struct{})
		go func() {
			defer close(done)
			StreamPostUpdates(ctx, input, func(msg sse.Message) error {
				messages = append(messages, msg)
				return nil
			})
		}()
		synctest.Wait()
		post := db.Post{ID: 42}
		pubsub.PostsPubSub.Publish(key, post)
		synctest.Wait()
		if len(messages) != 1 || messages[0].Data != post {
			t.Fatalf("unexpected update: %v", messages)
		}
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if len(messages) != 2 || messages[1].Comment == "" {
			t.Fatalf("missing heartbeat: %v", messages)
		}
		cancel()
		<-done
	})
}

func TestStreamPostUpdatesOverflow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input := &StreamPostUpdatesInput{TopicID: 3, Page: 1}
		key := pubsub.PostsPubSubKey(input.TopicID, input.Page)
		// Block delivery while the subscriber queue fills up.
		messages := make(chan sse.Message)
		go func() {
			defer close(messages)
			StreamPostUpdates(t.Context(), input, func(msg sse.Message) error {
				messages <- msg
				if _, ok := msg.Data.(*PostResync); ok {
					return context.Canceled
				}
				return nil
			})
		}()
		synctest.Wait()
		pubsub.PostsPubSub.Publish(key, db.Post{ID: 1})
		synctest.Wait()
		for range 21 {
			pubsub.PostsPubSub.Publish(key, db.Post{})
		}
		<-messages
		if msg := <-messages; msg.Data != (*PostResync)(nil) {
			t.Fatalf("expected resync, got %v", msg)
		}
		if _, ok := <-messages; ok {
			t.Fatal("stream continued after send failed")
		}
	})
}

func TestPostStreamRequiresAuthAndPage(t *testing.T) {
	f := setupPostAPI(t)
	userRequest(t, f.handler, "GET", "/posts/1/stream?page=1", "", nil, 401)
	userRequest(t, f.handler, "GET", "/posts/1/stream", f.token, nil, 422)
}
