package api

import (
	"encoding/json"
	"slices"
	"testing"

	"backend_go/db"
)

func TestGetAllTopics(t *testing.T) {
	f := setupPostAPI(t)
	data := userRequest(t, f.handler, "GET", "/topics", f.token, nil, 200)
	var topics []db.Topic
	if err := json.Unmarshal(data, &topics); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(topics, f.topic) {
		t.Error("missing test topic")
	}
}
