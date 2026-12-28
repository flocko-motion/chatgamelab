// package: core / gates
// type:    logic
// job:     turns the grant table into the queries' parameters, one line per grant
// limits:  the grants themselves (-> internal/rules); the SQL (-> db/queries)
package core

// The gates: which grants of the table (core/internal/rules) open which
// fragment of a query (go/db/queries/v2_*.sql). Each parameter is one line of
// the table; a maintainer checks table, gates and SQL against each other here.
// gates_test.go fails when the table grants a relation no gate opens.

import (
	"context"

	"cgl/core/internal/rules"
	"cgl/core/internal/store"
	"cgl/db"

	"github.com/google/uuid"
)

// listGameCardsGates opens V2GameCards for a list: the rows by {List, GameCard}.
func listGameCardsGates(ctx context.Context) db.V2GameCardsParams {
	p := gameCardGates(ctx)
	p.CardPublic = granted(ctx, rules.List, rules.GameCard, rules.Public)
	p.CardOwn = granted(ctx, rules.List, rules.GameCard, rules.Own)
	p.CardPublicElsewhere = granted(ctx, rules.List, rules.GameCard, rules.PublicElsewhere)
	p.CardOwnOfWorkshop = granted(ctx, rules.List, rules.GameCard, rules.OwnOfCurrentWorkshop)
	p.CardWorkshop = granted(ctx, rules.List, rules.GameCard, rules.OfCurrentWorkshop)
	p.CardOrganisation = granted(ctx, rules.List, rules.GameCard, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.GameCard, rules.Everywhere)
	return p
}

// readGameCardGates opens V2GameCards for one game: the row by {Read, GameCard}.
func readGameCardGates(ctx context.Context, id uuid.UUID) db.V2GameCardsParams {
	p := gameCardGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardPublic = granted(ctx, rules.Read, rules.GameCard, rules.Public)
	p.CardOwn = granted(ctx, rules.Read, rules.GameCard, rules.Own)
	p.CardWorkshop = granted(ctx, rules.Read, rules.GameCard, rules.OfCurrentWorkshop)
	p.CardOrganisation = granted(ctx, rules.Read, rules.GameCard, rules.OfOwnOrganisation)
	p.CardViaShare = granted(ctx, rules.Read, rules.GameCard, rules.ViaShareLink)
	p.CardEverywhere = granted(ctx, rules.Read, rules.GameCard, rules.Everywhere)
	return p
}

