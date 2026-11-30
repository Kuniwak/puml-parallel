package value

import "testing"

func TestFromWireReadsANumberWithAPointOrAnExponentAsAFloat(t *testing.T) {
	cases := map[string]*Value{
		`1`: Int(1), `1.0`: Float(1), `1e0`: Float(1), `-0`: Int(0), `-0.0`: Float(0), `true`: Bool(true), `null`: Null, `"a"`: String("a"),
	}
	for text, want := range cases {
		got, err := FromWire([]byte(text))
		if err != nil || !Equal(got, want) {
			t.Errorf("FromWire(%s) = %v, %v; want %v", text, got, err, want)
		}
	}
}
