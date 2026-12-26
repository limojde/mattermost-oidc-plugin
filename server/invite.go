package main

import (
	"github.com/mattermost/mattermost/server/public/model"
)

// joinInvitedTeam adds the user to the team whose invite link started the login, like core's own signup does.
// It refuses what core refuses for invite links: guests and group-managed teams.
// It never fails the login: an authenticated user gets in even when the invite is no longer valid.
func (p *Plugin) joinInvitedTeam(user *model.User, inviteID string) {
	if user.IsGuest() {
		p.API.LogWarn("Ignoring team invite: guests cannot join through an invite link", "user_id", user.Id)
		return
	}

	// The plugin API cannot look a team up by its InviteId.
	teams, appErr := p.API.GetTeams()
	if appErr != nil {
		p.API.LogError("Failed to list teams for a team invite", "user_id", user.Id, "error", appErr.Error())
		return
	}

	for _, team := range teams {
		if team.InviteId != inviteID || team.DeleteAt > 0 {
			continue
		}
		if team.IsGroupConstrained() {
			p.API.LogWarn("Ignoring team invite: the team's members are managed by groups", "user_id", user.Id, "team_id", team.Id)
			return
		}
		// Succeeds for an existing member too.
		if _, appErr := p.API.CreateTeamMember(team.Id, user.Id); appErr != nil {
			p.API.LogWarn("Failed to add user to the team of an invite link", "user_id", user.Id, "team_id", team.Id, "error", appErr.Error())
		}
		return
	}
	p.API.LogWarn("Ignoring team invite: no team has this invite ID", "user_id", user.Id)
}