// gameCardGates opens what list and read share: a game's sections and the
// actions on it.
func gameCardGates(ctx context.Context) db.V2GameCardsParams {
	return db.V2GameCardsParams{
		Caller:          account(ctx),
		CurrentWorkshop: currentWorkshop(ctx),
		OwnOrganisation: ownOrganisation(ctx),

		ContentPublic:       granted(ctx, rules.Read, rules.GameContent, rules.Public),
		ContentOwn:          granted(ctx, rules.Read, rules.GameContent, rules.Own),
		ContentWorkshop:     granted(ctx, rules.Read, rules.GameContent, rules.OfCurrentWorkshop),
		ContentOrganisation: granted(ctx, rules.Read, rules.GameContent, rules.OfOwnOrganisation),
		ContentEverywhere:   granted(ctx, rules.Read, rules.GameContent, rules.Everywhere),
		ContentViaShare:     granted(ctx, rules.Read, rules.GameContent, rules.ViaShareLink),

		PlayPublic:       granted(ctx, rules.Play, rules.GameCard, rules.Public),
		PlayOwn:          granted(ctx, rules.Play, rules.GameCard, rules.Own),
		PlayWorkshop:     granted(ctx, rules.Play, rules.GameCard, rules.OfCurrentWorkshop),
		PlayOrganisation: granted(ctx, rules.Play, rules.GameCard, rules.OfOwnOrganisation),
		PlayViaShare:     granted(ctx, rules.Play, rules.GameCard, rules.ViaShareLink),
		PlayEverywhere:   granted(ctx, rules.Play, rules.GameCard, rules.Everywhere),

		SettingsPublic:       granted(ctx, rules.Read, rules.GameSettings, rules.Public),
		SettingsOwn:          granted(ctx, rules.Read, rules.GameSettings, rules.Own),
		SettingsWorkshop:     granted(ctx, rules.Read, rules.GameSettings, rules.OfCurrentWorkshop),
		SettingsOrganisation: granted(ctx, rules.Read, rules.GameSettings, rules.OfOwnOrganisation),
		SettingsEverywhere:   granted(ctx, rules.Read, rules.GameSettings, rules.Everywhere),

		EditCardOwn:              granted(ctx, rules.Edit, rules.GameCard, rules.Own),
		EditCardOrganisation:     granted(ctx, rules.Edit, rules.GameCard, rules.OfOwnOrganisation),
		EditCardEverywhere:       granted(ctx, rules.Edit, rules.GameCard, rules.Everywhere),
		EditContentOwn:           granted(ctx, rules.Edit, rules.GameContent, rules.Own),
		EditContentOrganisation:  granted(ctx, rules.Edit, rules.GameContent, rules.OfOwnOrganisation),
		EditContentEverywhere:    granted(ctx, rules.Edit, rules.GameContent, rules.Everywhere),
		EditSettingsOwn:          granted(ctx, rules.Edit, rules.GameSettings, rules.Own),
		EditSettingsOrganisation: granted(ctx, rules.Edit, rules.GameSettings, rules.OfOwnOrganisation),
		EditSettingsEverywhere:   granted(ctx, rules.Edit, rules.GameSettings, rules.Everywhere),

		DeleteOwn:                  granted(ctx, rules.Delete, rules.GameCard, rules.Own),
		DeleteOrganisationWorkshop: granted(ctx, rules.Delete, rules.GameCard, rules.OfOwnOrganisationsWorkshop),
		DeleteEverywhere:           granted(ctx, rules.Delete, rules.GameCard, rules.Everywhere),

		CopyPublic:       granted(ctx, rules.Copy, rules.GameContent, rules.Public),
		CopyOwn:          granted(ctx, rules.Copy, rules.GameContent, rules.Own),
		CopyWorkshop:     granted(ctx, rules.Copy, rules.GameContent, rules.OfCurrentWorkshop),
		CopyOrganisation: granted(ctx, rules.Copy, rules.GameContent, rules.OfOwnOrganisation),
		CopyViaShare:     granted(ctx, rules.Copy, rules.GameContent, rules.ViaShareLink),
		CopyEverywhere:   granted(ctx, rules.Copy, rules.GameContent, rules.Everywhere),

		SharePublic:       granted(ctx, rules.Share, rules.GameCard, rules.Public),
		ShareOwn:          granted(ctx, rules.Share, rules.GameCard, rules.Own),
		ShareOrganisation: granted(ctx, rules.Share, rules.GameCard, rules.OfOwnOrganisation),

		PublishOwn:          granted(ctx, rules.Publish, rules.GameCard, rules.Own),
		PublishOrganisation: granted(ctx, rules.Publish, rules.GameCard, rules.OfOwnOrganisation),
		PublishEverywhere:   granted(ctx, rules.Publish, rules.GameCard, rules.Everywhere),
	}
}

// listUserCardsGates opens V2Users for a list: the rows by {List, UserCard}.
func listUserCardsGates(ctx context.Context) db.V2UsersParams {
	p := userCardGates(ctx)
	p.CardMember = granted(ctx, rules.List, rules.UserCard, rules.MemberOfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.UserCard, rules.Everywhere)
	return p
}

// readUserCardGates opens V2Users for one user: the row by {Read, UserCard}.
func readUserCardGates(ctx context.Context, id uuid.UUID) db.V2UsersParams {
	p := userCardGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardOwn = granted(ctx, rules.Read, rules.UserCard, rules.Own)
	p.CardOrganisation = granted(ctx, rules.Read, rules.UserCard, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.Read, rules.UserCard, rules.Everywhere)
	return p
}

// userCardGates opens what list and read share: a user's sections and the
// actions on them.
func userCardGates(ctx context.Context) db.V2UsersParams {
	return db.V2UsersParams{
		Caller:          account(ctx),
		OwnOrganisation: ownOrganisation(ctx),

		AccountOwn:          granted(ctx, rules.Read, rules.UserAccount, rules.Own),
		AccountOrganisation: granted(ctx, rules.Read, rules.UserAccount, rules.OfOwnOrganisation),
		AccountEverywhere:   granted(ctx, rules.Read, rules.UserAccount, rules.Everywhere),

		ContactOwn:          granted(ctx, rules.Read, rules.UserContact, rules.Own),
		ContactOrganisation: granted(ctx, rules.Read, rules.UserContact, rules.OfOwnOrganisation),
		ContactEverywhere:   granted(ctx, rules.Read, rules.UserContact, rules.Everywhere),

		SecretsOwn:          granted(ctx, rules.Read, rules.UserSecrets, rules.Own),
		SecretsOrganisation: granted(ctx, rules.Read, rules.UserSecrets, rules.OfOwnOrganisation),

		EditCardOwn:           granted(ctx, rules.Edit, rules.UserCard, rules.Own),
		EditCardGuest:         granted(ctx, rules.Edit, rules.UserCard, rules.GuestOfOwnOrganisation),
		EditCardEverywhere:    granted(ctx, rules.Edit, rules.UserCard, rules.Everywhere),
		EditAccountOwn:        granted(ctx, rules.Edit, rules.UserAccount, rules.Own),
		EditAccountGuest:      granted(ctx, rules.Edit, rules.UserAccount, rules.GuestOfOwnOrganisation),
		EditAccountEverywhere: granted(ctx, rules.Edit, rules.UserAccount, rules.Everywhere),
		EditContactOwn:        granted(ctx, rules.Edit, rules.UserContact, rules.Own),
		EditContactEverywhere: granted(ctx, rules.Edit, rules.UserContact, rules.Everywhere),

		DeleteGuest:      granted(ctx, rules.Delete, rules.UserCard, rules.GuestOfOwnOrganisation),
		DeleteEverywhere: granted(ctx, rules.Delete, rules.UserCard, rules.Everywhere),
	}
}

