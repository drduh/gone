package storage

import (
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestMessageParts tests Message data is split into
// plain-text and valid URL parts.
func TestMessageParts(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []MessageParts
	}{
		{
			name: "no urls",
			data: "hello, world!",
			want: []MessageParts{
				{Text: "hello, world!"},
			},
		},
		{
			name: "one url",
			data: "visit https://example.com now",
			want: []MessageParts{
				{Text: "visit "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: " now"},
			},
		},
		{
			name: "multiple urls",
			data: "a https://1.example.com b http://two.example.com/path c",
			want: []MessageParts{
				{Text: "a "},
				{Text: "https://1.example.com",
					URL: "https://1.example.com", HasURL: true},
				{Text: " b "},
				{Text: "http://two.example.com/path",
					URL: "http://two.example.com/path", HasURL: true},
				{Text: " c"},
			},
		},
		{
			name: "javascript scheme",
			data: "javascript:alert(1)",
			want: []MessageParts{
				{Text: "javascript:alert(1)"},
			},
		},
		{
			name: "data scheme",
			data: "data:text/html,<script>alert(1)</script>",
			want: []MessageParts{
				{Text: "data:text/html,<script>alert(1)</script>"},
			},
		},
		{
			name: "html script tag and url",
			data: "<script>alert(\"xss\")</script> https://example.com",
			want: []MessageParts{
				{Text: "<script>alert(\"xss\")</script> "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
			},
		},
		{
			name: "mailto not linkified",
			data: "contact mailto:user@example.com",
			want: []MessageParts{
				{Text: "contact mailto:user@example.com"},
			},
		},
		{
			name: "ftp not linkified",
			data: "download ftp://example.com/file.txt",
			want: []MessageParts{
				{Text: "download ftp://example.com/file.txt"},
			},
		},
		{
			name: "url at start",
			data: "https://example.com is first",
			want: []MessageParts{
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: " is first"},
			},
		},
		{
			name: "url at end",
			data: "last is https://example.com",
			want: []MessageParts{
				{Text: "last is "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
			},
		},
		{
			name: "invalid url",
			data: "broken https:///example.com link",
			want: []MessageParts{
				{Text: "broken https:///example.com link"},
			},
		},
		{
			name: "parentheses",
			data: "(https://example.com)",
			want: []MessageParts{
				{Text: "("},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: ")"},
			},
		},
		{
			name: "unbalanced parentheses",
			data: "http://example.com)",
			want: []MessageParts{
				{Text: "http://example.com",
					URL: "http://example.com", HasURL: true},
				{Text: ")"},
			},
		},
		{
			name: "trailing period",
			data: "see https://example.com.",
			want: []MessageParts{
				{Text: "see "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: "."},
			},
		},
		{
			name: "trailing comma",
			data: "https://example.com, and more",
			want: []MessageParts{
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: ", and more"},
			},
		},
		{
			name: "trailing punctuation",
			data: "is this it?! https://example.com?!",
			want: []MessageParts{
				{Text: "is this it?! "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: "?!"},
			},
		},
		{
			name: "digit query string",
			data: "https://example.com/?page=2",
			want: []MessageParts{
				{Text: "https://example.com/?page=2",
					URL: "https://example.com/?page=2", HasURL: true},
			},
		},
		{
			name: "path and query",
			data: "https://example.com/foo/bar?x=1&y=2",
			want: []MessageParts{
				{Text: "https://example.com/foo/bar?x=1&y=2",
					URL: "https://example.com/foo/bar?x=1&y=2", HasURL: true},
			},
		},
		{
			name: "only trailing dot",
			data: "http://.",
			want: []MessageParts{
				{Text: "http://."},
			},
		},
		{
			name: "trailing slash",
			data: "https://example.com/path/",
			want: []MessageParts{
				{Text: "https://example.com/path/",
					URL: "https://example.com/path/", HasURL: true},
			},
		},
		{
			name: "separated by comma",
			data: "https://a.example,https://b.example",
			want: []MessageParts{
				{Text: "https://a.example",
					URL: "https://a.example", HasURL: true},
				{Text: ","},
				{Text: "https://b.example",
					URL: "https://b.example", HasURL: true},
			},
		},
		{
			name: "two urls with no separator",
			data: "https://a.examplehttps://b.example",
			want: []MessageParts{
				{Text: "https://a.example",
					URL: "https://a.example", HasURL: true},
				{Text: "https://b.example",
					URL: "https://b.example", HasURL: true},
			},
		},
		{
			name: "non-ascii text",
			data: "café https://example.com 日本語", //nolint:gosmopolitan
			want: []MessageParts{
				{Text: "café "},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: " 日本語"}, //nolint:gosmopolitan
			},
		},
		{
			name: "period lookalike",
			data: "https://example.com．",
			want: []MessageParts{
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: "．"},
			},
		},
		{
			name: "uppercase scheme",
			data: "HTTPS://example.com", // allowed per rfc3986
			want: []MessageParts{
				{Text: "HTTPS://example.com",
					URL: "HTTPS://example.com", HasURL: true},
			},
		},
		{
			name: "mixed case scheme and hostname",
			data: "visit htTp://exAmple.Com/Some/Path?Key=Value",
			want: []MessageParts{
				{Text: "visit "},
				{
					Text:   "htTp://exAmple.Com/Some/Path?Key=Value",
					URL:    "htTp://exAmple.Com/Some/Path?Key=Value",
					HasURL: true,
				},
			},
		},
		{
			name: "with port number",
			data: "https://example.com:8080/path",
			want: []MessageParts{
				{Text: "https://example.com:8080/path",
					URL: "https://example.com:8080/path", HasURL: true},
			},
		},
		{
			name: "ipv4 host",
			data: "http://203.0.113.1/admin",
			want: []MessageParts{
				{Text: "http://203.0.113.1/admin",
					URL: "http://203.0.113.1/admin", HasURL: true},
			},
		},
		{
			name: "ipv6 host",
			data: "http://[::1]:8080/",
			want: []MessageParts{
				{Text: "http://[::1]:8080/",
					URL: "http://[::1]:8080/", HasURL: true},
			},
		},
		{
			name: "markdown syntax",
			data: "[click here](https://example.com)",
			want: []MessageParts{
				{Text: "[click here]("},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: ")"},
			},
		},
		{
			name: "angle brackets",
			data: "<https://example.com>",
			want: []MessageParts{
				{Text: "<"},
				{Text: "https://example.com",
					URL: "https://example.com", HasURL: true},
				{Text: ">"},
			},
		},
		{
			name: "url with balanced parentheses",
			data: "https://en.wiki.example/wiki/Go_(programming_language)",
			want: []MessageParts{
				{Text: "https://en.wiki.example/wiki/Go_(programming_language)",
					URL:    "https://en.wiki.example/wiki/Go_(programming_language)",
					HasURL: true},
			},
		},
		{
			name: "wrapped url with parentheses wrapped",
			data: "(see https://en.wiki.example/wiki/Go_(programming_language))",
			want: []MessageParts{
				{Text: "(see "},
				{Text: "https://en.wiki.example/wiki/Go_(programming_language)",
					URL:    "https://en.wiki.example/wiki/Go_(programming_language)",
					HasURL: true},
				{Text: ")"},
			},
		},
		{
			name: "only cutset chars",
			data: "http://...,;:!?",
			want: []MessageParts{
				{Text: "http://...,;:!?"},
			},
		},
		{
			name: "empty string",
			data: "",
			want: []MessageParts{
				{Text: ""},
			},
		},
		{
			name: "unicode hostname separator",
			data: "visit https://example。com/docs",
			want: []MessageParts{
				{Text: "visit "},
				{
					Text: "https://example",
					URL:  "https://example", HasURL: true,
				},
				{Text: "。com/docs"},
			},
		},
		{
			name: "backslash in url",
			data: "visit https://example.com\\docs\\getting-started",
			want: []MessageParts{
				{Text: "visit "},
				{
					Text: "https://example.com",
					URL:  "https://example.com", HasURL: true,
				},
				{Text: "\\docs\\getting-started"},
			},
		},
		{
			name: "numeric hostname",
			data: "http://2130706433/admin",
			want: []MessageParts{
				{
					Text: "http://2130706433/admin",
					URL:  "http://2130706433/admin", HasURL: true,
				},
			},
		},
		{
			name: "out of range port",
			data: "broken https://example.com:99999/path link",
			want: []MessageParts{
				{Text: "broken https://example.com:99999/path link"},
			},
		},
		{
			name: "invalid port",
			data: "broken http://example.com:0/ link",
			want: []MessageParts{
				{Text: "broken http://example.com:0/ link"},
			},
		},
		{
			name: "empty string",
			data: "https://www.café.example/./path/../path2/",
			want: []MessageParts{
				{Text: "https://www.caf",
					URL:    "https://www.caf",
					HasURL: true},
				{Text: "é.example/./path/../path2/",
					HasURL: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := Message{Data: tt.data}
			got := msg.GetParts()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s failed:\ngot  %+v\nwant %+v",
					tt.name, got, tt.want)
			}
		})
	}
}

