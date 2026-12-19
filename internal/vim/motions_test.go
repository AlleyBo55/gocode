package vim

import "testing"

// TestApplyMotion_LineMotions pins the line motions (0, $, j, k) that share
// the lineStartIndex/lineEndIndex/columnTarget helpers, including empty lines, column
// clamping on short lines, the column surviving a short or empty line in
// between, counts running past the first/last line, and the empty buffer.
func TestApplyMotion_LineMotions(t *testing.T) {
	tests := []struct {
		buffer string
		cursor int
		motion Motion
		count  int
		want   int
	}{
		{buffer: "hello world", cursor: 6, motion: MotionLineStart, count: 1, want: 0},
		{buffer: "hello world", cursor: 2, motion: MotionLineEnd, count: 1, want: 10},
		{buffer: "abc\ndefgh\nij", cursor: 6, motion: MotionLineStart, count: 1, want: 4},
		{buffer: "abc\ndefgh\nij", cursor: 5, motion: MotionLineEnd, count: 1, want: 8},
		{buffer: "abc\n\nij", cursor: 4, motion: MotionLineStart, count: 1, want: 4},
		{buffer: "abc\n\nij", cursor: 4, motion: MotionLineEnd, count: 1, want: 6},
		{buffer: "abc\ndefgh\nij", cursor: 1, motion: MotionDown, count: 1, want: 5},
		{buffer: "abc\ndefgh\nij", cursor: 2, motion: MotionDown, count: 2, want: 11},
		{buffer: "longline\nx\nlongline", cursor: 6, motion: MotionDown, count: 2, want: 17},
		{buffer: "abc\n\nij", cursor: 2, motion: MotionDown, count: 1, want: 4},
		{buffer: "abc\n\nij", cursor: 2, motion: MotionDown, count: 2, want: 6},
		{buffer: "abc\ndef", cursor: 1, motion: MotionDown, count: 5, want: 5},
		{buffer: "abc\n", cursor: 1, motion: MotionDown, count: 1, want: 3},
		{buffer: "abc", cursor: 1, motion: MotionDown, count: 1, want: 1},
		{buffer: "abc\ndefgh\nij", cursor: 10, motion: MotionUp, count: 1, want: 4},
		{buffer: "abc\ndefgh\nij", cursor: 11, motion: MotionUp, count: 2, want: 1},
		{buffer: "longline\nx\nlongline", cursor: 15, motion: MotionUp, count: 2, want: 4},
		{buffer: "abc\n\nij", cursor: 6, motion: MotionUp, count: 1, want: 4},
		{buffer: "abc\n\nij", cursor: 6, motion: MotionUp, count: 2, want: 1},
		{buffer: "abc\ndef", cursor: 5, motion: MotionUp, count: 5, want: 1},
		{buffer: "\nabc", cursor: 2, motion: MotionUp, count: 1, want: 0},
		{buffer: "abc", cursor: 1, motion: MotionUp, count: 1, want: 1},
		{buffer: "", cursor: 0, motion: MotionDown, count: 1, want: 0},
		{buffer: "", cursor: 0, motion: MotionUp, count: 1, want: 0},
		{buffer: "", cursor: 0, motion: MotionLineEnd, count: 1, want: 0},
		{buffer: "abc\ndef", cursor: 3, motion: MotionDown, count: 1, want: 6},
		{buffer: "abc\ndef", cursor: 3, motion: MotionUp, count: 1, want: 3},
	}
	for _, tt := range tests {
		s := &VimState{Buffer: []rune(tt.buffer), Cursor: tt.cursor}
		if got := ApplyMotion(s, tt.motion, tt.count); got != tt.want {
			t.Errorf("ApplyMotion(%q, cursor %d, motion %d, count %d) = %d, want %d",
				tt.buffer, tt.cursor, tt.motion, tt.count, got, tt.want)
		}
	}
}