// listOrganisationsGates opens V2Organisations for a list: the rows by
// {List, OrganisationCard}.
func listOrganisationsGates(ctx context.Context) db.V2OrganisationsParams {
	p := organisationGates(ctx)
	p.CardOrganisation = granted(ctx, rules.List, rules.OrganisationCard, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.OrganisationCard, rules.Everywhere)
	return p
}

// readOrganisationGates opens V2Organisations for one organisation: the row
// by {Read, OrganisationCard}.
func readOrganisationGates(ctx context.Context, id uuid.UUID) db.V2OrganisationsParams {
	p := organisationGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardOrganisation = granted(ctx, rules.Read, rules.OrganisationCard, rules.OfOwnOrganisation)
	p.CardCurrentWorkshop = granted(ctx, rules.Read, rules.OrganisationCard, rules.OfCurrentWorkshop)
	p.CardEverywhere = granted(ctx, rules.Read, rules.OrganisationCard, rules.Everywhere)
	return p
}

// organisationGates opens what list and read share: an organisation's
// sections and the actions on it.
func organisationGates(ctx context.Context) db.V2OrganisationsParams {
	return db.V2OrganisationsParams{
		OwnOrganisation: ownOrganisation(ctx),
		CurrentWorkshop: nullUUID(from(ctx).CurrentWorkshop()),

		SettingsOrganisation: granted(ctx, rules.Read, rules.OrganisationSettings, rules.OfOwnOrganisation),
		SettingsEverywhere:   granted(ctx, rules.Read, rules.OrganisationSettings, rules.Everywhere),
		DetailsOrganisation:  granted(ctx, rules.Read, rules.OrganisationDetails, rules.OfOwnOrganisation),
		DetailsEverywhere:    granted(ctx, rules.Read, rules.OrganisationDetails, rules.Everywhere),
		RecordOrganisation:   granted(ctx, rules.Read, rules.OrganisationRecord, rules.OfOwnOrganisation),
		RecordEverywhere:     granted(ctx, rules.Read, rules.OrganisationRecord, rules.Everywhere),

		EditCardOrganisation:     granted(ctx, rules.Edit, rules.OrganisationCard, rules.OfOwnOrganisation),
		EditCardEverywhere:       granted(ctx, rules.Edit, rules.OrganisationCard, rules.Everywhere),
		EditSettingsOrganisation: granted(ctx, rules.Edit, rules.OrganisationSettings, rules.OfOwnOrganisation),
		EditSettingsEverywhere:   granted(ctx, rules.Edit, rules.OrganisationSettings, rules.Everywhere),
		EditDetailsOrganisation:  granted(ctx, rules.Edit, rules.OrganisationDetails, rules.OfOwnOrganisation),

		DeleteEverywhere:  granted(ctx, rules.Delete, rules.OrganisationCard, rules.Everywhere),
		SuspendEverywhere: granted(ctx, rules.Suspend, rules.OrganisationCard, rules.Everywhere),
	}
}

// listMembersGates opens V2Users for the members of organisation id: the
// rows by {List, UserCard}, narrowed to its members.
func listMembersGates(ctx context.Context, id uuid.UUID) db.V2UsersParams {
	p := listUserCardsGates(ctx)
	p.MembersOf = uuid.NullUUID{UUID: id, Valid: true}
	return p
}

// mayCreateOrganisation: registering one as its head (Own), or making them
// for others (Everywhere).
func mayCreateOrganisation(ctx context.Context) (asHead, forOthers bool) {
	return granted(ctx, rules.Create, rules.OrganisationCard, rules.Own),
		granted(ctx, rules.Create, rules.OrganisationCard, rules.Everywhere)
}

// mayConsentForOwnOrganisation: consenting in the organisation's name is
// editing its details.
func mayConsentForOwnOrganisation(ctx context.Context) bool {
	return from(ctx).Organisation() != nil && granted(ctx, rules.Edit, rules.OrganisationDetails, rules.OfOwnOrganisation)
}

