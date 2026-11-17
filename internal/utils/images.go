package utils

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testPhotoSize = 64
	// photoColorStep шаг красного канала, чтобы картинки в одном запросе отличались цветом
	photoColorStep = 60
)

// CreateTestPhotos создаёт count PNG-картинок во временной папке теста и возвращает пути к ним.
// Папка удаляется автоматически после завершения теста
func CreateTestPhotos(t *testing.T, count int) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, 0, count)

	var red uint8
	for i := 0; i < count; i++ {
		img := image.NewRGBA(image.Rect(0, 0, testPhotoSize, testPhotoSize))
		fill := color.RGBA{R: red, G: 120, B: 200, A: 255}
		red += photoColorStep
		for x := 0; x < testPhotoSize; x++ {
			for y := 0; y < testPhotoSize; y++ {
				img.Set(x, y, fill)
			}
		}

		photoPath := filepath.Join(dir, fmt.Sprintf("photo_%d.png", i+1))
		file, err := os.Create(filepath.Clean(photoPath))
		require.NoError(t, err, "Не удалось создать файл тестовой картинки")
		require.NoError(t, png.Encode(file, img), "Не удалось записать тестовую картинку")
		require.NoError(t, file.Close())

		paths = append(paths, photoPath)
	}

	return paths
}
