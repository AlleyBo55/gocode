package vim

// This file is the single definition of the vim key bindings: which key
// triggers which motion, operator, or text object, and how a count prefix
// applies to it. Normal mode, operator-pending mode, visual mode, and the
// operator range applier all read these tables instead of restating the
// key lists in their own switches, so adding or rebinding a key is one
// row here rather than an edit in every mode handler.
//
// The prefix keys g (gg), f, and F are not rows: they wait for a second
// keypress, so their handlers stay in transitions.go.

// countPolicy says how a motion key treats a numeric count prefix in
// normal mode.
type countPolicy int

const (
	// countApplies passes the resolved count to the motion (h/j/k/l/w/b/e).
	countApplies countPolicy = iota
	// countClears discards any count and moves once ($/G).
	countClears
	// countDigit is the '0' key: it extends a count already being typed
	// and only moves to line start when no count is in progress.
	countDigit
)

// motionKeyDef binds one key to the motion it triggers.
type motionKeyDef struct {
	key    rune
	motion Motion
	count  countPolicy
}

// motionKeyDefs is every direct motion key, in the order the normal-mode
// handler used to list them: basic, word, then line/doc motions.
var motionKeyDefs = []motionKeyDef{
	{'h', MotionLeft, countApplies},
	{'j', MotionDown, countApplies},
	{'k', MotionUp, countApplies},
	{'l', MotionRight, countApplies},
	{'w', MotionWordForward, countApplies},
	{'b', MotionWordBack, countApplies},
	{'e', MotionWordEnd, countApplies},
	{'0', MotionLineStart, countDigit},
	{'$', MotionLineEnd, countClears},
	{'G', MotionDocEnd, countClears},
}

// motionKeyDefFor returns the motion binding for key, if any.
func motionKeyDefFor(key rune) (motionKeyDef, bool) {
	for _, def := range motionKeyDefs {
		if def.key == key {
			return def, true
		}
	}
	return motionKeyDef{}, false
}

// applyNormalMotionKey runs a motion key in normal mode, honouring the
// row's count policy.
func applyNormalMotionKey(s *VimState, def motionKeyDef) {
	switch def.count {
	case countDigit:
		if s.CountBuf == "" {
			s.Cursor = ApplyMotion(s, def.motion, 1)
		} else {
			s.CountBuf += string(def.key)
		}
	case countClears:
		resolveCount(s)
		s.Cursor = ApplyMotion(s, def.motion, 1)
	default:
		s.Cursor = ApplyMotion(s, def.motion, resolveCount(s))
	}
}

// operatorKeyDef binds one key to an operator and the mode the editor is
// left in after that operator completes (dd/yy/visual d/y end in normal
// mode, cc/visual c end in insert mode).
type operatorKeyDef struct {
	key     rune
	op      Operator
	endMode VimMode
}

// operatorKeyDefs is every operator key.
var operatorKeyDefs = []operatorKeyDef{
	{'d', OpDelete, ModeNormal},
	{'c', OpChange, ModeInsert},
	{'y', OpYank, ModeNormal},
}

// operatorKeyDefFor returns the operator binding for key, if any.
func operatorKeyDefFor(key rune) (operatorKeyDef, bool) {
	for _, def := range operatorKeyDefs {
		if def.key == key {
			return def, true
		}
	}
	return operatorKeyDef{}, false
}

// operatorDefFor returns the binding row for an operator value, if any.
func operatorDefFor(op Operator) (operatorKeyDef, bool) {
	for _, def := range operatorKeyDefs {
		if def.op == op {
			return def, true
		}
	}
	return operatorKeyDef{}, false
}

// textObjectKeyDef binds the key typed after i/a to its inner and around
// text objects.
type textObjectKeyDef struct {
	key    rune
	inner  TextObject
	around TextObject
}

// textObjectKeyDefs is every text-object key. '(' and ')' are separate
// rows naming the same paren objects, as the old switch listed both.
var textObjectKeyDefs = []textObjectKeyDef{
	{'w', TextObjInnerWord, TextObjAWord},
	{'"', TextObjInnerQuote, TextObjAQuote},
	{'(', TextObjInnerParen, TextObjAParen},
	{')', TextObjInnerParen, TextObjAParen},
}

// textObjectKeyDefFor returns the text-object binding for key, if any.
func textObjectKeyDefFor(key rune) (textObjectKeyDef, bool) {
	for _, def := range textObjectKeyDefs {
		if def.key == key {
			return def, true
		}
	}
	return textObjectKeyDef{}, false
}
