package yamlx_test

import (
	"strings"
	"testing"

	"upi-forge/internal/yamlx"
)

// Seq는 매핑들의 블록 시퀀스를 항목별 Mapper로 돌려주고, 사용한 키를
// 기록합니다.
func TestSeqDecodesListOfMaps(t *testing.T) {
	node, err := yamlx.Parse([]byte(`
items:
  - name: "a"
    n: 1
  - name: "b"
    n: 2
`))
	if err != nil {
		t.Fatalf("Parse 오류: %v", err)
	}
	m := yamlx.NewMapper(node)
	type row struct {
		name string
		n    int
	}
	var got []row
	for _, im := range m.Seq("items") {
		var r row
		im.String("name", &r.name)
		im.Int("n", &r.n)
		got = append(got, r)
	}
	if err := m.Finish(); err != nil {
		t.Fatalf("Finish 오류: %v", err)
	}
	want := []row{{"a", 1}, {"b", 2}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Seq 디코드: got %+v want %+v", got, want)
	}
}

// 시퀀스 항목(맵) 안의 오타 키도 Finish에서 미지원 키로 잡아야 합니다.
func TestSeqFlagsUnknownKeyInItem(t *testing.T) {
	node, err := yamlx.Parse([]byte("items:\n  - name: \"a\"\n    bogus: 1\n"))
	if err != nil {
		t.Fatalf("Parse 오류: %v", err)
	}
	m := yamlx.NewMapper(node)
	for _, im := range m.Seq("items") {
		var name string
		im.String("name", &name)
	}
	err = m.Finish()
	if err == nil || !strings.Contains(err.Error(), "알 수 없는 설정 키") {
		t.Errorf("항목의 오타 키를 잡아야 합니다: %v", err)
	}
	if !strings.Contains(err.Error(), "items[0].bogus") {
		t.Errorf("오류에 항목 경로가 있어야 합니다: %v", err)
	}
}

// 시퀀스가 아니면(매핑 등) 오류로 알려야 합니다.
func TestSeqRejectsNonSequence(t *testing.T) {
	node, err := yamlx.Parse([]byte("items:\n  name: \"a\"\n"))
	if err != nil {
		t.Fatalf("Parse 오류: %v", err)
	}
	m := yamlx.NewMapper(node)
	m.Seq("items")
	if err := m.Finish(); err == nil || !strings.Contains(err.Error(), "목록이어야") {
		t.Errorf("매핑을 목록으로 요구하면 오류여야 합니다: %v", err)
	}
}

// 키가 없거나 "key:"만 있으면 빈 목록이고 오류가 아니어야 합니다.
func TestSeqEmpty(t *testing.T) {
	for _, src := range []string{"other: 1\n", "items:\n"} {
		node, err := yamlx.Parse([]byte(src))
		if err != nil {
			t.Fatalf("Parse 오류(%q): %v", src, err)
		}
		m := yamlx.NewMapper(node)
		if got := m.Seq("items"); len(got) != 0 {
			t.Errorf("%q: 빈 목록이어야 합니다: %v", src, got)
		}
		m.String("other", new(string))
		if err := m.Finish(); err != nil {
			t.Errorf("%q: 오류가 없어야 합니다: %v", src, err)
		}
	}
}
