// Package repository implements the local content-addressed webp object
// store: emotes and their modified derivatives live as <sha1>.webp files.
package repository

import (
	"bytes"
	"os"

	"github.com/gen2brain/webp"
	"github.com/rprtr258/xerr"
)

type EmotesRepository struct{}

func objectErr(err error, message, objectID string) error {
	return xerr.New(
		xerr.Message(message),
		xerr.Errors{err},
		xerr.Fields{"objectID": objectID},
	)
}

// LoadFile decodes an animation from a webp file at the given path.
func LoadFile(filename string) (*webp.WEBP, error) {
	data, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	anim, err := webp.DecodeAll(data)
	if err != nil {
		return nil, xerr.New(
			xerr.Message("failed creating decoder"),
			xerr.Errors{err},
		)
	}

	return anim, nil
}

func (EmotesRepository) LoadObject(objectID string) (*webp.WEBP, error) {
	anim, err := LoadFile(objectID + ".webp")
	if err != nil {
		return nil, objectErr(err, "failed loading object", objectID)
	}

	return anim, nil
}

// SaveRaw stores encoded webp bytes in the object store.
func (EmotesRepository) SaveRaw(data []byte, objectID string) error {
	if err := os.WriteFile(objectID+".webp", data, 0o666); err != nil {
		return xerr.New(
			xerr.Errors{err},
			xerr.Fields{"objectID": objectID},
		)
	}

	return nil
}

func (r EmotesRepository) SaveObject(enc *webp.WEBP, objectID string) error {
	var data bytes.Buffer
	if err := webp.EncodeAll(&data, enc); err != nil {
		return err
	}

	if err := r.SaveRaw(data.Bytes(), objectID); err != nil {
		return err
	}

	return nil
}

func (EmotesRepository) IsCached(emoteID string) bool {
	imageFilename := emoteID + ".webp"
	_, err := os.Stat(imageFilename)
	return err == nil
}