// maySuspendOrganisations says whether the caller may suspend organisations
// and lift that: {Suspend, OrganisationCard, Everywhere}.
func maySuspendOrganisations(ctx context.Context) bool {
	return granted(ctx, rules.Suspend, rules.OrganisationCard, rules.Everywhere)
}

// mayRemoveMember reads role and organisation from the loaded user: a
// membership has no query. An individual in one of its workshops is no member.
func mayRemoveMember(ctx context.Context, user *UserCard) bool {
	own := from(ctx).Organisation()
	isGuest := user.row.role == "guest"
	of := user.row.memberOf
	if isGuest {
		of = user.row.organisationID
	}
	inOwn := own != nil && of != nil && *of == *own
	isSelf := account(ctx).Valid && account(ctx).UUID == user.row.id
	return granted(ctx, rules.Delete, rules.Membership, rules.Everywhere) ||
		(granted(ctx, rules.Delete, rules.Membership, rules.MemberOfOwnOrganisation) && inOwn && !isGuest) ||
		(granted(ctx, rules.Delete, rules.Membership, rules.GuestOfOwnOrganisation) && inOwn && isGuest) ||
		(granted(ctx, rules.Delete, rules.Membership, rules.Own) && isSelf && !isGuest)
}

// listWorkshopsGates opens V2Workshops for a list: the rows by
// {List, WorkshopCard}.
func listWorkshopsGates(ctx context.Context) db.V2WorkshopsParams {
	p := workshopGates(ctx)
	p.CardOrganisation = granted(ctx, rules.List, rules.WorkshopCard, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.WorkshopCard, rules.Everywhere)
	return p
}

// readWorkshopGates opens V2Workshops for one workshop: the row by
// {Read, WorkshopCard}.
func readWorkshopGates(ctx context.Context, id uuid.UUID) db.V2WorkshopsParams {
	p := workshopGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardOrganisation = granted(ctx, rules.Read, rules.WorkshopCard, rules.OfOwnOrganisation)
	p.CardCurrent = granted(ctx, rules.Read, rules.WorkshopCard, rules.Current)
	p.CardPublic = granted(ctx, rules.Read, rules.WorkshopCard, rules.Public)
	p.CardEverywhere = granted(ctx, rules.Read, rules.WorkshopCard, rules.Everywhere)
	return p
}

// workshopGates opens what list and read share: a workshop's sections and
// the actions on it.
func workshopGates(ctx context.Context) db.V2WorkshopsParams {
	return db.V2WorkshopsParams{
		OwnOrganisation: ownOrganisation(ctx),
		CurrentWorkshop: currentWorkshop(ctx),

		SettingsOrganisation:     granted(ctx, rules.Read, rules.WorkshopSettings, rules.OfOwnOrganisation),
		SettingsEverywhere:       granted(ctx, rules.Read, rules.WorkshopSettings, rules.Everywhere),
		ParticipantsOrganisation: granted(ctx, rules.List, rules.WorkshopParticipants, rules.OfOwnOrganisation),
		ParticipantsCurrent:      granted(ctx, rules.List, rules.WorkshopParticipants, rules.Current),
		ParticipantsEverywhere:   granted(ctx, rules.List, rules.WorkshopParticipants, rules.Everywhere),

		EditCardOrganisation:           granted(ctx, rules.Edit, rules.WorkshopCard, rules.OfOwnOrganisation),
		EditCardEverywhere:             granted(ctx, rules.Edit, rules.WorkshopCard, rules.Everywhere),
		EditSettingsOrganisation:       granted(ctx, rules.Edit, rules.WorkshopSettings, rules.OfOwnOrganisation),
		EditSettingsEverywhere:         granted(ctx, rules.Edit, rules.WorkshopSettings, rules.Everywhere),
		DeleteOrganisation:             granted(ctx, rules.Delete, rules.WorkshopCard, rules.OfOwnOrganisation),
		DeleteEverywhere:               granted(ctx, rules.Delete, rules.WorkshopCard, rules.Everywhere),
		ManageParticipantsOrganisation: granted(ctx, rules.Manage, rules.WorkshopParticipants, rules.OfOwnOrganisation),
		ManageParticipantsEverywhere:   granted(ctx, rules.Manage, rules.WorkshopParticipants, rules.Everywhere),
	}
}

// mayCreateWorkshop: a workshop in organisation org, their own or any.
func mayCreateWorkshop(ctx context.Context, org uuid.UUID) bool {
	own := from(ctx).Organisation()
	return granted(ctx, rules.Create, rules.WorkshopCard, rules.Everywhere) ||
		(granted(ctx, rules.Create, rules.WorkshopCard, rules.OfOwnOrganisation) && own != nil && *own == org)
}

