package protocol

import (
	"reflect"
	"testing"
)

func TestShareIncludesCausalProofAndLeavesUnrelatedEventsLocal(t *testing.T) {
	var b Bundle
	readFixture(t, "late", &b)
	var ids struct{ Signal, Before, Published, After, Late, Newer string }
	readFixture(t, "ids", &ids)
	for _, c := range []struct {
		actors, have, want []string
	}{
		{[]string{"bruno"}, nil, []string{ids.Signal, ids.Published}},
		{[]string{"bruno"}, []string{ids.Signal}, []string{ids.Published}},
		{[]string{"carla"}, nil, []string{ids.Signal, ids.Before, ids.Published, ids.After, ids.Late, ids.Newer}},
	} {
		batch, err := share(b, c.actors, c.have)
		if err != nil || batch.Remaining != 0 {
			t.Fatal(batch, err)
		}
		actual := map[string]bool{}
		for _, e := range batch.Events {
			actual[e.ID] = true
		}
		expected := map[string]bool{}
		for _, id := range c.want {
			expected[id] = true
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Fatal(c.actors, actual, expected)
		}
		if len(c.have) == 0 {
			if _, err := Replay(Bundle{Manifest: b.Manifest, Events: batch.Events}); err != nil {
				t.Fatal(err)
			}
		}
	}
}
