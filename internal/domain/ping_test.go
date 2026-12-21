package domain

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestPing_Validate(t *testing.T) {
	t.Parallel()

	f := func(v float64) *float64 { return &v }
	tests := []struct {
		name    string
		edit    func(p *Ping)
		wantErr bool
	}{
		{name: "valid", edit: func(*Ping) {}},
		{name: "range edges", edit: func(p *Ping) { p.Lat, p.Lng = f(-90), f(180) }},
		{name: "no member", edit: func(p *Ping) { p.MemberID = uuid.Nil }, wantErr: true},
		{name: "no lat", edit: func(p *Ping) { p.Lat = nil }, wantErr: true},
		{name: "lat out of range", edit: func(p *Ping) { p.Lat = f(90.1) }, wantErr: true},
		{name: "lng out of range", edit: func(p *Ping) { p.Lng = f(-180.1) }, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			p := Ping{MemberID: uuid.New(), GroupID: uuid.New(), LatLong: LatLong{Lat: f(23.8), Lng: f(90.4)}}
			tc.edit(&p)
			err := p.Validate()
			if tc.wantErr != errors.Is(err, ErrValidation) {
				t.Fatalf("Validate() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
