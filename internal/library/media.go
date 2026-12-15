package library

import (
	"Derzhavnaya/internal/music"
	"Derzhavnaya/internal/news"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"image"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const MaxFileBytes = 30 << 20

type Media struct {
	Storage *news.Media
	mu      sync.Mutex
}

func NewMedia(m *news.Media) *Media { return &Media{Storage: m} }
func Prepare(data []byte, name string) ([]byte, string, music.Asset, error) {
	bad := errors.New("Поддерживаются PDF, EPUB, FB2, DJVU, DOCX, ZIP, TXT, JPEG/PNG/WebP и MP3/OGG/WAV до 30 МБ.")
	a := music.Asset{Category: "file", Size: int64(len(data))}
	if len(data) == 0 || len(data) > MaxFileBytes {
		return nil, "", a, bad
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".txt" && utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
		a.Format = "TXT"
		return data, "text/plain; charset=utf-8", a, nil
	}
	if ext == ".fb2" {
		dec := xml.NewDecoder(bytes.NewReader(data))
		root := false
		depth := 0
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, "", a, bad
			}
			switch v := tok.(type) {
			case xml.Directive:
				return nil, "", a, bad
			case xml.StartElement:
				if !root {
					if v.Name.Local != "FictionBook" {
						return nil, "", a, bad
					}
					root = true
				}
				depth++
			case xml.EndElement:
				depth--
			}
		}
		if !root || depth != 0 {
			return nil, "", a, bad
		}
		a.Format = "FB2"
		return data, "application/xml", a, nil
	}
	if len(data) >= 16 && string(data[:8]) == "AT&TFORM" && (string(data[12:16]) == "DJVU" || string(data[12:16]) == "DJVM") {
		a.Format = "DJVU"
		return data, "image/vnd.djvu", a, nil
	}
	if ext == ".epub" || ext == ".docx" {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil || len(z.File) > 2000 {
			return nil, "", a, bad
		}
		valid := false
		for _, f := range z.File {
			if ext == ".docx" && f.Name == "word/document.xml" {
				valid = true
			}
			if ext == ".epub" && f.Name == "mimetype" {
				r, e := f.Open()
				if e == nil {
					b, _ := io.ReadAll(io.LimitReader(r, 100))
					r.Close()
					valid = string(b) == "application/epub+zip"
				}
			}
		}
		if !valid {
			return nil, "", a, bad
		}
		a.Format = strings.ToUpper(ext[1:])
		mime := "application/epub+zip"
		if ext == ".docx" {
			mime = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		}
		return data, mime, a, nil
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && (cfg.Width > 4000 || cfg.Height > 4000 || int64(cfg.Width)*int64(cfg.Height) > 12000000) {
		return nil, "", a, errors.New("Изображение: до 4000 пикселей по стороне и 12 мегапикселей.")
	}
	b, mime, a, err := music.PrepareFile(data)
	if err != nil || a.Category == "midi" {
		return nil, "", a, bad
	}
	return b, mime, a, nil
}
func (m *Media) Upload(ctx context.Context, data []byte, name string) (music.Asset, error) {
	if !m.mu.TryLock() {
		return music.Asset{}, errors.New("Другой файл ещё обрабатывается. Повторите через несколько секунд.")
	}
	defer m.mu.Unlock()
	b, mime, a, err := Prepare(data, name)
	if err != nil {
		return a, err
	}
	if !strings.HasPrefix(m.Storage.Base, "https://") || m.Storage.Bucket == "" {
		return a, errors.New("Хранилище не настроено.")
	}
	hash := sha256.Sum256(b)
	key := "library/" + hex.EncodeToString(hash[:]) + "." + strings.ToLower(a.Format)
	disposition := "attachment"
	if a.Category == "image" || a.Category == "audio" {
		disposition = "inline"
	}
	_, err = m.Storage.Client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(m.Storage.Bucket), Key: aws.String(key), Body: bytes.NewReader(b), ContentType: aws.String(mime), ContentDisposition: aws.String(disposition), CacheControl: aws.String("public,max-age=31536000,immutable")})
	if err != nil {
		return a, errors.New("Не удалось загрузить файл в хранилище.")
	}
	a.URL = m.Storage.Base + "/" + key
	return a, nil
}
