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

func TestStrings_contains(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | contains "bcd" }}`,
			data: "abcdef",
			want: "true",
		},
		{
			tmpl: `{{ . | contains "." }}`,
			data: "50525214b2b1ab6268300ee363b87cab",
			want: "false",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_startswith(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | startswith "https" }}`,
			data: "https://example.com",
			want: "true",
		},
		{
			tmpl: `{{ . | startswith "." }}`,
			data: "d48db8afb899a3ee1cd263a57d3e0643",
			want: "false",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_endswith(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | endswith ".php" }}`,
			data: "https://example.com/index.php",
			want: "true",
		},
		{
			tmpl: `{{ . | endswith "." }}`,
			data: "66443fd7d8caf0f48ab506deadf14b42",
			want: "false",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_trimprefix(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | trimprefix "my-" }}`,
			data: "my-value",
			want: "value",
		},
		{
			tmpl: `{{ . | trimprefix "." }}`,
			data: "b89c031e5aa24ab4da7a14aa66373fef",
			want: "b89c031e5aa24ab4da7a14aa66373fef",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_trimsuffix(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | trimsuffix ".dev" }}`,
			data: "Containerfile.dev",
			want: "Containerfile",
		},
		{
			tmpl: `{{ . | trimsuffix "." }}`,
			data: "196040e001d2195f9203a0f1795042e2",
			want: "196040e001d2195f9203a0f1795042e2",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_index(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | index "--" }}`,
			data: "aaa--bbbbbbb--",
			want: "3",
		},
		{
			tmpl: `{{ . | index "." }}`,
			data: "5a9adcc573e852a8d78ef7241f34570b",
			want: "-1",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}

func TestStrings_rindex(t *testing.T) {
	tests := []*testCase{
		{
			tmpl: `{{ . | rindex "x" }}`,
			data: "x_____x__x_",
			want: "9",
		},
		{
			tmpl: `{{ . | rindex "." }}`,
			data: "94391183d8908e55f75d6bb410a83c07",
			want: "-1",
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("#%d", i+1), func(t *testing.T) {
			assert(t, tt)
		})
	}
}
