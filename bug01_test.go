package cfglayer_test

import (
	"context"
	"testing"
)

func TestBug01_MergeStackIsolate(t *testing.T) {
	m := newMerger(t)
	push(t, m, "l1", map[string]string{"k": "v1"})
	push(t, m, "l2", map[string]string{"k": "v2"})
	merged, err := m.MergeStack(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	merged["k"] = "mutated"
	merged2, _ := m.MergeStack(context.Background())
	if merged2["k"] == "mutated" {
		t.Fatal("merge alias")
	}
}
