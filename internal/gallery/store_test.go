package gallery

import (
	"Derzhavnaya/internal/db"
	"Derzhavnaya/schema"
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGalleryIntegration(t *testing.T) {
	dsn := os.Getenv("GALLERY_EDITOR_TEST_DSN")
	if dsn == "" {
		t.Skip("GALLERY_EDITOR_TEST_DSN not set")
	}
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil || cfg.ConnConfig.Database != "gallery_editor_test" {
		t.Fatal("requires isolated gallery_editor_test")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	conn, e := sql.Open("pgx", dsn)
	must(e)
	defer conn.Close()
	_, e = conn.ExecContext(ctx, `DROP SCHEMA IF EXISTS web CASCADE; DROP SCHEMA public CASCADE; CREATE SCHEMA public`)
	must(e)
	goose.SetBaseFS(schema.MigrationsFS)
	must(goose.SetDialect("postgres"))
	must(goose.UpTo(conn, "migrations", 35))
	_, e = conn.ExecContext(ctx, `INSERT INTO web.gallery_category(id,code) VALUES(100001,'archive-test'); INSERT INTO web.gallery_category_translation(category_id,locale,title,slug,description) VALUES(100001,'ru','Архив','archive-ru',E'<p class=legacy>Текст\nархива</p>'),(100001,'en','Archive','archive-en','<p>Archive text</p>'),(100001,'fr','Archives','archive-fr','<p>Texte des archives</p>'); INSERT INTO web.gallery_photo(id,category_id,object_key,width,height) VALUES(100001,100001,'gallery/original.jpg',1200,800); INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES(100001,'ru',E'Подпись\nархива','Описание'),(100001,'en','Caption','Description'),(100001,'fr','Légende','Description');`)
	must(e)
	checksum := func() string {
		var v string
		must(conn.QueryRowContext(ctx, `SELECT md5((SELECT string_agg(row_to_json(t)::text,'' ORDER BY category_id,locale) FROM web.gallery_category_translation t)||(SELECT string_agg(row_to_json(t)::text,'' ORDER BY photo_id,locale) FROM web.gallery_photo_translation t))`).Scan(&v))
		return v
	}
	before := checksum()
	must(goose.UpTo(conn, "migrations", 36))
	if checksum() != before {
		t.Fatal("migration changed archive translations")
	}
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	must(e)
	defer pool.Close()
	s := NewStore(pool)
	q := db.New(pool)
	var count int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.gallery_translation_job`).Scan(&count))
	if count != 0 {
		t.Fatal("migration queued archive for paid translation")
	}
	old, e := s.Album(ctx, 100001)
	must(e)
	if !old.Published {
		t.Fatal("archive hidden")
	}
	old.Sort = 5
	old.Description = strings.ReplaceAll(old.Description, "\n", "\r\n")
	must(s.SaveAlbum(ctx, &old))
	archivedPhoto, e := s.Photo(ctx, 100001)
	must(e)
	archivedPhoto.Sort = 6
	archivedPhoto.Caption = strings.ReplaceAll(archivedPhoto.Caption, "\n", "\r\n")
	must(s.SavePhoto(ctx, &archivedPhoto))
	if checksum() != before {
		t.Fatal("metadata edit changed translations")
	}
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.gallery_translation_job`).Scan(&count))
	if count != 0 {
		t.Fatal("metadata edit queued translations")
	}
	a := Album{Title: "Новый альбом", Description: "<p>Описание 2026</p>"}
	must(s.SaveAlbum(ctx, &a))
	if a.ID <= 100001 {
		t.Fatal("import identity not repaired")
	}
	if _, e = q.GetGalleryCategory(ctx, db.GetGalleryCategoryParams{Code: a.Code, Locale: "ru"}); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("draft public", e)
	}
	a.Published = true
	must(s.SaveAlbum(ctx, &a))
	_, e = q.GetGalleryCategory(ctx, db.GetGalleryCategoryParams{Code: a.Code, Locale: "ru"})
	must(e)
	child := Album{Title: "Вложенный", ParentID: a.ID, Published: true}
	must(s.SaveAlbum(ctx, &child))
	a.Published = false
	must(s.SaveAlbum(ctx, &a))
	if _, e = q.GetGalleryCategory(ctx, db.GetGalleryCategoryParams{Code: child.Code, Locale: "ru"}); !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal("hidden parent exposes child", e)
	}
	a.Published = true
	must(s.SaveAlbum(ctx, &a))
	a.ParentID = child.ID
	if e = s.SaveAlbum(ctx, &a); !errors.Is(e, ErrTree) {
		t.Fatal("tree cycle allowed", e)
	}
	a.ParentID = 0
	if e = s.DeleteAlbum(ctx, a.ID, a.Revision); !errors.Is(e, ErrNotEmpty) {
		t.Fatal("deleted parent with children", e)
	}
	p, e := s.AddPhoto(ctx, child.ID, Asset{Key: "gallery/uploads/test.jpg", Width: 2560, Height: 1440})
	must(e)
	if p.ID <= 100001 {
		t.Fatal("photo identity not repaired")
	}
	photoRows, e := q.ListGalleryPhotos(ctx, db.ListGalleryPhotosParams{CategoryID: int32(child.ID), Locale: "en", PageLimit: 36})
	must(e)
	if len(photoRows) != 1 {
		t.Fatal("uploaded photograph missing")
	}
	child.CoverID = p.ID
	must(s.SaveAlbum(ctx, &child))
	albums, e := q.ListGalleryCategories(ctx, db.ListGalleryCategoriesParams{ParentID: pgtype.Int4{Int32: int32(a.ID), Valid: true}, Locale: "ru"})
	must(e)
	if len(albums) != 1 || albums[0].CoverKey != p.Key {
		t.Fatal("cover not selected")
	}
	p.Published = false
	must(s.SavePhoto(ctx, &p))
	photoRows, e = q.ListGalleryPhotos(ctx, db.ListGalleryPhotosParams{CategoryID: int32(child.ID), Locale: "ru", PageLimit: 36})
	must(e)
	if len(photoRows) != 0 {
		t.Fatal("hidden photo visible")
	}
	albums, e = q.ListGalleryCategories(ctx, db.ListGalleryCategoriesParams{ParentID: pgtype.Int4{Int32: int32(a.ID), Valid: true}, Locale: "ru"})
	must(e)
	if albums[0].CoverKey != "" {
		t.Fatal("hidden cover exposed")
	}
	p.Published = true
	p.Caption = "Служба 2026"
	p.Alt = "Верующие в храме"
	stale := p
	must(s.SavePhoto(ctx, &p))
	if e = s.SavePhoto(ctx, &stale); !errors.Is(e, ErrConflict) {
		t.Fatal("stale photo overwrite", e)
	}
	// Isolate this job to verify successful persistence and stale lease rejection.
	_, e = pool.Exec(ctx, `DELETE FROM web.gallery_translation_job WHERE kind<>'photo' OR entity_id<>$1`, p.ID)
	must(e)
	j, e := s.Claim(ctx)
	must(e)
	translated := Result{Text: Text{Caption: "Service 2026", Alt: "Worshippers in church"}}
	must(s.Finish(ctx, j, translated, nil))
	pt, e := s.Photo(ctx, p.ID)
	must(e)
	ready := false
	for _, tr := range pt.Translations {
		if tr.Locale == j.Locale && tr.Status == "ready" && tr.Caption == translated.Caption {
			ready = true
		}
	}
	if !ready {
		t.Fatal("translation not persisted")
	}
	staleJob, e := s.Claim(ctx)
	must(e)
	p.Caption = "Служба 2027"
	must(s.SavePhoto(ctx, &p))
	must(s.Finish(ctx, staleJob, translated, nil))
	pt, e = s.Photo(ctx, p.ID)
	must(e)
	for _, tr := range pt.Translations {
		if tr.Status == "ready" {
			t.Fatal("old translation overwritten new source")
		}
	}
	// Three failures stop paid retries; explicit retry only resets error jobs.
	_, e = pool.Exec(ctx, `DELETE FROM web.gallery_translation_job WHERE locale<>$1`, staleJob.Locale)
	must(e)
	for i := 0; i < 3; i++ {
		j, e = s.Claim(ctx)
		must(e)
		must(s.Finish(ctx, j, Result{}, errors.New("provider unavailable")))
		_, e = pool.Exec(ctx, `UPDATE web.gallery_translation_job SET retry_at=now() WHERE kind='photo' AND entity_id=$1 AND locale=$2`, j.ID, j.Locale)
		must(e)
	}
	var failed int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.gallery_translation_job WHERE status='error' AND attempts=3`).Scan(&failed))
	if failed != 1 {
		t.Fatal("failed translations were not capped", failed)
	}
	must(s.Retry(ctx, "photo", p.ID))
	var errorsLeft int
	must(pool.QueryRow(ctx, `SELECT count(*) FROM web.gallery_translation_job WHERE kind='photo' AND entity_id=$1 AND status='error'`, p.ID).Scan(&errorsLeft))
	if errorsLeft != 0 {
		t.Fatal("retry failed")
	}
	if e = s.DeleteAlbum(ctx, child.ID, child.Revision); !errors.Is(e, ErrNotEmpty) {
		t.Fatal("album with photographs deleted", e)
	}
	if e = s.DeletePhoto(ctx, p.ID, p.Revision-1); !errors.Is(e, ErrConflict) {
		t.Fatal("stale deletion accepted", e)
	}
	must(s.DeletePhoto(ctx, p.ID, p.Revision))
	child, e = s.Album(ctx, child.ID)
	must(e)
	if child.CoverID != 0 {
		t.Fatal("cover reference not cleared")
	}
	must(s.DeleteAlbum(ctx, child.ID, child.Revision))
	// Simultaneous opposite moves must never create a cycle.
	b := Album{Title: "Другой"}
	must(s.SaveAlbum(ctx, &b))
	a.ParentID = b.ID
	b.ParentID = a.ID
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; results <- s.SaveAlbum(ctx, &a) }()
	go func() { <-start; results <- s.SaveAlbum(ctx, &b) }()
	close(start)
	success, reject := 0, 0
	for i := 0; i < 2; i++ {
		e := <-results
		if e == nil {
			success++
		} else if errors.Is(e, ErrTree) {
			reject++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || reject != 1 {
		t.Fatal("concurrent cycle", success, reject)
	}
	if checksum() == "" {
		t.Fatal("missing catalogue")
	}
	must(goose.DownTo(conn, "migrations", 35))
	must(goose.UpTo(conn, "migrations", 36))
}
