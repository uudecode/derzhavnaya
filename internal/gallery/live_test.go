package gallery

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/news"
	"bytes"
	"context"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Opt-in: translation and review for EN and FR through the configured alias.
func TestLiveGalleryTranslation(t *testing.T) {
	key := os.Getenv("GALLERY_LIVE_KEY")
	if key == "" {
		t.Skip("GALLERY_LIVE_KEY not set")
	}
	c := &news.Client{URL: os.Getenv("GALLERY_LIVE_URL"), Key: key, HTTP: &http.Client{Timeout: 150 * time.Second}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	source := Text{Title: "Паломническая поездка", Description: `<p>14 декабря прихожане посетили <strong>монастырь</strong>.</p>`, Caption: "Божественная литургия", Alt: "Прихожане у храма"}
	report := map[string]Result{}
	for _, locale := range []string{"en", "fr"} {
		result, err := translate(ctx, c, Job{Source: source.Source(), Locale: locale})
		if err != nil {
			t.Fatal(locale, err)
		}
		if result.Title == "" || result.Caption == "" || result.Alt == "" || !strings.Contains(result.Description, "14") || !strings.Contains(result.Description, "<strong>") {
			t.Fatal("incomplete translation", locale)
		}
		report[locale] = result
		t.Log(locale, result.Text)
	}
	if path := os.Getenv("GALLERY_LIVE_REPORT"); path != "" {
		raw, _ := json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// Opt-in only: upload one generated fixture to a unique key, verify public access,
// then remove exactly that test object. Never modifies an existing object.
func TestLiveGalleryMedia(t *testing.T) {
	if os.Getenv("GALLERY_LIVE_MEDIA") != "1" {
		t.Skip("GALLERY_LIVE_MEDIA not set")
	}
	cfg := config.Config{S3: config.S3Config{Region: "us-east-1", Endpoint: os.Getenv("GALLERY_S3_ENDPOINT"), Bucket: os.Getenv("GALLERY_S3_BUCKET"), PublicBaseURL: os.Getenv("GALLERY_S3_PUBLIC"), AccessKeyID: os.Getenv("GALLERY_S3_KEY"), SecretAccessKey: os.Getenv("GALLERY_S3_SECRET")}}
	storage := news.NewMedia(&cfg)
	m := NewMedia(storage)
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(2, 2, color.RGBA{160, 35, 20, 255})
	var buf bytes.Buffer
	png.Encode(&buf, img)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	target, e := m.Upload(ctx, buf.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	key := target.Key
	publicURL := storage.Base + "/" + key
	if !strings.HasPrefix(key, "gallery/uploads/") || strings.Contains(key, "..") {
		t.Fatal("unexpected test key")
	}
	defer func() {
		_, e := storage.Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{Bucket: aws.String(storage.Bucket), Key: aws.String(key)})
		if e != nil {
			t.Error("test photo cleanup failed", e)
		}
	}()
	client := http.Client{Timeout: 30 * time.Second}
	res, e := client.Get(publicURL)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	body, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil || res.StatusCode != 200 {
		t.Fatal("public image unavailable", res.StatusCode, e)
	}
	if _, _, e = image.Decode(bytes.NewReader(body)); e != nil {
		t.Fatal("invalid public image", e)
	}
	t.Log("Uploaded photo is publicly accessible; test object cleanup scheduled")
}
