package server

func (s *Server) routes() {
	s.echo.POST("/new/group", s.createGroup)
	s.echo.POST("/new/ping", s.registerPing)

	g := s.echo.Group("/group/:" + pathGroupID)
	g.POST("", s.groupInfo)
	g.PATCH("", s.updateGroup)
	g.DELETE("", s.deleteGroup)
	g.POST("/member", s.addMember)
	g.POST("/history", s.groupPings)

	m := g.Group("/member/:" + pathMemberID)
	m.GET("", s.member)
	m.PATCH("", s.updateMember)
	m.DELETE("", s.deleteMember)
	m.POST("/history", s.memberPings)
	m.GET("/track", s.trackMember)
	m.POST("/track/token", s.issueTrackToken)
}
