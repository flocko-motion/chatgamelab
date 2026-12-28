// package: api / schemaf endpoints
// type:    logic
// job:     takes, lists, serves and deletes the site's heads
// limits:  who may see and change them is the core's (core/avatar.go); what a head and its picture are, the avatar package's
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"time"

	"cgl/avatar"
	"cgl/core"
	"cgl/obj"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// AvatarResp is one of the site's heads.
type AvatarResp struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// ModifiedAt is new when the head or its picture is: the version to ask
	// for them with (?v=).
	ModifiedAt time.Time `json:"modifiedAt"`
	// Games is how many games use it, told to whoever may manage heads.
	Games *int `json:"games"`
}

func avatarResp(a *core.Avatar) AvatarResp {
	return AvatarResp{ID: a.ID, Name: a.Name, ModifiedAt: a.ModifiedAt, Games: a.Games}
}

// ListAvatarsEndpoint lists the site's heads by name, for everyone signed in:
// any game may use any of them.
type ListAvatarsEndpoint struct{}

func (ListAvatarsEndpoint) Method() string             { return "GET" }
func (ListAvatarsEndpoint) Path() string               { return "/api/avatars" }
func (ListAvatarsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListAvatarsEndpoint) Handle(ctx context.Context, _ ListAvatarsReq) (ListAvatarsResp, error) {
	avatars, err := core.ListAvatars(ctx)
	if err != nil {
		return ListAvatarsResp{}, err
	}
	resp := ListAvatarsResp{Avatars: make([]AvatarResp, len(avatars))}
	for i, a := range avatars {
		resp.Avatars[i] = avatarResp(a)
	}
	return resp, nil
}

// ListAvatarsReq asks for all of them.
type ListAvatarsReq struct{}

// ListAvatarsResp is the site's heads.
type ListAvatarsResp struct {
	Avatars []AvatarResp `json:"avatars"`
}

// CreateAvatarEndpoint gives the site a new head: an admin's (403 otherwise).
//
// The head is an offset.ply as experiments/make-avatar writes it: one size,
// one header, every number in its range; the picture, how it looks, is a PNG
// of at most 1024 pixels a side. Either being something else is 400
// not_a_head.
type CreateAvatarEndpoint struct{}

