package news

import (
	"Derzhavnaya/internal/config"
	"bytes"
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const MaxPhotoBytes = 10 << 20

type Media struct {
	Client       *s3.Client
	Bucket, Base string
	mu           sync.Mutex
}

func NewMedia(c *config.Config) *Media {
	cfg := aws.Config{Region: c.S3.Region, Credentials: credentials.NewStaticCredentialsProvider(c.S3.AccessKeyID, c.S3.SecretAccessKey, ""), HTTPClient: &http.Client{Timeout: 60 * time.Second}}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) { o.BaseEndpoint = aws.String(c.S3.Endpoint); o.UsePathStyle = true })
	return &Media{Client: client, Bucket: c.S3.Bucket, Base: strings.TrimRight(c.S3.PublicBaseURL, "/")}
}

// Decode and re-encode uploaded images: strips EXIF/GPS and rejects SVG/HTML.
func Photo(data []byte) ([]byte, string, error) {
	if len(data) > MaxPhotoBytes {
		return nil, "", errors.New("Файл больше 10 МБ")
	}
	cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, "", errors.New("Выберите фотографию JPEG, PNG или WebP")
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 3_000_000 {
		return nil, "", errors.New("Уменьшите фотографию до 1600 пикселей по длинной стороне")
	}
	img, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, "", errors.New("Не удалось прочитать фотографию")
	}
	var out bytes.Buffer
	if format == "png" {
		e = png.Encode(&out, img)
	} else {
		format = "jpeg"
		e = jpeg.Encode(&out, img, &jpeg.Options{Quality: 88})
	}
	if e != nil {
		return nil, "", e
	}
	if out.Len() > MaxPhotoBytes {
		return nil, "", errors.New("Уменьшите размер фотографии до 10 МБ")
	}
	return out.Bytes(), format, nil
}
func (m *Media) Upload(ctx context.Context, data []byte) (string, error) {
	if !m.mu.TryLock() {
		return "", errors.New("Другая фотография ещё загружается. Попробуйте через несколько секунд")
	}
	defer m.mu.Unlock()
	u, e := url.Parse(m.Base)
	if e != nil || u.Scheme != "https" || u.Host == "" || m.Bucket == "" {
		return "", errors.New("Хранилище фотографий не настроено")
	}
	body, format, e := Photo(data)
	if e != nil {
		return "", e
	}
	key := "news/" + uuid.NewString() + "." + format
	_, e = m.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(m.Bucket), Key: aws.String(key), Body: bytes.NewReader(body), ContentType: aws.String("image/" + format), CacheControl: aws.String("public,max-age=31536000,immutable")})
	if e != nil {
		return "", errors.New("Не удалось загрузить фотографию. Попробуйте ещё раз")
	}
	return m.Base + "/" + key, nil
}
