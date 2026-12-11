package library

import "testing"

func TestLikes(t *testing.T) {
	var l Likes
	if _, known := l.Get("a"); known {
		t.Fatal("empty cache knows a")
	}
	l.Set("a", true)
	l.Set("b", false)
	if v, k := l.Get("a"); !v || !k {
		t.Fatal("a should be liked")
	}
	if v, k := l.Get("b"); v || !k {
		t.Fatal("b should be known and not liked")
	}
}
