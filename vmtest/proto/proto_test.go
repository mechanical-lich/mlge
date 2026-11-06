package proto

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHelloRoundTrip(t *testing.T) {
	b, err := json.Marshal(Request{Op: OpHello})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"op":"hello"}` {
		t.Errorf("request = %s", b)
	}
	rep := Reply{OK: true, Proto: Version, Mlge: "v1.15.0", Screen: &Screen{W: 1152, H: 800}}
	b, _ = json.Marshal(rep)
	var got Reply
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || got.Proto != Version || got.Mlge != "v1.15.0" || got.Screen == nil || *got.Screen != (Screen{1152, 800}) {
		t.Errorf("round trip = %+v", got)
	}
}

func TestOldRepliesUnchanged(t *testing.T) {
	// Replies to the pre-hello ops must stay byte-identical so old guests and
	// hosts interoperate.
	b, _ := json.Marshal(Reply{OK: true, X: 1, Y: 2, W: 3, H: 4})
	if string(b) != `{"ok":true,"x":1,"y":2,"w":3,"h":4}` {
		t.Errorf("target reply = %s", b)
	}
}

func TestCheckVersion(t *testing.T) {
	if err := CheckVersion(Version, "v1"); err != nil {
		t.Error(err)
	}
	if err := CheckVersion(0, ""); err != nil {
		t.Errorf("a guest without hello is accepted: %v", err)
	}
	err := CheckVersion(Version+1, "v9.0.0")
	if err == nil {
		t.Fatal("newer guest accepted")
	}
	for _, want := range []string{"protocol 2", "mlge v9.0.0", "host speaks 1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}
