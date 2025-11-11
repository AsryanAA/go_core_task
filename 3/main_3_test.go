package stringintmap

import "testing"

func TestAdd(t *testing.T) {
	m := New()
	m.Add("a", 1)

	if v, ok := m.Get("a"); !ok || v != 1 {
		t.Errorf("expected a=1, got %v, ok=%v", v, ok)
	}
}

func TestRemove(t *testing.T) {
	m := New()
	m.Add("a", 1)
	m.Remove("a")

	if _, ok := m.Get("a"); ok {
		t.Errorf("expected key 'a' to be removed")
	}
}

func TestCopy(t *testing.T) {
	m := New()
	m.Add("a", 1)
	m.Add("b", 2)

	copyMap := m.Copy()

	if len(copyMap) != 2 {
		t.Errorf("copy size expected 2, got %d", len(copyMap))
	}

	// оригинал не должен поменяться
	copyMap["a"] = 99

	if v, _ := m.Get("a"); v != 1 {
		t.Errorf("original map modified through copy")
	}
}

func TestExists(t *testing.T) {
	m := New()
	m.Add("a", 1)

	if !m.Exists("a") {
		t.Errorf("expected key 'a' to exist")
	}

	if m.Exists("b") {
		t.Errorf("expected key 'b' NOT to exist")
	}
}

func TestGet(t *testing.T) {
	var (
		ok bool
		v  int
	)

	m := New()
	m.Add("a", 10)

	if v, ok = m.Get("a"); !ok || v != 10 {
		t.Errorf("expected v=10, ok=true; got %v, %v", v, ok)
	}

	if _, ok = m.Get("missing"); ok {
		t.Errorf("expected ok=false for missing key")
	}
}