// mayResetLoginCode says whether the caller may give user a new login code:
// {Edit, UserSecrets}, for a guest of their organisation.
func mayResetLoginCode(ctx context.Context, user *UserCard) bool {
	own := from(ctx).Organisation()
	return granted(ctx, rules.Edit, rules.UserSecrets, rules.GuestOfOwnOrganisation) &&
		user.row.role == "guest" && own != nil && user.row.organisationID != nil && *user.row.organisationID == *own
}

// verifiedPageRights is what the caller may do with one organisation's
// verified page.
type verifiedPageRights struct {
	create, list, edit, delete bool
}

// verifiedPageGates: what the caller may do with organisation org's
// verified page, their own or, listing, any.
func verifiedPageGates(ctx context.Context, org uuid.UUID) verifiedPageRights {
	own := from(ctx).Organisation()
	inOwn := own != nil && *own == org
	return verifiedPageRights{
		create: inOwn && granted(ctx, rules.Create, rules.VerifiedPage, rules.OfOwnOrganisation),
		list: (inOwn && granted(ctx, rules.List, rules.VerifiedPage, rules.OfOwnOrganisation)) ||
			granted(ctx, rules.List, rules.VerifiedPage, rules.Everywhere),
		edit:   inOwn && granted(ctx, rules.Edit, rules.VerifiedPage, rules.OfOwnOrganisation),
		delete: inOwn && granted(ctx, rules.Delete, rules.VerifiedPage, rules.OfOwnOrganisation),
	}
}

// verifiedPageListScope: every verified page, the own organisation's, or
// none (false, nil).
func verifiedPageListScope(ctx context.Context) (all bool, org *uuid.UUID) {
	if granted(ctx, rules.List, rules.VerifiedPage, rules.Everywhere) {
		return true, nil
	}
	if granted(ctx, rules.List, rules.VerifiedPage, rules.OfOwnOrganisation) {
		return false, from(ctx).Organisation()
	}
	return false, nil
}

// mayApproveVerifiedPages says whether the caller approves verified pages
// and withdraws the approval: {Manage, VerifiedPage, Everywhere}.
func mayApproveVerifiedPages(ctx context.Context) bool {
	return granted(ctx, rules.Manage, rules.VerifiedPage, rules.Everywhere)
}

// mayListAvatars says whether the caller sees which heads the site has:
// {List, Avatar, Everywhere}.
func mayListAvatars(ctx context.Context) bool {
	return granted(ctx, rules.List, rules.Avatar, rules.Everywhere)
}

// mayReadAvatars says whether the caller may open the site's heads and use
// them for a game: {Read, Avatar, Everywhere}.
func mayReadAvatars(ctx context.Context) bool {
	return granted(ctx, rules.Read, rules.Avatar, rules.Everywhere)
}

// mayManageAvatars says whether the caller uploads, changes and deletes the
// site's heads: {Manage, Avatar, Everywhere}.
func mayManageAvatars(ctx context.Context) bool {
	return granted(ctx, rules.Manage, rules.Avatar, rules.Everywhere)
}

// listFeedbackFormsGates opens V2FeedbackForms for a list: the rows by
// {List, FeedbackForm}.
func listFeedbackFormsGates(ctx context.Context) db.V2FeedbackFormsParams {
	p := feedbackFormGates(ctx)
	p.CardOrganisation = granted(ctx, rules.List, rules.FeedbackForm, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.FeedbackForm, rules.Everywhere)
	return p
}

// readFeedbackFormGates opens V2FeedbackForms for one form: the row by
// {Read, FeedbackForm}.
func readFeedbackFormGates(ctx context.Context, id uuid.UUID) db.V2FeedbackFormsParams {
	p := feedbackFormGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardOrganisation = granted(ctx, rules.Read, rules.FeedbackForm, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.Read, rules.FeedbackForm, rules.Everywhere)
	return p
}

// feedbackFormGates opens what list and read share: the actions on a form.
func feedbackFormGates(ctx context.Context) db.V2FeedbackFormsParams {
	return db.V2FeedbackFormsParams{
		OwnOrganisation:    ownOrganisation(ctx),
		EditOrganisation:   granted(ctx, rules.Edit, rules.FeedbackForm, rules.OfOwnOrganisation),
		EditSite:           granted(ctx, rules.Edit, rules.FeedbackForm, rules.OfSite),
		DeleteOrganisation: granted(ctx, rules.Delete, rules.FeedbackForm, rules.OfOwnOrganisation),
		DeleteSite:         granted(ctx, rules.Delete, rules.FeedbackForm, rules.OfSite),
	}
}

// newFeedbackFormOwner is whose a form the caller creates is: their
// organisation's, or the site's (nil); false: they may create none.
func newFeedbackFormOwner(ctx context.Context) (*uuid.UUID, bool) {
	if own := from(ctx).Organisation(); own != nil && granted(ctx, rules.Create, rules.FeedbackForm, rules.OfOwnOrganisation) {
		return own, true
	}
	return nil, granted(ctx, rules.Create, rules.FeedbackForm, rules.OfSite)
}

