package repository

import (
	"encoding/json"
	"testing"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

func TestParseDequeueReply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		reply   []any
		wantErr bool
	}{
		{name: "items and length", reply: []any{[]any{"a"}, int64(7)}},
		{name: "short reply", reply: []any{[]any{}}, wantErr: true},
		{name: "wrong types", reply: []any{"a", "0"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			items, remaining, err := parseDequeueReply(tc.reply)
			if tc.wantErr != (err != nil) {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && (len(items) != 1 || remaining != 7) {
				t.Errorf("got %d items, %d remaining; want 1, 7", len(items), remaining)
			}
		})
	}
}

func TestDecodePings(t *testing.T) {
	t.Parallel()

	lat, lng := 23.81, 90.41
	good := domain.Ping{MemberID: uuid.New(), GroupID: uuid.New(), LatLong: domain.LatLong{Lat: &lat, Lng: &lng}}
	noLat := good
	noLat.Lat = nil

	encode := func(p domain.Ping) string {
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	got := decodePings([]any{encode(good), encode(noLat), "{not json", int64(42)})
	if len(got) != 1 || got[0].MemberID != good.MemberID || *got[0].Lat != lat {
		t.Fatalf("decodePings() = %+v, want only the valid ping", got)
	}
}
