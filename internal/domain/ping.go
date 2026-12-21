package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type LatLong struct {
	Lat *float64 `json:"lat"`
	Lng *float64 `json:"lng"`
}

type Ping struct {
	MemberID   uuid.UUID `json:"member_id"`
	GroupID    uuid.UUID `json:"group_id"`
	ReceivedAt time.Time `json:"received_at"`
	LatLong
}

func (p Ping) Validate() error {
	switch {
	case p.GroupID == uuid.Nil || p.MemberID == uuid.Nil:
		return fmt.Errorf("%w: group_id and member_id are required", ErrValidation)
	case p.Lat == nil:
		return fmt.Errorf("%w: lat is required", ErrValidation)
	case p.Lng == nil:
		return fmt.Errorf("%w: lng is required", ErrValidation)
	case *p.Lat < -90 || *p.Lat > 90:
		return fmt.Errorf("%w: lat must be between -90 and 90", ErrValidation)
	case *p.Lng < -180 || *p.Lng > 180:
		return fmt.Errorf("%w: lng must be between -180 and 180", ErrValidation)
	}
	return nil
}