// listFeedbackResponsesGates opens V2FeedbackResponses for a list: the rows
// by {List, FeedbackResponse}.
func listFeedbackResponsesGates(ctx context.Context) db.V2FeedbackResponsesParams {
	p := feedbackResponseGates(ctx)
	p.CardOrganisation = granted(ctx, rules.List, rules.FeedbackResponse, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.List, rules.FeedbackResponse, rules.Everywhere)
	return p
}

// readFeedbackResponseGates opens V2FeedbackResponses for one response: the
// row by {Read, FeedbackResponse}.
func readFeedbackResponseGates(ctx context.Context, id uuid.UUID) db.V2FeedbackResponsesParams {
	p := feedbackResponseGates(ctx)
	p.ID = uuid.NullUUID{UUID: id, Valid: true}
	p.CardOrganisation = granted(ctx, rules.Read, rules.FeedbackResponse, rules.OfOwnOrganisation)
	p.CardEverywhere = granted(ctx, rules.Read, rules.FeedbackResponse, rules.Everywhere)
	return p
}

// feedbackResponseGates opens what list and read share: deleting a response.
func feedbackResponseGates(ctx context.Context) db.V2FeedbackResponsesParams {
	return db.V2FeedbackResponsesParams{
		OwnOrganisation:    ownOrganisation(ctx),
		Forms:              []uuid.UUID{},
		Workshops:          []uuid.UUID{},
		DeleteOrganisation: granted(ctx, rules.Delete, rules.FeedbackResponse, rules.OfOwnOrganisation),
		DeleteEverywhere:   granted(ctx, rules.Delete, rules.FeedbackResponse, rules.Everywhere),
	}
}

// mayGiveFeedback: in a session of player's, by its id if a share link made
// that player a guest, else as the player: {Create, FeedbackResponse}.
func mayGiveFeedback(ctx context.Context, player uuid.UUID, linkGuest bool) bool {
	if linkGuest {
		return granted(ctx, rules.Create, rules.FeedbackResponse, rules.ViaGuestSessionID)
	}
	me := account(ctx)
	return me.Valid && me.UUID == player && granted(ctx, rules.Create, rules.FeedbackResponse, rules.Own)
}

// maySetTextPreference: player's own, by a session's id if a share link made
// that player a guest: {Edit, TextPreference}.
func maySetTextPreference(ctx context.Context, player uuid.UUID, linkGuest bool) bool {
	if linkGuest {
		return granted(ctx, rules.Edit, rules.TextPreference, rules.ViaGuestSessionID)
	}
	me := account(ctx)
	return me.Valid && me.UUID == player && granted(ctx, rules.Edit, rules.TextPreference, rules.Own)
}

// listInvitesGates opens V2Invites for a list: the rows by {List, Invite}
// and {List, HeadInvite}.
func listInvitesGates(ctx context.Context) (db.V2InvitesParams, error) {
	p, err := inviteGates(ctx)
	p.CardOrganisation = granted(ctx, rules.List, rules.Invite, rules.OfOwnOrganisation)
	p.HeadOrganisation = granted(ctx, rules.List, rules.HeadInvite, rules.OfOwnOrganisation)
	p.CardMine = granted(ctx, rules.List, rules.Invite, rules.SharedWithMe)
	p.HeadMine = granted(ctx, rules.List, rules.HeadInvite, rules.SharedWithMe)
	p.CardEverywhere = granted(ctx, rules.List, rules.Invite, rules.Everywhere)
	p.HeadEverywhere = granted(ctx, rules.List, rules.HeadInvite, rules.Everywhere)
	return p, err
}

// readInviteGates opens V2Invites for one invite, by its id or the token of
// its link: the row by {Read, Invite} and {Read, HeadInvite}.
func readInviteGates(ctx context.Context, id *uuid.UUID, token *string) (db.V2InvitesParams, error) {
	p, err := inviteGates(ctx)
	p.ID = nullUUID(id)
	p.Token = sqlString(token)
	p.CardOrganisation = granted(ctx, rules.Read, rules.Invite, rules.OfOwnOrganisation)
	p.HeadOrganisation = granted(ctx, rules.Read, rules.HeadInvite, rules.OfOwnOrganisation)
	p.CardMine = granted(ctx, rules.Read, rules.Invite, rules.SharedWithMe)
	p.HeadMine = granted(ctx, rules.Read, rules.HeadInvite, rules.SharedWithMe)
	p.CardLink = granted(ctx, rules.Read, rules.Invite, rules.ViaInviteLink)
	p.CardEverywhere = granted(ctx, rules.Read, rules.Invite, rules.Everywhere)
	p.HeadEverywhere = granted(ctx, rules.Read, rules.HeadInvite, rules.Everywhere)
	return p, err
}

