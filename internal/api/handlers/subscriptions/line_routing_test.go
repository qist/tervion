package subscriptions

import (
	"testing"
	"time"

	"github.com/qist/tervion/internal/model/entity"
)

func TestFilterMembersByLineWithTags(t *testing.T) {
	members := []entity.NodeGroupMember{
		{ID: 1, InboundConfigID: 11},  // server 101: telecom
		{ID: 2, InboundConfigID: 12},  // server 102: unicom
		{ID: 3, InboundConfigID: 13},  // server 103: generic (empty tags)
		{ID: 4, ExternalNodeID: 21},   // external 21: mobile + hk-cn2
		{ID: 5, ExternalNodeID: 22},   // external 22: unknown to map → fail-open keep
		{ID: 6, InboundConfigID: 999}, // inbound unknown → fail-open keep
		{ID: 7, ExternalNodeID: 23},   // external 23: telecom+unicom
	}
	inboundServer := map[int64]int64{11: 101, 12: 102, 13: 103}
	serverTags := map[int64]string{101: "telecom", 102: "unicom", 103: ""}
	extTags := map[int64]string{21: "mobile,hk-cn2", 23: "telecom,unicom", 22: ""}

	ids := func(ms []entity.NodeGroupMember) []int64 {
		out := make([]int64, 0, len(ms))
		for _, m := range ms {
			out = append(out, m.ID)
		}
		return out
	}
	cases := []struct {
		line string
		want []int64
	}{
		{"telecom", []int64{1, 3, 5, 6, 7}},
		{"unicom", []int64{2, 3, 5, 6, 7}},
		{"mobile", []int64{3, 4, 5, 6}},
		{"TELECOM", []int64{1, 3, 5, 6, 7}},
		{"hk-cn2", []int64{3, 4, 5, 6}},
		{"", []int64{1, 2, 3, 4, 5, 6, 7}},
	}
	for _, c := range cases {
		got := ids(filterMembersByLineWithTags(members, inboundServer, serverTags, extTags, c.line))
		if len(got) != len(c.want) {
			t.Fatalf("line=%q got %v want %v", c.line, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("line=%q got %v want %v", c.line, got, c.want)
			}
		}
	}
}

func TestFilterMembersByLineFallbackToEmptyMeansAllOtherLine(t *testing.T) {
	members := []entity.NodeGroupMember{{ID: 1, InboundConfigID: 1}}
	got := filterMembersByLineWithTags(members, map[int64]int64{1: 10}, map[int64]string{10: "telecom"}, nil, "mobile")
	if len(got) != 0 {
		t.Fatalf("expected zero matches for other-line node, got %d", len(got))
	}
}

func TestSelectMembersSaltIsIndependentAndStable(t *testing.T) {
	sub := &entity.Subscription{ID: 9}
	tmpl := &entity.PlanTemplate{SubNodeLimit: 3}
	members := make([]entity.NodeGroupMember, 20)
	for i := range members {
		members[i] = entity.NodeGroupMember{ID: int64(i + 1), InboundConfigID: int64(i + 1)}
	}
	now := time.Now()
	got1, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "telecom")
	got2, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "telecom")
	got3, _ := selectMembersForSubscriptionSalt(sub, tmpl, members, nil, now, "unicom")
	if len(got1) != 3 || len(got2) != 3 || len(got3) != 3 {
		t.Fatalf("unexpected selection lengths: %d %d %d", len(got1), len(got2), len(got3))
	}
	for i := range got1 {
		if got1[i].ID != got2[i].ID {
			t.Fatalf("same salt must be stable: %v vs %v", got1, got2)
		}
	}
	same := true
	for i := range got1 {
		if got1[i].ID != got3[i].ID {
			same = false
		}
	}
	if same {
		t.Log("note: different salts happened to produce same 3-member subset")
	}
	if memberSelectScoreSalt(1, 2, 3, "") != memberSelectScore(1, 2, 3) {
		t.Fatal("empty salt score must match legacy memberSelectScore")
	}
	if memberSelectScoreSalt(1, 2, 3, "telecom") == memberSelectScoreSalt(1, 2, 3, "unicom") {
		t.Fatal("different salts must produce different score")
	}
}
