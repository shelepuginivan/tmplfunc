package tmplfunc_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestStrings_center(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: "{{ . | center 3 }}",
			data: "a",
			want: " a ",
		},
		{
			tmpl: "{{ . | center 4 }}",
			data: "b",
			want: " b  ",
		},
		{
			tmpl: "{{ . | center 4 }}",
			data: "abcdefgh",
			want: "abcdefgh",
		},
		{
			tmpl: "{{ . | center 12 }}",
			data: "テンプレート",
			want: "   テンプレート   ",
		},
		{
			tmpl: "{{ . | center 100 }}",
			data: "",
			want: strings.Repeat(" ", 100),
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_ljust(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: "{{ . | ljust 4 }}",
			data: "x",
			want: "x   ",
		},
		{
			tmpl: "{{ . | ljust 6 }}",
			data: "  ы",
			want: "  ы   ",
		},
		{
			tmpl: "{{ . | ljust 3 }}",
			data: "12345678",
			want: "12345678",
		},
		{
			tmpl: "{{ . | ljust 8 }}",
			data: "📡📡📡",
			want: "📡📡📡     ",
		},
		{
			tmpl: "{{ . | ljust 100 }}",
			data: "",
			want: strings.Repeat(" ", 100),
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_rjust(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: "{{ . | rjust 4 }}",
			data: "x",
			want: "   x",
		},
		{
			tmpl: "{{ . | rjust 6 }}",
			data: "ъ  ",
			want: "   ъ  ",
		},
		{
			tmpl: "{{ . | rjust 5 }}",
			data: "12345678",
			want: "12345678",
		},
		{
			tmpl: "{{ . | rjust 8 }}",
			data: "🥀🥀🥀",
			want: "     🥀🥀🥀",
		},
		{
			tmpl: "{{ . | rjust 100 }}",
			data: "",
			want: strings.Repeat(" ", 100),
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_replace(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | replace "a" "b" }}`,
			data: "aaaaa",
			want: "bbbbb",
		},
		{
			tmpl: `{{ . | replace "0" "1" "1" "0" }}`,
			data: "0000 0011 1001 1100",
			want: "1111 1100 0110 0011",
		},
		{
			tmpl: `{{ . | replace }}`,
			data: "1cccfbdcd3eec6495a780199a17c3f2d",
			want: "1cccfbdcd3eec6495a780199a17c3f2d",
		},
		{
			tmpl:    `{{ replace }}`,
			wantErr: true,
		},
		{
			tmpl:    `{{ "" | replace "ы" }}`,
			wantErr: true,
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}
