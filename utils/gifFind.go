package utils

import (
	"crypto/rand"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
)

func GifFind() (GifName string) {
	gifPath := filepath.Join(os.Args[1:]...)

	if strings.HasSuffix(gifPath, ".gif") {
		if _, err := os.Stat(gifPath); err == nil {
			return gifPath
		}
	}

	if gifPath == "" || !isDirectory(gifPath) {
		if envPath := os.Getenv("MONOLISA_DIR"); envPath != "" {
			gifPath = envPath
		} else {
			gifPath, _ = os.Getwd()
		}
	}

	files, err := filepath.Glob(filepath.Join(gifPath, "*.gif"))
	if err != nil || len(files) == 0 {
		log.Fatal(err)
	}

	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(files))))
	if err != nil {
		log.Fatal(err)
	}

	GifName = files[n.Int64()]
	return GifName
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
