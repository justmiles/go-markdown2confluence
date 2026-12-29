package lib

import (
	"encoding/xml"
	"testing"
)

func TestCodeBlocksPreserveCDATAEndMarkers(t *testing.T) {
	const code = "<![CDATA[]]> and ]]>"
	for _, tt := range []struct{ name, markdown, want string }{
		{"fenced", "```xml\n" + code + "\n```\n", " " + code + "\n "},
		{"indented", "    " + code + "\n", code + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := renderContent("example.md", tt.markdown, false)
			if err != nil {
				t.Fatal(err)
			}
			var macro struct {
				Body string `xml:"plain-text-body"`
			}
			if err := xml.Unmarshal([]byte(got), &macro); err != nil {
				t.Fatal(err)
			}
			if macro.Body != tt.want {
				t.Errorf("decoded code = %q, want %q", macro.Body, tt.want)
			}
		})
	}
}
