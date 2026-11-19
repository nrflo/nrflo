package repo

import (
	"testing"

	"be/internal/clock"
	"be/internal/model"
)

func TestInboxListStatusFilter(t *testing.T) {
	t.Parallel()
	database := newTestDB(t)
	r := NewNotificationInboxRepo(database, clock.Real())
	var notes []*model.InboxNotification
	for _, project := range []string{"a", "a", "a", "b", ""} {
		n := &model.InboxNotification{ProjectID: project, EventType: "orchestration.completed", Payload: []byte(`{}`)}
		if err := r.Insert(n); err != nil {
			t.Fatal(err)
		}
		notes = append(notes, n)
	}
	a := "a"
	// a: notes[0] read; b: notes[3] read; "": unread.
	for _, i := range []int{0, 3} {
		if err := r.MarkRead(nil, notes[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	upper := "A"
	cases := []struct {
		name                string
		project             *string
		status              model.InboxStatus
		total, unread, rows int
	}{
		{"project all", &upper, model.InboxStatusAll, 3, 2, 3},
		{"project unread", &upper, model.InboxStatusUnread, 2, 2, 2},
		{"project read", &upper, model.InboxStatusRead, 1, 2, 1},
		{"project lower unread", &a, model.InboxStatusUnread, 2, 2, 2},
		{"nil all", nil, model.InboxStatusAll, 5, 3, 5},
		{"nil unread", nil, model.InboxStatusUnread, 3, 3, 3},
		{"nil read", nil, model.InboxStatusRead, 2, 3, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := r.List(tc.project, tc.status, 50, 0)
			if err != nil {
				t.Fatal(err)
			}
			if res.Total != tc.total || res.Unread != tc.unread || len(res.Notifications) != tc.rows {
				t.Fatalf("total=%d unread=%d rows=%d, want %d/%d/%d", res.Total, res.Unread, len(res.Notifications), tc.total, tc.unread, tc.rows)
			}
			for _, n := range res.Notifications {
				if tc.status == model.InboxStatusUnread && n.ReadAt != nil {
					t.Errorf("read row %s in unread list", n.ID)
				}
				if tc.status == model.InboxStatusRead && n.ReadAt == nil {
					t.Errorf("unread row %s in read list", n.ID)
				}
				if tc.project != nil && n.ProjectID != "a" {
					t.Errorf("row from project %q in scope a", n.ProjectID)
				}
			}
		})
	}

	t.Run("paging inside filtered set", func(t *testing.T) {
		seen := map[string]bool{}
		for offset := 0; offset < 4; offset++ {
			res, err := r.List(nil, model.InboxStatusUnread, 1, offset)
			if err != nil {
				t.Fatal(err)
			}
			if offset < 3 {
				if len(res.Notifications) != 1 || res.Notifications[0].ReadAt != nil || res.Total != 3 {
					t.Fatalf("offset %d: %+v", offset, res)
				}
				seen[res.Notifications[0].ID] = true
			} else if len(res.Notifications) != 0 {
				t.Fatalf("offset past filtered set returned %d rows", len(res.Notifications))
			}
		}
		if len(seen) != 3 {
			t.Fatalf("paging returned %d distinct rows, want 3", len(seen))
		}
	})
}
