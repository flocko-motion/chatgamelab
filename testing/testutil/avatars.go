// package: testutil / the words for the heads of a game's live characters
// type:    logic
// job:     setting, seeing and removing a character's head, and a head to set
// limits:  avatar words only; games themselves live in games.go
package testutil

import (
	"bytes"
	"encoding/binary"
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

// SetGameAvatar gives a game's character a head.
func (c caller) SetGameAvatar(gameID, character string, head []byte) error {
	r, err := c.api.PutApiGamesIdAvatarsCharacterWithResponse(ctx(), gameID, character, body("application/octet-stream", head))
	return done(r, err)
}

// GameAvatar is the head of a game's character.
func (c caller) GameAvatar(gameID, character string) ([]byte, error) {
	r, err := c.api.GetApiGamesIdAvatarsCharacterWithResponse(ctx(), gameID, character)
	if err := done(r, err); err != nil {
		return nil, err
	}
	return r.Body, nil
}

// GuestGameAvatar is the head of a character of the game a share link plays.
func (c caller) GuestGameAvatar(shareToken, character string) ([]byte, error) {
	r, err := c.api.GetApiPlayTokenAvatarsCharacterWithResponse(ctx(), shareToken, character)
	if err := done(r, err); err != nil {
		return nil, err
	}
	return r.Body, nil
}

// RemoveGameAvatar takes a character's head away.
func (c caller) RemoveGameAvatar(gameID, character string) error {
	r, err := c.api.DeleteApiGamesIdAvatarsCharacterWithResponse(ctx(), gameID, character)
	return done(r, err)
}
