package music

import (
	"Derzhavnaya/internal/news"
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"image"
	"image/jpeg"
	"image/png"
	"net/url"
	"strings"
	"sync"
)

const MaxFileBytes = 30 << 20

type Asset struct {
	URL      string `json:"url"`
	Format   string `json:"format"`
	Size     int64  `json:"size"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Category string `json:"category"`
}
type Media struct {
	Storage *news.Media
	mu      sync.Mutex
}

func NewMedia(m *news.Media) *Media { return &Media{Storage: m} }
func PrepareFile(data []byte) ([]byte, string, Asset, error) {
	a := Asset{}
	bad := errors.New("Поддерживаются PDF, ZIP, JPEG, PNG, WebP, MIDI, MP3, OGG и WAV до 30 МБ.")
	if len(data) == 0 || len(data) > MaxFileBytes {
		return nil, "", a, bad
	}
	mime := ""
	a.Category = "file"
	if bytes.HasPrefix(data, []byte("%PDF-")) && bytes.Contains(data, []byte("%%EOF")) {
		a.Format = "PDF"
		mime = "application/pdf"
	} else if bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil || len(z.File) == 0 || len(z.File) > 1000 {
			return nil, "", a, bad
		}
		a.Format = "ZIP"
		mime = "application/zip"
	} else if len(data) >= 14 && bytes.Equal(data[:4], []byte("MThd")) {
		a.Format = "MID"
		a.Category = "midi"
		mime = "audio/midi"
	} else if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		a.Format = "WAV"
		a.Category = "audio"
		mime = "audio/wav"
	} else if bytes.HasPrefix(data, []byte("OggS")) {
		a.Format = "OGG"
		a.Category = "audio"
		mime = "audio/ogg"
	} else if (len(data) >= 10 && string(data[:3]) == "ID3") || (len(data) > 4 && data[0] == 0xff && data[1]&0xe0 == 0xe0 && data[1]&6 != 0 && data[2]&0xf0 != 0xf0 && data[2]&0x0c != 0x0c) {
		a.Format = "MP3"
		a.Category = "audio"
		mime = "audio/mpeg"
	} else {
		cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || (format != "jpeg" && format != "png" && format != "webp") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 5000 || cfg.Height > 5000 || int64(cfg.Width)*int64(cfg.Height) > 25_000_000 {
			return nil, "", a, bad
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", a, bad
		}
		var b bytes.Buffer
		if format == "png" {
			err = png.Encode(&b, img)
			a.Format = "PNG"
			mime = "image/png"
		} else {
			err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 95})
			a.Format = "JPG"
			mime = "image/jpeg"
		}
		if err != nil || b.Len() > MaxFileBytes {
			return nil, "", a, bad
		}
		data = b.Bytes()
		a.Width = cfg.Width
		a.Height = cfg.Height
		a.Category = "image"
	}
	a.Size = int64(len(data))
	return data, mime, a, nil
}
func (m *Media) Upload(ctx context.Context, data []byte) (Asset, error) {
	if !m.mu.TryLock() {
		return Asset{}, errors.New("Другой файл ещё обрабатывается. Попробуйте через несколько секунд.")
	}
	defer m.mu.Unlock()
	u, err := url.Parse(m.Storage.Base)
	if err != nil || u.Scheme != "https" || u.Host == "" || m.Storage.Bucket == "" {
		return Asset{}, errors.New("Хранилище не настроено.")
	}
	body, mime, a, err := PrepareFile(data)
	if err != nil {
		return a, err
	}
	key := "music/uploads/" + uuid.NewString() + "." + strings.ToLower(a.Format)
	disposition := "inline"
	if a.Category == "file" {
		disposition = "attachment"
	}
	_, err = m.Storage.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(m.Storage.Bucket), Key: aws.String(key), Body: bytes.NewReader(body), ContentType: aws.String(mime), ContentDisposition: aws.String(disposition), CacheControl: aws.String("public,max-age=31536000,immutable")})
	if err != nil {
		return Asset{}, errors.New("Не удалось загрузить файл в хранилище.")
	}
	a.URL = m.Storage.Base + "/" + key
	return a, nil
}