// inviteGates opens the actions on invites; one addressed by email is the
// caller's when the email is theirs.
func inviteGates(ctx context.Context) (db.V2InvitesParams, error) {
	p := db.V2InvitesParams{
		Caller:          account(ctx),
		OwnOrganisation: ownOrganisation(ctx),

		DeleteOrganisation:     granted(ctx, rules.Delete, rules.Invite, rules.OfOwnOrganisation),
		DeleteHeadOrganisation: granted(ctx, rules.Delete, rules.HeadInvite, rules.OfOwnOrganisation),
		DeleteEverywhere:       granted(ctx, rules.Delete, rules.Invite, rules.Everywhere),
		DeleteHeadEverywhere:   granted(ctx, rules.Delete, rules.HeadInvite, rules.Everywhere),
		UseMine:                granted(ctx, rules.Use, rules.Invite, rules.SharedWithMe),
		UseHeadMine:            granted(ctx, rules.Use, rules.HeadInvite, rules.SharedWithMe),
		UseLink:                granted(ctx, rules.Use, rules.Invite, rules.ViaInviteLink),
	}
	if id := from(ctx).Account(); id != nil {
		email, err := store.Queries().V2UserEmail(ctx, *id)
		if err != nil {
			return p, err
		}
		p.CallerEmail = email
	}
	return p, nil
}

// mayCreateInvite: inviting into organisation org, as head or otherwise.
func mayCreateInvite(ctx context.Context, org uuid.UUID, asHead bool) bool {
	own := from(ctx).Organisation()
	inOwn := own != nil && *own == org
	if asHead {
		return granted(ctx, rules.Create, rules.HeadInvite, rules.Everywhere) ||
			(granted(ctx, rules.Create, rules.HeadInvite, rules.OfOwnOrganisation) && inOwn)
	}
	return granted(ctx, rules.Create, rules.Invite, rules.Everywhere) ||
		(granted(ctx, rules.Create, rules.Invite, rules.OfOwnOrganisation) && inOwn)
}

// mayChangeRole: any role (Everywhere), or head and staff within the own
// organisation.
func mayChangeRole(ctx context.Context, user *UserCard) (any, withinOwn bool) {
	own := from(ctx).Organisation()
	inOwn := own != nil && user.row.memberOf != nil && *user.row.memberOf == *own
	return granted(ctx, rules.Edit, rules.Membership, rules.Everywhere),
		granted(ctx, rules.Edit, rules.Membership, rules.MemberOfOwnOrganisation) && inOwn
}

// mayEnterWorkshop: a running workshop of organisation org, the own one's
// or through an invite.
func mayEnterWorkshop(ctx context.Context, org uuid.UUID, active, viaInvite bool) bool {
	own := from(ctx).Organisation()
	return active && ((viaInvite && granted(ctx, rules.Enter, rules.WorkshopCard, rules.ViaInvite)) ||
		(granted(ctx, rules.Enter, rules.WorkshopCard, rules.OfOwnOrganisation) && own != nil && *own == org))
}

// keyGates opens V2Keys: the caller's own keys by {List, ApiKey, Own}.
func keyGates(ctx context.Context) db.V2KeysParams {
	return db.V2KeysParams{
		Caller: account(ctx),
		Own:    granted(ctx, rules.List, rules.ApiKey, rules.Own),
	}
}

// keyShareGates opens V2KeyShares, for a list or one share: rows and
// actions.
func keyShareGates(ctx context.Context) db.V2KeySharesParams {
	return db.V2KeySharesParams{
		Caller:          account(ctx),
		OwnOrganisation: ownOrganisation(ctx),

		CardOwn:          granted(ctx, rules.List, rules.ApiKeyShare, rules.PaidByOwnKey),
		CardOrganisation: granted(ctx, rules.List, rules.ApiKeyShare, rules.SharedWithOwnOrganisation),
		CardDrawn:        granted(ctx, rules.List, rules.ApiKeyShare, rules.PaidByOwnOrganisation),

		ShareOwn:          granted(ctx, rules.Share, rules.ApiKey, rules.Own),
		ShareOrganisation: granted(ctx, rules.Share, rules.ApiKeyShare, rules.SharedWithOwnOrganisation),
		ShareWorkshop:     granted(ctx, rules.Share, rules.ApiKeyShare, rules.SharedWithCurrentWorkshop),
		CurrentWorkshop:   currentWorkshop(ctx),

		RevokeOwn:          granted(ctx, rules.Manage, rules.ApiKeyShare, rules.PaidByOwnKey),
		RevokeOrganisation: granted(ctx, rules.Delete, rules.ApiKeyShare, rules.SharedWithOwnOrganisation),
		RevokeDrawn:        granted(ctx, rules.Manage, rules.ApiKeyShare, rules.PaidByOwnOrganisation),
	}
}

