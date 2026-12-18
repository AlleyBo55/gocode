package vim

import "testing"

// Every direct motion key resolves to exactly one row, and no key is
// bound twice across the motion and operator tables (normal mode looks
// motions up first, so an overlap would shadow the operator).
func TestKeyTables_NoDuplicateOrShadowedKeys(t *testing.T) {
	seen := map[rune]string{}
	for _, def := range motionKeyDefs {
		if prev, dup := seen[def.key]; dup {
			t.Fatalf("key %q bound as both %s and motion", def.key, prev)
		}
		seen[def.key] = "motion"
		if got, ok := motionKeyDefFor(def.key); !ok || got != def {
			t.Fatalf("motionKeyDefFor(%q) = %+v, %v; want %+v", def.key, got, ok, def)
		}
	}
	for _, def := range operatorKeyDefs {
		if prev, dup := seen[def.key]; dup {
			t.Fatalf("key %q bound as both %s and operator", def.key, prev)
		}
		seen[def.key] = "operator"
		if got, ok := operatorKeyDefFor(def.key); !ok || got != def {
			t.Fatalf("operatorKeyDefFor(%q) = %+v, %v; want %+v", def.key, got, ok, def)
		}
		if got, ok := operatorDefFor(def.op); !ok || got != def {
			t.Fatalf("operatorDefFor(%v) = %+v, %v; want %+v", def.op, got, ok, def)
		}
	}
	if _, ok := motionKeyDefFor('z'); ok {
		t.Fatal("'z' must not be a motion key")
	}
	if _, ok := operatorKeyDefFor('z'); ok {
		t.Fatal("'z' must not be an operator key")
	}
	if _, ok := operatorDefFor(OpNone); ok {
		t.Fatal("OpNone must not resolve to an operator row")
	}
}

// The count policies keep their old meanings: h applies the count, $
// clears it and moves once, and 0 extends a count in progress instead
// of moving.
func TestApplyNormalMotionKey_CountPolicies(t *testing.T) {
	s := &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 5, CountBuf: "3"}
	def, _ := motionKeyDefFor('h')
	applyNormalMotionKey(s, def)
	if s.Cursor != 2 || s.CountBuf != "" {
		t.Fatalf("3h: cursor=%d countBuf=%q, want 2 and cleared", s.Cursor, s.CountBuf)
	}

	s = &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 0, CountBuf: "3"}
	def, _ = motionKeyDefFor('$')
	applyNormalMotionKey(s, def)
	if s.Cursor != 10 || s.CountBuf != "" {
		t.Fatalf("3$: cursor=%d countBuf=%q, want 10 and cleared", s.Cursor, s.CountBuf)
	}

	s = &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 5, CountBuf: "1"}
	def, _ = motionKeyDefFor('0')
	applyNormalMotionKey(s, def)
	if s.Cursor != 5 || s.CountBuf != "10" {
		t.Fatalf("10 prefix: cursor=%d countBuf=%q, want 5 and \"10\"", s.Cursor, s.CountBuf)
	}

	s = &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 5}
	applyNormalMotionKey(s, def)
	if s.Cursor != 0 {
		t.Fatalf("0: cursor=%d, want 0", s.Cursor)
	}
}

// Operator-pending mode accepts exactly the motion table keys: dw
// deletes a word, d$ deletes to line end, and an unbound key cancels.
func TestHandleKey_OperatorPendingMotionTable(t *testing.T) {
	s := &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 0}
	HandleKey(s, 'd')
	if s.Mode != ModeOperatorPending || s.PendingOp != OpDelete {
		t.Fatalf("after d: mode=%v op=%v", s.Mode, s.PendingOp)
	}
	HandleKey(s, '$')
	if string(s.Buffer) != "" || s.Yanked != "hello world" {
		t.Fatalf("d$: buffer=%q yanked=%q", string(s.Buffer), s.Yanked)
	}
	if s.Mode != ModeNormal {
		t.Fatalf("d$ end mode=%v, want NORMAL", s.Mode)
	}

	s = &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 0}
	HandleKey(s, 'c')
	HandleKey(s, 'c')
	if s.Mode != ModeInsert {
		t.Fatalf("cc end mode=%v, want INSERT", s.Mode)
	}

	s = &VimState{Mode: ModeNormal, Buffer: []rune("hello world"), Cursor: 0}
	HandleKey(s, 'd')
	HandleKey(s, 'z')
	if s.Mode != ModeNormal || s.PendingOp != OpNone || string(s.Buffer) != "hello world" {
		t.Fatalf("dz must cancel: mode=%v op=%v buffer=%q", s.Mode, s.PendingOp, string(s.Buffer))
	}
}

// Text-object keys resolve inner/around from one row each, including
// both paren spellings.
func TestResolveTextObjKey_Table(t *testing.T) {
	cases := []struct {
		key         rune
		inner, want TextObject
	}{
		{'w', TextObjInnerWord, TextObjAWord},
		{'"', TextObjInnerQuote, TextObjAQuote},
		{'(', TextObjInnerParen, TextObjAParen},
		{')', TextObjInnerParen, TextObjAParen},
	}
	for _, c := range cases {
		if got := resolveTextObjKey(c.key, true); got != c.inner {
			t.Fatalf("i%c = %v, want %v", c.key, got, c.inner)
		}
		if got := resolveTextObjKey(c.key, false); got != c.want {
			t.Fatalf("a%c = %v, want %v", c.key, got, c.want)
		}
	}
	if got := resolveTextObjKey('z', true); got != TextObjNone {
		t.Fatalf("iz = %v, want none", got)
	}
}

// Visual-mode operator keys end in the table's mode.
func TestHandleKey_VisualOperatorKeys(t *testing.T) {
	s := &VimState{Mode: ModeVisual, Buffer: []rune("abc"), Cursor: 1}
	HandleKey(s, 'c')
	if string(s.Buffer) != "ac" || s.Mode != ModeInsert {
		t.Fatalf("visual c: buffer=%q mode=%v", string(s.Buffer), s.Mode)
	}
	s = &VimState{Mode: ModeVisual, Buffer: []rune("abc"), Cursor: 1}
	HandleKey(s, 'y')
	if s.Yanked != "b" || s.Mode != ModeNormal {
		t.Fatalf("visual y: yanked=%q mode=%v", s.Yanked, s.Mode)
	}
	s = &VimState{Mode: ModeVisual, Buffer: []rune("abc"), Cursor: 1}
	HandleKey(s, 'z')
	if string(s.Buffer) != "abc" || s.Mode != ModeVisual {
		t.Fatalf("visual z must be a no-op: buffer=%q mode=%v", string(s.Buffer), s.Mode)
	}
}