func (CreateAvatarEndpoint) Method() string             { return "POST" }
func (CreateAvatarEndpoint) Path() string               { return "/api/avatars" }
func (CreateAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (CreateAvatarEndpoint) Handle(ctx context.Context, req CreateAvatarReq) (AvatarResp, error) {
	head, picture, err := parseAvatar(req.Head, req.Picture)
	if err != nil {
		return AvatarResp{}, err
	}
	created, err := core.CreateAvatar(ctx, req.Name, head, picture)
	if err != nil {
		return AvatarResp{}, err
	}
	return avatarResp(created), nil
}

// CreateAvatarReq is a new head.
type CreateAvatarReq struct {
	Name    string `json:"name"`
	Head    []byte `json:"head"`
	Picture []byte `json:"picture"`
}

// UpdateAvatarEndpoint renames a head, or replaces it in every game that uses
// it: an admin's (403 otherwise). What is missing stays; a new head comes
// with its picture, both checked as for a new one.
type UpdateAvatarEndpoint struct{}

func (UpdateAvatarEndpoint) Method() string             { return "PATCH" }
func (UpdateAvatarEndpoint) Path() string               { return "/api/avatars/{id}" }
func (UpdateAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (UpdateAvatarEndpoint) Handle(ctx context.Context, req UpdateAvatarReq) (AvatarResp, error) {
	id, err := parseID(req.ID, "Invalid head ID")
	if err != nil {
		return AvatarResp{}, err
	}
	changes := core.AvatarChanges{Name: req.Name}
	if req.Head != nil || req.Picture != nil {
		if req.Head == nil || req.Picture == nil {
			return AvatarResp{}, errBadRequest("a new head comes with its picture")
		}
		if changes.Head, changes.Picture, err = parseAvatar(*req.Head, *req.Picture); err != nil {
			return AvatarResp{}, err
		}
	}
	changed, err := core.UpdateAvatar(ctx, id, changes)
	if err != nil {
		return AvatarResp{}, err
	}
	return avatarResp(changed), nil
}

// UpdateAvatarReq is what changes about a head.
type UpdateAvatarReq struct {
	ID      string  `path:"id"`
	Name    *string `json:"name"`
	Head    *[]byte `json:"head"`
	Picture *[]byte `json:"picture"`
}

// DeleteAvatarEndpoint deletes a head for good: an admin's (403 otherwise).
// The games that used it have none afterwards.
type DeleteAvatarEndpoint struct{}

func (DeleteAvatarEndpoint) Method() string             { return "DELETE" }
func (DeleteAvatarEndpoint) Path() string               { return "/api/avatars/{id}" }
func (DeleteAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (DeleteAvatarEndpoint) Handle(ctx context.Context, req DeleteAvatarReq) (DeleteAvatarResp, error) {
	id, err := parseID(req.ID, "Invalid head ID")
	if err != nil {
		return DeleteAvatarResp{}, err
	}
	if err := core.DeleteAvatar(ctx, id); err != nil {
		return DeleteAvatarResp{}, err
	}
	return DeleteAvatarResp{Deleted: true}, nil
}

// DeleteAvatarReq names a head.
type DeleteAvatarReq struct {
	ID string `path:"id"`
}

// DeleteAvatarResp says that the head is gone.
type DeleteAvatarResp struct {
	Deleted bool `json:"deleted"`
}

// AvatarHeadEndpoint serves a head's file, an offset.ply, to everyone signed in.
type AvatarHeadEndpoint struct{}

func (AvatarHeadEndpoint) Method() string             { return "GET" }
func (AvatarHeadEndpoint) Path() string               { return "/api/avatars/{id}/head" }
func (AvatarHeadEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (AvatarHeadEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r.PathValue("id"), "Invalid head ID")
	if err != nil {
		return err
	}
	head, err := core.AvatarHead(r.Context(), id)
	if err != nil {
		return err
	}
	return writeAvatar(w, r, "application/octet-stream", head)
}

// AvatarPictureEndpoint serves the picture of a head, a PNG, to everyone
// signed in. With ?v= (the head's modifiedAt) the answer may be cached for
// good.
type AvatarPictureEndpoint struct{}

func (AvatarPictureEndpoint) Method() string             { return "GET" }
func (AvatarPictureEndpoint) Path() string               { return "/api/avatars/{id}/picture" }
func (AvatarPictureEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (AvatarPictureEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r.PathValue("id"), "Invalid head ID")
	if err != nil {
		return err
	}
	picture, err := core.AvatarPicture(r.Context(), id)
	if err != nil {
		return err
	}
	return writeAvatar(w, r, "image/png", picture)
}

// parseAvatar checks a head and its picture as uploaded.
func parseAvatar(head, picture []byte) (*avatar.Head, *avatar.Picture, error) {
	h, err := avatar.Parse(head)
	if err != nil {
		return nil, nil, coded(http.StatusBadRequest, obj.ErrCodeNotAHead, err.Error())
	}
	p, err := avatar.ParsePicture(picture)
	if err != nil {
		return nil, nil, coded(http.StatusBadRequest, obj.ErrCodeNotAHead, err.Error())
	}
	return h, p, nil
}

// writeAvatar answers a raw endpoint with a head or its picture, cached for
// good where the request names its version (?v=). Otherwise a browser asks
// again each time and gets a 304 while it is the same, as a head weighs over
// a megabyte.
func writeAvatar(w http.ResponseWriter, r *http.Request, kind string, file []byte) error {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.Query().Get("v") != "" {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "private, no-cache")
	}
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(file)))
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(file))
	return nil
}
