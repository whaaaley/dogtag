package names

import "testing"

const longName = "src/records/read_hot_edge_unix_test.go"

func TestCutAsksForMemoryOnce(t *testing.T) {
	l := Standard()
	if got := testing.AllocsPerRun(100, func() { l.cut(longName) }); got > 1 {
		t.Errorf("one name asks for memory %v times", got)
	}
}

func BenchmarkRead(b *testing.B) {
	l := Standard()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := l.Read(longName); err != nil {
			b.Fatal(err)
		}
	}
}
