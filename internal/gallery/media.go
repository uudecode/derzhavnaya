package gallery

import (
	"Derzhavnaya/internal/news"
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
	"sync"
)

const MaxPhotoBytes = 10 << 20

type Asset struct {
	Key           string
	Width, Height int
}
type Media struct {
	Storage *news.Media
	mu      sync.Mutex
}

func NewMedia(m *news.Media) *Media { return &Media{Storage: m} }
func Prepare(data []byte) ([]byte, string, Asset, error) {
	var asset Asset
	if len(data) > MaxPhotoBytes {
		return nil, "", asset, errors.New("Подготовленный файл больше 10 МБ.")
	}
	cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, "", asset, errors.New("Выберите JPEG, PNG или WebP.")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2560 || cfg.Height > 2560 || int64(cfg.Width)*int64(cfg.Height) > 7_000_000 {
		return nil, "", asset, errors.New("Уменьшите фотографию до 2560 пикселей по длинной стороне.")
	}
	img, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, "", asset, errors.New("Не удалось прочитать фотографию.")
	}
	var b bytes.Buffer
	if format == "png" {
		e = png.Encode(&b, img)
	} else {
		format = "jpeg"
		e = jpeg.Encode(&b, img, &jpeg.Options{Quality: 92})
	}
	if e != nil {
		return nil, "", asset, e
	}
	if b.Len() > MaxPhotoBytes {
		return nil, "", asset, errors.New("Фотография слишком большая; попробуйте JPEG.")
	}
	asset.Width = cfg.Width
	asset.Height = cfg.Height
	return b.Bytes(), format, asset, nil
}
func (m *Media) Upload(ctx context.Context, data []byte) (Asset, error) {
	if !m.mu.TryLock() {
		return Asset{}, errors.New("Другая фотография ещё обрабатывается. Повторите загрузку через несколько секунд.")
	}
	defer m.mu.Unlock()
	u, e := url.Parse(m.Storage.Base)
	if e != nil || u.Scheme != "https" || u.Host == "" || m.Storage.Bucket == "" {
		return Asset{}, errors.New("Хранилище фотографий не настроено.")
	}
	body, format, asset, e := Prepare(data)
	if e != nil {
		return asset, e
	}
	asset.Key = "gallery/uploads/" + uuid.NewString() + "." + format
	_, e = m.Storage.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(m.Storage.Bucket), Key: aws.String(asset.Key), Body: bytes.NewReader(body), ContentType: aws.String("image/" + format), CacheControl: aws.String("public,max-age=31536000,immutable")})
	if e != nil {
		return Asset{}, errors.New("Не удалось загрузить фотографию в хранилище.")
	}
	return asset, nil
}
