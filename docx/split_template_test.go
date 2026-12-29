package docx

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestPlaceholderAcrossProofingMarks(t *testing.T) {
	dec := xml.NewDecoder(strings.NewReader(`<w:p xmlns:w="urn:word">
		<w:r><w:t>Hello {{</w:t></w:r>
		<w:proofErr w:type="spellStart"/>
		<w:r><w:t>Name</w:t></w:r>
		<w:proofErr w:type="spellEnd"/>
		<w:r><w:rPr><w:b/></w:rPr><w:t>}}!</w:t></w:r>
	</w:p>`))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	p := new(ParagraphItem)
	if err := p.decode(dec); err != nil {
		t.Fatal(err)
	}
	if err := renderDocItem(p, map[string]string{"Name": "Jane"}); err != nil {
		t.Fatal(err)
	}
	if got := p.PlainText(); got != "Hello Jane!" {
		t.Fatalf("got %q", got)
	}
	last := p.Items[len(p.Items)-1].(*RecordItem)
	if last.Text != "!" || last.Params.Bold == nil {
		t.Error("suffix lost its original formatting")
	}
}

func TestSplitPlaceholderBoundaries(t *testing.T) {
	for _, tc := range []struct {
		parts []string
		want  []string
	}{
		{[]string{"{", "{Name}} and {{Na", "me}}."}, []string{"Jane", " and Jane", "."}},
		{[]string{"{{Name}}", " unchanged"}, []string{"Jane", " unchanged"}},
		{[]string{"{{unfinished", " text"}, []string{"{{unfinished", " text"}},
	} {
		p := new(ParagraphItem)
		for _, part := range tc.parts {
			p.Items = append(p.Items, &RecordItem{Text: part})
		}
		if err := renderDocItem(p, map[string]string{"Name": "Jane"}); err != nil {
			t.Fatal(err)
		}
		for i, want := range tc.want {
			if got := p.Items[i].PlainText(); got != want {
				t.Errorf("parts %q, run %d: got %q, want %q", tc.parts, i, got, want)
			}
		}
	}
}
