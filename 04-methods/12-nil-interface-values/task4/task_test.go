package task4

import "testing"

func TestEncode(t *testing.T) {
	if got := (JSONEncoder{}).Encode("hi"); got != `{"value": "hi"}` {
		t.Errorf("Encode = %q", got)
	}
}

func TestOrDefault(t *testing.T) {
	def := JSONEncoder{}
	if got := OrDefault(nil, def); got != Encoder(def) {
		t.Error("OrDefault(nil, def) != def")
	}
	other := JSONEncoder{}
	if got := OrDefault(other, def); got != Encoder(other) {
		t.Error("OrDefault(e, def) != e")
	}
}

func TestEncodeSafe(t *testing.T) {
	if got := EncodeSafe(JSONEncoder{}, "x"); got != `{"value": "x"}` {
		t.Errorf("EncodeSafe = %q", got)
	}
	if got := EncodeSafe(nil, "x"); got != "<nil>" {
		t.Errorf("EncodeSafe(nil) = %q", got)
	}
}

func TestFirstNonNil(t *testing.T) {
	if got := FirstNonNil(nil, nil, JSONEncoder{}); got != Encoder(JSONEncoder{}) {
		t.Error("FirstNonNil не нашёл энкодер")
	}
	if got := FirstNonNil(nil, nil); got != nil {
		t.Error("FirstNonNil(все nil) != nil")
	}
	if got := FirstNonNil(); got != nil {
		t.Error("FirstNonNil() != nil")
	}
}
