package server

import "time"

const (
	pathGroupID      = "group_id"
	pathMemberID     = "member_id"
	queryTrackToken  = "token"
	routeTrackMember = "/group/:" + pathGroupID + "/member/:" + pathMemberID + "/track"
)

const (
	defaultPageSize = 10
	maxPageSize     = 1000
)

const (
	trackTokenTTL = 60 * time.Second
	retryAfter    = 10 * time.Second // sent with 503 when the ping queue is full
)

// track clients send no messages, so anything larger is abuse
const trackMaxPayloadBytes = 1024