// mayManageKey says whether the caller may rename their key, check it, make
// it their default or delete it: {Manage, ApiKey, Own}, for a key they own.
func mayManageKey(ctx context.Context, owner uuid.UUID) bool {
	return granted(ctx, rules.Manage, rules.ApiKey, rules.Own) && account(ctx).Valid && account(ctx).UUID == owner
}

// mayCreateKey says whether the caller may add a key of their own:
// {Manage, ApiKey, Own}.
func mayCreateKey(ctx context.Context) bool {
	return granted(ctx, rules.Manage, rules.ApiKey, rules.Own) && account(ctx).Valid
}

// shareLinkGates opens V2ShareLinks, for a list or one link: the rows by
// {List, ShareLink}, the actions by {Manage, ShareLink}.
func shareLinkGates(ctx context.Context) db.V2ShareLinksParams {
	return db.V2ShareLinksParams{
		Caller:          account(ctx),
		OwnOrganisation: ownOrganisation(ctx),
		CurrentWorkshop: currentWorkshop(ctx),

		CardOwn:          granted(ctx, rules.List, rules.ShareLink, rules.Own),
		CardGame:         granted(ctx, rules.List, rules.ShareLink, rules.OfOwnGame),
		CardKey:          granted(ctx, rules.List, rules.ShareLink, rules.PaidByOwnKey),
		CardOrganisation: granted(ctx, rules.List, rules.ShareLink, rules.PaidByOwnOrganisation),
		CardWorkshop:     granted(ctx, rules.List, rules.ShareLink, rules.OfCurrentWorkshop),

		ManageOwn:          granted(ctx, rules.Manage, rules.ShareLink, rules.Own),
		ManageGame:         granted(ctx, rules.Manage, rules.ShareLink, rules.OfOwnGame),
		ManageKey:          granted(ctx, rules.Manage, rules.ShareLink, rules.PaidByOwnKey),
		ManageOrganisation: granted(ctx, rules.Manage, rules.ShareLink, rules.PaidByOwnOrganisation),
	}
}

// usageGate is whose usage the caller may sum.
type usageGate struct {
	everywhere              bool // everyone's
	ownKeys                 bool // what their own keys paid
	playedInOwn             bool // what was played in their organisation, whichever key paid
	paidByOwn               bool // what the keys shared with their organisation paid
	caller, ownOrganisation uuid.NullUUID
}

// usageGates opens the usage query: {Read, Usage}.
func usageGates(ctx context.Context) usageGate {
	own := ownOrganisation(ctx)
	return usageGate{
		everywhere:      granted(ctx, rules.Read, rules.Usage, rules.Everywhere),
		ownKeys:         granted(ctx, rules.Read, rules.Usage, rules.PaidByOwnKey) && account(ctx).Valid,
		playedInOwn:     granted(ctx, rules.Read, rules.Usage, rules.OfOwnOrganisation) && own.Valid,
		paidByOwn:       granted(ctx, rules.Read, rules.Usage, rules.PaidByOwnOrganisation) && own.Valid,
		caller:          account(ctx),
		ownOrganisation: own,
	}
}

// none: the caller may see no usage at all.
func (g usageGate) none() bool {
	return !g.everywhere && !g.ownKeys && !g.playedInOwn && !g.paidByOwn
}

// mayReadUsageOf says whether the caller sees what organisation org costs:
// all usage, or their own organisation's.
func mayReadUsageOf(ctx context.Context, org uuid.UUID) bool {
	g := usageGates(ctx)
	return g.everywhere || (g.playedInOwn && g.ownOrganisation.UUID == org)
}

// payerGrants: which keys may pay for the caller's plays: the workshop's,
// the organisation's free-use key, their own.
func payerGrants(ctx context.Context) (workshop, freeUse, own bool) {
	return granted(ctx, rules.Use, rules.ApiKeyShare, rules.SharedWithCurrentWorkshop),
		granted(ctx, rules.Use, rules.ApiKeyShare, rules.FreeUseOfOwnOrganisation),
		granted(ctx, rules.Use, rules.ApiKey, rules.Own)
}

// mayDrawFromWorkshopKey: paying for share links with workshop's key, as
// its organisation's head or staff, or in it while it allows sharing.
func mayDrawFromWorkshopKey(ctx context.Context, org, workshop uuid.UUID) bool {
	c := from(ctx)
	own, current := c.Organisation(), c.CurrentWorkshop()
	return (granted(ctx, rules.Share, rules.ApiKeyShare, rules.SharedWithOwnOrganisation) && own != nil && *own == org) ||
		(granted(ctx, rules.Share, rules.ApiKeyShare, rules.SharedWithCurrentWorkshop) && current != nil && *current == workshop)
}