// FuzzMessageParts checks message parts rejoin to the text, links
// are http or https with a host, and plain links are whole.
func FuzzMessageParts(f *testing.F) {
	for _, s := range []string{
		"https://a.examplehttps://b.example",
		"http://a.example,HTTPS://b.example;ftp://c",
		"http://https://a.example", "https://a.example/https://b.example/",
		"(https://a.example)", "[https://a.example]", "{https://a.example}",
		"<https://a.example>", `"https://a.example"`, "'https://a.example'",
		"(see https://a.example/Go_(lang))", "[x](https://a.example/(y)))",
		"see https://a.example.", "https://a.example?!",
		"https://a.example),;:'",
		"http://a.example:0/", "http://a.example:65536/",
		"http://a.example:65535", "http://a.example:1",
		"http://a.example:/", "http://a.example:080 x",
		"http://[::1]:8080/", "http://[::1]", "http://[fe80::1%25en0]/",
		"http://[::1", "http://[]/", "https://[2001:db8::1]:0/",
		"http://[::ffff:127.0.0.1]", "http://[v1.fe80::]/",
		"http://user@@a.example", "http://a.example:abc",
		"http://a..example", "http://com.",
		"https://a.example/%20%zz", "https://a.example/%", "https://%61.example",
		"http://%41:%42@a.example/%2F", "HTTPS://A.EXAMPLE", "hTtP://a.example/X",
		"HTTP://", "https://", "http://.", "http://...,;:!?",
		"https:///a.example", "https://u:p@a.example/", "https://a.example#x#y",
		"https://javascript:alert(1)@a.example", "javascript://a.example/%0a1",
		"jAvAsCrIpT:https://a.example", "data:https://a.example",
		"data:text/html,<b>x</b>", "https://www.café.example/./x/../y/",
		"visit https://example。com/docs", "https://a.example．",
		"https://a.example\\docs", "http://2130706433/x",
		"https://a.example\u3000x",
		"0", "-5", "2.5", "999", "", "   ", strings.Repeat("W", 300),
		"Ünïcödé café naïve", "🙂🔥👨‍👩‍👧", "<b>bold</b><script>x()</script>",
		"'; DROP TABLE x; --", "%s %d %n %Y %%", "../../etc/passwd",
		"\u202eevil", "a\tb", "198.51.100.1", "::1", "#route/x", "\\",
		"a\u200bb\u200cc\ufeffd", "مرحبا بالعالم", "\u0000nul",
		"javascript:alert(1)", "http://127.0.0.1/" + strings.Repeat("p/", 300),
		"&amp;&lt;&#0;", `{{.}}{{printf "%s" .}}`, "${7*7}",
		"\x00", "\xff\xfe", "a\r\r\nb", "\v\f", "\u00a0", "\u0085",
		"ſ", "\u212a", "İ", "a==b", "=", ";;;", `"""`, "(((",
	} {
		f.Add(s)
	}

	plain := regexp.MustCompile(`([hH][tT][tT][pP][sS]?://` +
		`(?i:[a-z0-9]+(?:[.-][a-z0-9]+)*)(?::(\d+))?(?i:(?:/[a-z0-9]*)*))` +
		`(?i:[^a-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]|$)`)
	validPort := func(p string) bool {
		n, err := strconv.ParseUint(p, 10, 16)
		return p == "" || err == nil && n > 0
	}

	f.Fuzz(func(t *testing.T, data string) {
		var joined strings.Builder
		links := make(map[int]string)
		for _, p := range (Message{Data: data}).GetParts() {
			if p.HasURL {
				links[joined.Len()] = p.URL
				noFragment, _, _ := strings.Cut(p.URL, "#")
				u, err := url.Parse(noFragment)
				scheme, _, _ := strings.Cut(strings.ToLower(p.URL), "://")
				if p.Text != p.URL || err != nil ||
					scheme != "http" && scheme != "https" ||
					u.Hostname() == "" || !validPort(u.Port()) {
					t.Fatalf("%q: link %q shown as %q",
						data, p.URL, p.Text)
				}
			}
			joined.WriteString(p.Text)
		}

		if joined.String() != data {
			t.Fatalf("%q: parts join to %q", data, joined.String())
		}

		for _, m := range plain.FindAllStringSubmatchIndex(data, -1) {
			link := data[m[2]:m[3]]
			if m[4] >= 0 && !validPort(data[m[4]:m[5]]) {
				continue
			}

			if links[m[2]] != link {
				t.Fatalf("%q: %q not a link, got %q",
					data, link, links[m[2]])
			}
		}
	})
}
