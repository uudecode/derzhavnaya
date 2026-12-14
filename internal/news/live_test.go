package news

import (
	"Derzhavnaya/internal/config"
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

// Opt-in only: four paid calls, translation + review for each locale.
func TestLiveNewsTranslation(t *testing.T) {
	key := os.Getenv("NEWS_LIVE_KEY")
	if key == "" {
		t.Skip("NEWS_LIVE_KEY not set")
	}
	c := Client{URL: os.Getenv("NEWS_LIVE_URL"), Key: key, HTTP: &http.Client{Timeout: 150 * time.Second}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	report := map[string]Result{}
	for _, locale := range []string{"en", "fr"} {
		r, e := c.Translate(ctx, `<p>14 декабря в нашем храме состоялась <strong>Божественная литургия</strong>.</p><p>В пятницу вечернего богослужения не будет. Исповедь — после субботнего вечернего богослужения в 17:00.</p><p><a href="/schedule">Расписание богослужений</a></p><img src="https://media.derzhavnaya.spb.ru/news/test.jpg" alt="Прихожане у храма">`, locale)
		if e != nil {
			t.Fatal(locale, e)
		}
		report[locale] = r
		t.Log(locale, r.Body)
	}
	if path := os.Getenv("NEWS_LIVE_REPORT"); path != "" {
		raw, _ := json.MarshalIndent(report, "", "  ")
		if e := os.WriteFile(path, raw, 0600); e != nil {
			t.Fatal(e)
		}
	}
}

// Opt-in only: upload one generated fixture to a unique key, verify public access,
// then remove exactly that test object. Never modifies an existing object.
func TestLiveNewsMedia(t *testing.T) {
	if os.Getenv("NEWS_LIVE_MEDIA") != "1" {
		t.Skip("NEWS_LIVE_MEDIA not set")
	}
	cfg := config.Config{S3: config.S3Config{Region: "us-east-1", Endpoint: os.Getenv("NEWS_S3_ENDPOINT"), Bucket: os.Getenv("NEWS_S3_BUCKET"), PublicBaseURL: os.Getenv("NEWS_S3_PUBLIC"), AccessKeyID: os.Getenv("NEWS_S3_KEY"), SecretAccessKey: os.Getenv("NEWS_S3_SECRET")}}
	m := NewMedia(&cfg)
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
	key := strings.TrimPrefix(target, m.Base+"/")
	if !strings.HasPrefix(key, "news/") || strings.Contains(key, "..") || key == target {
		t.Fatal("unexpected test key")
	}
	defer func() {
		_, e := m.Client.DeleteObject(context.Background(), &s3.DeleteObjectInput{Bucket: aws.String(m.Bucket), Key: aws.String(key)})
		if e != nil {
			t.Error("test photo cleanup failed", e)
		}
	}()
	client := http.Client{Timeout: 30 * time.Second}
	res, e := client.Get(target)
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
