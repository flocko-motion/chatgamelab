// package: testutil / the words for the heads live characters speak through
// type:    logic
// job:     the site's heads, picking them for games, and a head to upload
// limits:  avatar words only; games themselves live in games.go
package testutil

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"

	"cgl/apiclient"
)

// AvatarHead is a valid head, one grey dot per vertex of the rig, as
// experiments/make-avatar writes its offset.ply. Each call makes a new copy.
func AvatarHead() []byte {
	var b bytes.Buffer
	b.WriteString("ply\nformat binary_little_endian 1.0\nelement vertex 20018\n")
	for _, name := range []string{"x", "y", "z", "nx", "ny", "nz", "f_dc_0", "f_dc_1", "f_dc_2", "opacity",
		"scale_0", "scale_1", "scale_2", "rot_0", "rot_1", "rot_2", "rot_3"} {
		b.WriteString("property float " + name + "\n")
	}
	b.WriteString("end_header\n")
	dot := [17]float32{6: 0.5, 7: 0.5, 8: 0.5, 9: 2, 10: -6, 11: -6, 12: -6, 13: 1}
	for range 20018 {
		_ = binary.Write(&b, binary.LittleEndian, dot) // a Buffer never fails
	}
	return b.Bytes()
}

// AvatarPicture is a valid picture of a head, one see-through dot.
func AvatarPicture() []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1))) // a Buffer never fails
	return b.Bytes()
}

// Avatar is one of the site's heads.
type Avatar = apiclient.AvatarResp

// CreateAvatar gives the site a valid head.
func (c caller) CreateAvatar(name string) (Avatar, error) {
	return c.UploadAvatar(name, AvatarHead(), AvatarPicture())
}

// UploadAvatar gives the site a head from these files.
func (c caller) UploadAvatar(name string, head, picture []byte) (Avatar, error) {
	return decode[Avatar](c.api.PostApiAvatarsWithResponse(ctx(), apiclient.CreateAvatarReq{Name: name, Head: head, Picture: picture}))
}

// RenameAvatar gives a head another name.
func (c caller) RenameAvatar(id, name string) error {
	r, err := c.api.PatchApiAvatarsIdWithResponse(ctx(), id, apiclient.UpdateAvatarReq{Name: &name})
	return done(r, err)
}

// ReplaceAvatar gives a head another file, with a new picture.
func (c caller) ReplaceAvatar(id string, head []byte) error {
	picture := AvatarPicture()
	r, err := c.api.PatchApiAvatarsIdWithResponse(ctx(), id, apiclient.UpdateAvatarReq{Head: &head, Picture: &picture})
	return done(r, err)
}

// DeleteAvatar deletes a head for good.
func (c caller) DeleteAvatar(id string) error {
	r, err := c.api.DeleteApiAvatarsIdWithResponse(ctx(), id)
	return done(r, err)
}

// ListAvatars lists the site's heads.
func (c caller) ListAvatars() ([]Avatar, error) {
	resp, err := decode[apiclient.ListAvatarsResp](c.api.GetApiAvatarsWithResponse(ctx()))
	return resp.Avatars, err
}

// AvatarHead is a head's file.
func (c caller) AvatarHead(id string) ([]byte, error) {
	r, err := c.api.GetApiAvatarsIdHeadWithResponse(ctx(), id)
	if err := done(r, err); err != nil {
		return nil, err
	}
	return r.Body, nil
}

// AvatarPicture is a head's picture.
func (c caller) AvatarPicture(id string) ([]byte, error) {
	r, err := c.api.GetApiAvatarsIdPictureWithResponse(ctx(), id)
	if err := done(r, err); err != nil {
		return nil, err
	}
	return r.Body, nil
}

// PickGameAvatar gives a game's character one of the site's heads.
func (c caller) PickGameAvatar(gameID, character, avatarID string) error {
	r, err := c.api.PutApiGamesIdAvatarsCharacterWithResponse(ctx(), gameID, character, apiclient.PickGameAvatarReq{AvatarId: avatarID})
	return done(r, err)
}

// UnpickGameAvatar leaves a game's character without a head.
func (c caller) UnpickGameAvatar(gameID, character string) error {
	r, err := c.api.DeleteApiGamesIdAvatarsCharacterWithResponse(ctx(), gameID, character)
	return done(r, err)
}

// GameAvatars says which head each character of a game uses.
func (c caller) GameAvatars(gameID string) (map[string]string, error) {
	resp, err := decode[apiclient.GameAvatarsResp](c.api.GetApiGamesIdAvatarsWithResponse(ctx(), gameID))
	return resp.Avatars, err
}

// SessionAvatar is the head of a character of the game a session plays.
func (c caller) SessionAvatar(sessionID, character string) ([]byte, error) {
	r, err := c.api.GetApiSessionsIdAvatarsCharacterWithResponse(ctx(), sessionID, character)
	if err := done(r, err); err != nil {
		return nil, err
	}
	return r.Body, nil
}
