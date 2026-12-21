package server

import (
	"fmt"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
)

func validateUpdateGroup(g domain.Group, groupID uuid.UUID) error {
	if g.ID != groupID {
		return forbidden("group id mismatch")
	}
	if len(g.Metadata) == 0 {
		return invalidf("metadata: cannot be blank")
	}
	return nil
}

func validateGroupInfo(gi *domain.GroupInfo, groupID uuid.UUID) error {
	if gi.ID != groupID {
		return forbidden("group id mismatch")
	}
	return validateLimit(&gi.Pagination.Limit)
}

func validateGroupPings(gp *domain.GroupPings, groupID uuid.UUID) error {
	if gp.ID != groupID {
		return forbidden("group id mismatch")
	}
	return validatePingPage(&gp.Pagination)
}

func validateCreateMember(m domain.Member, groupID uuid.UUID) error {
	if m.GroupID != groupID {
		return forbidden("group id mismatch")
	}
	return nil
}

func validateUpdateMember(m domain.Member, groupID, memberID uuid.UUID) error {
	if err := matchMember(m, groupID, memberID); err != nil {
		return err
	}
	if len(m.Metadata) == 0 {
		return invalidf("metadata: cannot be blank")
	}
	return nil
}

func validateMemberPings(mp *domain.MemberPings, groupID, memberID uuid.UUID) error {
	if err := matchMember(mp.Member, groupID, memberID); err != nil {
		return err
	}
	return validatePingPage(&mp.Pagination)
}

func matchMember(m domain.Member, groupID, memberID uuid.UUID) error {
	if m.GroupID != groupID {
		return forbidden("group id mismatch")
	}
	if m.ID != memberID {
		return forbidden("member id mismatch")
	}
	return nil
}

func validatePingPage(p *domain.PingPagination) error {
	if err := validateLimit(&p.Limit); err != nil {
		return err
	}
	switch {
	case p.Start.IsZero():
		return invalidf("start: cannot be blank")
	case p.End.IsZero():
		return invalidf("end: cannot be blank")
	case p.Start.After(p.End):
		return invalidf("start time must be less than end time")
	}
	return nil
}

func validateLimit(limit *int) error {
	if *limit == 0 {
		*limit = defaultPageSize
	}
	if *limit < 1 || *limit > maxPageSize {
		return invalidf("limit: must be between 1 and %d", maxPageSize)
	}
	return nil
}

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", domain.ErrValidation, fmt.Sprintf(format, args...))
}

func forbidden(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrForbidden, msg)
}
