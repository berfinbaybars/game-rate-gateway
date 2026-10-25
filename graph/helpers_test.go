package graph

import "testing"

func TestPageInfo(t *testing.T) {
	t.Parallel()

	info := pageInfo(41, 2, 20)
	if info.totalPages != 3 || !info.hasNext || !info.hasPrevious {
		t.Fatalf("unexpected page info: %+v", info)
	}
}

func TestNumericID(t *testing.T) {
	t.Parallel()

	valid := "27"
	id, err := numericID(&valid, "developerId")
	if err != nil || id == nil || *id != 27 {
		t.Fatalf("unexpected result: id=%v err=%v", id, err)
	}

	invalid := "developer-27"
	if _, err := numericID(&invalid, "developerId"); err == nil {
		t.Fatal("expected non-numeric ID to fail")
	}
}
