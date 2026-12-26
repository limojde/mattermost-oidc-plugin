package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testInviteID = "abcdefghijkmnopqrstuwxyz13"

// inviteLogin runs a web login that started on a team invite link.
func (e *loginEnv) inviteLogin(inviteID string) *httptest.ResponseRecorder {
	connect := e.get("/oauth2/connect?invite_id=" + inviteID)
	require.Equal(e.t, http.StatusFound, connect.Code)
	cb := httptest.NewRequest(http.MethodGet, e.authorize(connect.Header().Get("Location")), nil)
	for _, c := range connect.Result().Cookies() {
		cb.AddCookie(c)
	}
	return e.do(cb)
}

func TestInviteLogin(t *testing.T) {
	for name, tc := range map[string]struct {
		inviteID string
		team     model.Team
		roles    string
		joinErr  *model.AppError
		joins    int
	}{
		"joins the invited team":           {inviteID: testInviteID, team: model.Team{InviteId: testInviteID}, joins: 1},
		"a failed join keeps the login":    {inviteID: testInviteID, team: model.Team{InviteId: testInviteID}, joinErr: &model.AppError{}, joins: 1},
		"unknown invite":                   {inviteID: "zzzzzzzzzzzzzzzzzzzzzzzzzz", team: model.Team{InviteId: testInviteID}},
		"malformed invite":                 {inviteID: "not-an-id", team: model.Team{InviteId: "not-an-id"}},
		"deleted team":                     {inviteID: testInviteID, team: model.Team{InviteId: testInviteID, DeleteAt: 1}},
		"group-managed team":               {inviteID: testInviteID, team: model.Team{InviteId: testInviteID, GroupConstrained: model.NewPointer(true)}},
		"guests cannot use an invite link": {inviteID: testInviteID, team: model.Team{InviteId: testInviteID}, roles: model.SystemGuestRoleId},
	} {
		t.Run(name, func(t *testing.T) {
			e := newLoginEnv(t, testSite)
			e.user.Roles = tc.roles
			tc.team.Id = "invited-team"
			e.api.On("GetTeams").Return([]*model.Team{{Id: "other-team", InviteId: "yyyyyyyyyyyyyyyyyyyyyyyyyy"}, &tc.team}, nil)
			e.api.On("CreateTeamMember", mock.Anything, mock.Anything).Return(&model.TeamMember{}, tc.joinErr)

			rec := e.inviteLogin(tc.inviteID)

			require.Equal(t, http.StatusFound, rec.Code)
			require.Equal(t, 1, e.sessionCount())
			e.api.AssertNumberOfCalls(t, "CreateTeamMember", tc.joins)
			if tc.joins > 0 {
				e.api.AssertCalled(t, "CreateTeamMember", "invited-team", testUserID)
			}
		})
	}
}

func TestLoginWithoutInviteJoinsNothing(t *testing.T) {
	e := newLoginEnv(t, testSite)
	require.Equal(t, http.StatusFound, e.webLogin().Code)
	e.api.AssertNotCalled(t, "GetTeams")
}
