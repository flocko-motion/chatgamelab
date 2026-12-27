package engine

import "testing"

// Each setting falls back on its own.
func TestTextFallsBackPerSetting(t *testing.T) {
	got := Text{Style: StyleSimple}.Or(Text{Length: LengthShort, Style: StyleLiterary}).Or(NormalText())
	if want := (Text{Length: LengthShort, Style: StyleSimple}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := (Text{}).Or(NormalText()); got != NormalText() {
		t.Errorf("nothing set gives %+v, want normal", got)
	}
}

func TestTextRefusesWhatThereIsNoneOf(t *testing.T) {
	for _, ok := range []Text{{}, NormalText(), {Length: LengthLong}, {Style: StyleLiterary}} {
		if err := ok.Check(); err != nil {
			t.Errorf("%+v is refused: %v", ok, err)
		}
	}
	for _, bad := range []Text{{Length: "huge"}, {Style: "long"}} {
		if bad.Check() == nil {
			t.Errorf("%+v is taken", bad)
		}
	}
}
