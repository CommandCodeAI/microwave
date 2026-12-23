package vm

import "testing"

func TestIsWork(t *testing.T) {
	tests := []struct {
		name, out string
		want      bool
	}{
		{"idle desktop", "work=1,3\r\n", false},
		{"installer unpacking", "work=14,310 (4120 setup, 88 explorer)\r\n", true},
		{"download, little cpu", "work=0,45\r\n", true},
		{"cpu only", "work=2,0\r\n", true},
		{"no answer", "", false},
		{"garbled", "work=,\r\n", false},
	}
	for _, tc := range tests {
		if got := isWork(tc.out); got != tc.want {
			t.Errorf("%s: isWork(%q) = %v, want %v", tc.name, tc.out, got, tc.want)
		}
	}
}
