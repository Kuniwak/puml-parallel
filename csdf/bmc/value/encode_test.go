package value

import "testing"

func TestFromEncodedReadsAValueAsWriteJSONWritesIt(t *testing.T) {
	cases := []struct {
		name string
		text string
		want *Value
	}{
		{"an integer", `1`, Int(1)},
		{"a float", `1.0`, float(1)},
		{"an integer beyond a machine word", `123456789012345678901234567890`, BigInt(bigText(t, "123456789012345678901234567890"))},
		{"true", `true`, Bool(true)},
		{"null", `null`, Null},
		{"a string", `"a"`, str("a")},
		{"an array, as a tuple", `[1, "a"]`, Tuple(Int(1), str("a"))},
		{"an object, as a map of strings", `{"b": 1, "a": [true]}`, Map(e("a", Tuple(Bool(true))), e("b", Int(1)))},
		{"a rec", `{"at": "s", "fields": {"n": 1}}`, Rec("s", Map(e("n", Int(1))))},
		{"a value left out", `{"left_out": true}`, LeftOut},
		{"an object like a value left out", `{"left_out": false}`, Map(e("left_out", Bool(false)))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := FromEncoded([]byte(c.text))
			if err != nil || !Equal(got, c.want) {
				t.Errorf("FromEncoded(%s) = %v, %v; want %v", c.text, got, err, c.want)
			}
		})
	}
}

func TestFromEncodedRefusesWhatIsNoJSONValue(t *testing.T) {
	for _, text := range []string{``, `[1,`, `1 2`, `{"at": "s", "fields": 1}`} {
		t.Run(text, func(t *testing.T) {
			if got, err := FromEncoded([]byte(text)); err == nil {
				t.Errorf("FromEncoded(%s) = %v; want an error", text, got)
			}
		})
	}
}

func TestDecodeInReadsAValueAsTheMemberWithTheSameEncoding(t *testing.T) {
	cases := []struct {
		name   string
		values []*Value
		text   string
		want   *Value
	}{
		{"a set, given as an array", []*Value{Set(Int(1), Int(2))}, `[1, 2]`, Set(Int(1), Int(2))},
		{"an array no member encodes", []*Value{Set(Int(1))}, `[1, 2]`, Tuple(Int(1), Int(2))},
		{"a float among integers", []*Value{Int(1)}, `1.0`, float(1)},
		{"no members listed", nil, `[1]`, Tuple(Int(1))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			data := []byte(c.text)

			// Execute
			got, err := DecodeIn(c.values, data)

			// Assert
			if err != nil || !Equal(got, c.want) || got.Kind() != c.want.Kind() {
				t.Errorf("DecodeIn(%s) = %v, %v; want %v", c.text, got, err, c.want)
			}
		})
	}
}
