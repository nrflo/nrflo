package repo

import (
	"be/internal/clock"
	"be/internal/model"
	"testing"
)

func TestInboxScopePaginationAndReadState(t *testing.T) {
	t.Parallel()
	database := newTestDB(t)
	r := NewNotificationInboxRepo(database, clock.Real())
	var notes []*model.InboxNotification
	for _, project := range []string{"a", "b", "", "a"} {
		n := &model.InboxNotification{ProjectID: project, EventType: "orchestration.completed", Payload: []byte(`{"message":"done"}`)}
		if err := r.Insert(n); err != nil {
			t.Fatal(err)
		}
		notes = append(notes, n)
	}
	a := "A"
	result, err := r.List(&a, model.InboxStatusAll, 1, 0)
	if err != nil || result.Total != 2 || result.Unread != 2 || len(result.Notifications) != 1 {
		t.Fatalf("project page: %+v, %v", result, err)
	}
	if err := r.MarkRead(&a, notes[1].ID); err != nil {
		t.Fatal(err)
	}
	if count, _ := r.CountUnread(); count != 4 {
		t.Fatal("cross-project mark changed read state")
	}
	if err := r.MarkRead(&a, notes[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := r.MarkRead(&a, ""); err != nil {
		t.Fatal(err)
	}
	if count, _ := r.CountUnread(); count != 2 {
		t.Fatalf("project mark-all: %d unread", count)
	}
	result, err = r.List(nil, model.InboxStatusAll, 2, 2)
	if err != nil || result.Total != 4 || len(result.Notifications) != 2 {
		t.Fatalf("combined page: %+v, %v", result, err)
	}
	if err := r.MarkRead(nil, ""); err != nil {
		t.Fatal(err)
	}
	if count, _ := r.CountUnread(); count != 0 {
		t.Fatalf("global mark-all: %d unread", count)
	}
	result, err = r.List(&a, model.InboxStatusAll, 50, 0)
	if err != nil || result.Notifications[0].ReadAt == nil {
		t.Fatalf("read state not persisted: %+v, %v", result, err)
	}
}

func TestInboxListDefaultLimit(t *testing.T) {
	t.Parallel()
	database := newTestDB(t)
	r := NewNotificationInboxRepo(database, clock.Real())
	for i := 0; i < 21; i++ {
		if err := r.Insert(&model.InboxNotification{ProjectID: "p", EventType: "orchestration.completed", Payload: []byte("{}")}); err != nil {
			t.Fatal(err)
		}
	}
	p := "p"
	for _, tc := range []struct{ limit, offset, rows int }{
		{0, 0, 20}, {-1, 0, 20}, {101, 0, 20}, {100, 0, 21}, {20, 20, 1},
	} {
		res, err := r.List(&p, model.InboxStatusAll, tc.limit, tc.offset)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Notifications) != tc.rows || res.Total != 21 {
			t.Errorf("List(limit=%d, offset=%d): rows=%d total=%d, want rows=%d total=21", tc.limit, tc.offset, len(res.Notifications), res.Total, tc.rows)
		}
	}
}
