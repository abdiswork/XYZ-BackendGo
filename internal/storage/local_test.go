package storage

import (
	"bytes"
	"mime/multipart"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildFileHeader(t *testing.T, content []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("logo", "upload.bin")
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	reader := multipart.NewReader(&buf, w.Boundary())
	form, err := reader.ReadForm(10 << 20)
	require.NoError(t, err)
	return form.File["logo"][0]
}

func pngBytes() []byte {
	sig := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	return append(sig, bytes.Repeat([]byte{0x00}, 64)...)
}

func TestSave_PNG(t *testing.T) {
	store, err := NewImageStore(t.TempDir(), 1<<20)
	require.NoError(t, err)

	path, err := store.Save(buildFileHeader(t, pngBytes()))
	require.NoError(t, err)
	assert.Contains(t, path, "/media/")
	assert.Contains(t, path, ".png")
}

func TestSave_UnsupportedType(t *testing.T) {
	store, err := NewImageStore(t.TempDir(), 1<<20)
	require.NoError(t, err)

	_, err = store.Save(buildFileHeader(t, []byte("this is just plain text, not an image")))
	assert.ErrorIs(t, err, ErrUnsupportedType)
}

func TestSave_TooLarge(t *testing.T) {
	store, err := NewImageStore(t.TempDir(), 16)
	require.NoError(t, err)

	_, err = store.Save(buildFileHeader(t, pngBytes()))
	assert.ErrorIs(t, err, ErrTooLarge)
}
