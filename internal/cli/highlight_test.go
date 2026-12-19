package cli_test

import (
	"strings"
	"testing"
)

// styleCodes maps each markup name to the escape code of the default theme in
// the spec. Number, bool and null share blue; anchor and alias share cyan.
var styleCodes = []struct{ name, code string }{
	{"key", "\x1b[91m"},
	{"str", "\x1b[33m"},
	{"blue", "\x1b[34m"},
	{"comment", "\x1b[38;5;245m"},
	{"block", "\x1b[38;5;251m"},
	{"cyan", "\x1b[36m"},
	{"tag", "\x1b[35m"},
	{"doc", "\x1b[38;5;240m"},
	{"invalid", "\x1b[30;101m"},
}

// styled turns markup such as "⟦key|foo⟧: ⟦str|bar⟧" into the escape codes
// yeh writes.
func styled(markup string) string {
	pairs := []string{"⟧", reset}
	for _, s := range styleCodes {
		pairs = append(pairs, "⟦"+s.name+"|", s.code)
	}
	return strings.NewReplacer(pairs...).Replace(markup)
}

func TestHighlighting(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "comment-only lines render in full",
			input: "# a: b\nk: v\n",
			want:  "⟦comment|# a: b⟧\n⟦key|k⟧: ⟦str|v⟧\n",
		},
		{
			name:  "blank lines stay in place",
			input: "a: x\n\n\nb: y\n  \nc: z\n",
			want:  "⟦key|a⟧: ⟦str|x⟧\n\n\n⟦key|b⟧: ⟦str|y⟧\n  \n⟦key|c⟧: ⟦str|z⟧\n",
		},
		{
			name:  "trailing comments use the comment style",
			input: "a: x # note\nb: 1 # two\n",
			want:  "⟦key|a⟧: ⟦str|x⟧ ⟦comment|# note⟧\n⟦key|b⟧: ⟦blue|1⟧ ⟦comment|# two⟧\n",
		},
		{
			name:  "colons and spacing in comments and values are untouched",
			input: "#  see:  http://x.io:80  \nimage:   nginx:1.25   # tag:  pinned\n",
			want:  "⟦comment|#  see:  http://x.io:80⟧  \n⟦key|image⟧:   ⟦str|nginx:1.25⟧   ⟦comment|# tag:  pinned⟧\n",
		},
		{
			name:  "a value containing | or > does not affect following lines",
			input: "a:\n  cmd: a | b\n  next: c > d\n  k: v\n",
			want:  "⟦key|a⟧:\n  ⟦key|cmd⟧: ⟦str|a | b⟧\n  ⟦key|next⟧: ⟦str|c > d⟧\n  ⟦key|k⟧: ⟦str|v⟧\n",
		},
		{
			name:  "a line reading EOF is ordinary content",
			input: "- a\n- EOF\nEOF\n- b\n",
			want:  "- ⟦str|a⟧\n- ⟦str|EOF⟧\n⟦str|EOF⟧\n- ⟦str|b⟧\n",
		},
		{
			name:  "numbers in every notation",
			input: "- 42\n- -7\n- 3.14\n- 6.02e+23\n- 0x1F\n- 0o17\n- 0b101\n- .inf\n- -.Inf\n- .nan\n",
			want: "- ⟦blue|42⟧\n- ⟦blue|-7⟧\n- ⟦blue|3.14⟧\n- ⟦blue|6.02e+23⟧\n- ⟦blue|0x1F⟧\n" +
				"- ⟦blue|0o17⟧\n- ⟦blue|0b101⟧\n- ⟦blue|.inf⟧\n- ⟦blue|-.Inf⟧\n- ⟦blue|.nan⟧\n",
		},
		{
			name:  "bools and nulls",
			input: "a: true\nb: False\nc: null\nd: ~\ne: NULL\n",
			want:  "⟦key|a⟧: ⟦blue|true⟧\n⟦key|b⟧: ⟦blue|False⟧\n⟦key|c⟧: ⟦blue|null⟧\n⟦key|d⟧: ⟦blue|~⟧\n⟦key|e⟧: ⟦blue|NULL⟧\n",
		},
		{
			name:  "strings that only look like other things",
			input: "- 127.0.0.1\n- yes\n- \"42\"\n- 'true'\n- 1.2.3\n",
			want:  "- ⟦str|127.0.0.1⟧\n- ⟦str|yes⟧\n- ⟦str|\"42\"⟧\n- ⟦str|'true'⟧\n- ⟦str|1.2.3⟧\n",
		},
		{
			name:  "keys of every kind",
			input: "\"q\": 1\n'p': 2\n3: x\ntrue: y\nb: {c: d, \"e\": f}\n",
			want: "⟦key|\"q\"⟧: ⟦blue|1⟧\n⟦key|'p'⟧: ⟦blue|2⟧\n⟦key|3⟧: ⟦str|x⟧\n⟦key|true⟧: ⟦str|y⟧\n" +
				"⟦key|b⟧: {⟦key|c⟧: ⟦str|d⟧, ⟦key|\"e\"⟧: ⟦str|f⟧}\n",
		},
		{
			name:  "explicit keys without values",
			input: "s: !!set\n  ? a\n  ? \"b\"\n",
			want:  "⟦key|s⟧: ⟦tag|!!set⟧\n  ? ⟦key|a⟧\n  ? ⟦key|\"b\"⟧\n",
		},
		{
			name:  "merge key",
			input: "a:\n  <<: *base\n",
			want:  "⟦key|a⟧:\n  ⟦key|<<⟧: ⟦cyan|*base⟧\n",
		},
		{
			name:  "anchors and aliases",
			input: "base: &base {x: 1}\nlist:\n  - &item y\n  - *item\n&k key: *base\n",
			want: "⟦key|base⟧: ⟦cyan|&base⟧ {⟦key|x⟧: ⟦blue|1⟧}\n⟦key|list⟧:\n  - ⟦cyan|&item⟧ ⟦str|y⟧\n  - ⟦cyan|*item⟧\n" +
				"⟦cyan|&k⟧ ⟦key|key⟧: ⟦cyan|*base⟧\n",
		},
		{
			name:  "tags",
			input: "a: !!str 12\nb: !custom\n  c: d\nd: !<tag:example.com,2000:x> \"e\"\n",
			want:  "⟦key|a⟧: ⟦tag|!!str⟧ ⟦blue|12⟧\n⟦key|b⟧: ⟦tag|!custom⟧\n  ⟦key|c⟧: ⟦str|d⟧\n⟦key|d⟧: ⟦tag|!<tag:example.com,2000:x>⟧ ⟦str|\"e\"⟧\n",
		},
		{
			name:  "literal block scalar content",
			input: "data: |-\n  line one\n\n  line: two | x   \nnext: v\n",
			want:  "⟦key|data⟧: |-\n  ⟦block|line one⟧\n\n  ⟦block|line: two | x⟧   \n⟦key|next⟧: ⟦str|v⟧\n",
		},
		{
			name:  "folded block scalar with a comment on its header",
			input: "f: >+ # c\n  folded\n  text\n- x\n",
			want:  "⟦key|f⟧: >+ ⟦comment|# c⟧\n  ⟦block|folded⟧\n  ⟦block|text⟧\n- ⟦str|x⟧\n",
		},
		{
			name:  "empty block scalar",
			input: "a: |\nb: c\n",
			want:  "⟦key|a⟧: |\n⟦key|b⟧: ⟦str|c⟧\n",
		},
		{
			name:  "document markers and directives",
			input: "%YAML 1.2\n%TAG ! tag:example.com,2000:\n---\na: 1\n...\n--- # note\nb: 2\n--- |\n  text\n",
			want: "⟦doc|%YAML⟧ ⟦doc|1.2⟧\n⟦doc|%TAG⟧ ⟦doc|!⟧ ⟦doc|tag:example.com,2000:⟧\n⟦doc|---⟧\n⟦key|a⟧: ⟦blue|1⟧\n⟦doc|...⟧\n" +
				"⟦doc|---⟧ ⟦comment|# note⟧\n⟦key|b⟧: ⟦blue|2⟧\n⟦doc|---⟧ |\n  ⟦block|text⟧\n",
		},
		{
			name:  "invalid YAML is shown with the invalid part flagged",
			input: "a: \"unterminated\nb: c\n",
			want:  "⟦key|a⟧: ⟦invalid|\"unterminated⟧\n⟦invalid|b: c⟧\n",
		},
		{
			name:  "reserved indicators and tab indentation are invalid",
			input: "a: @x\nb: c\n\td: e\n",
			want:  "⟦key|a⟧: ⟦invalid|@⟧⟦str|x⟧\n⟦key|b⟧: ⟦invalid|c⟧\n\t⟦key|d⟧: ⟦str|e⟧\n",
		},
		{
			name:  "indicators are unstyled",
			input: "s: [a, 1]\nm: {b: ~}\n? k\n: v\n",
			want:  "⟦key|s⟧: [⟦str|a⟧, ⟦blue|1⟧]\n⟦key|m⟧: {⟦key|b⟧: ⟦blue|~⟧}\n? ⟦key|k⟧\n: ⟦str|v⟧\n",
		},
		{
			name:  "multi-line values are styled line by line",
			input: "a: \"multi\n  line\"\nb: plain\n  continued\n",
			want:  "⟦key|a⟧: ⟦str|\"multi⟧\n  ⟦str|line\"⟧\n⟦key|b⟧: ⟦str|plain⟧\n  ⟦str|continued⟧\n",
		},
		{
			name:  "CRLF line endings are kept and stay outside styles",
			input: "a: x\r\n\r\nb: |\r\n  t\r\n# c\r\n",
			want:  "⟦key|a⟧: ⟦str|x⟧\r\n\r\n⟦key|b⟧: |\r\n  ⟦block|t⟧\r\n⟦comment|# c⟧\r\n",
		},
		{
			name:  "lone carriage returns stay outside styles",
			input: "a: \"x\ry\"\n",
			want:  "⟦key|a⟧: ⟦str|\"x⟧\r⟦str|y\"⟧\n",
		},
		{
			name:  "missing final newline stays missing",
			input: "a: x",
			want:  "⟦key|a⟧: ⟦str|x⟧",
		},
		{
			name:  "empty input gives empty output",
			input: "",
			want:  "",
		},
		{
			name:  "managedFields keys",
			input: "f:metadata:\n  f:labels:\n    .: {}\n  k:{\"type\":\"Available\"}:\n    f:status: {}\n",
			want: "⟦key|f:metadata⟧:\n  ⟦key|f:labels⟧:\n    ⟦key|.⟧: {}\n" +
				"  ⟦key|k:{\"type\":\"Available\"}⟧:\n    ⟦key|f:status⟧: {}\n",
		},
		{
			name:  "values with colons are whole strings",
			input: "image: registry.k8s.io/pause:3.9@sha256:7031c1b2\nurl: https://example.com:8443/a?b=c#d\nts: 2024-01-02T03:04:05Z\n",
			want: "⟦key|image⟧: ⟦str|registry.k8s.io/pause:3.9@sha256:7031c1b2⟧\n" +
				"⟦key|url⟧: ⟦str|https://example.com:8443/a?b=c#d⟧\n⟦key|ts⟧: ⟦str|2024-01-02T03:04:05Z⟧\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertOutput(t, run(t, tt.input), styled(tt.want))
		})
	}
}
