package gallery

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type Store struct{ Pool *pgxpool.Pool }

// Browser forms normalize textarea line endings to CRLF. Preserve the stored
// source (and its translations) when only that transport normalization changed.
func sameFormText(a, b string) bool {
	return strings.ReplaceAll(a, "\r\n", "\n") == strings.ReplaceAll(b, "\r\n", "\n")
}

func NewStore(p *pgxpool.Pool) *Store { return &Store{p} }

const albumColumns = `c.id,COALESCE(c.parent_id,0),c.revision,COALESCE(c.cover_photo_id,0),c.sort_order,c.code,COALESCE(t.title,c.code),COALESCE(t.description,''),c.published`
const albumFrom = ` FROM web.gallery_category c LEFT JOIN web.gallery_category_translation t ON t.category_id=c.id AND t.locale='ru'`

func scanAlbum(r pgx.Row) (Album, error) {
	var a Album
	e := r.Scan(&a.ID, &a.ParentID, &a.Revision, &a.CoverID, &a.Sort, &a.Code, &a.Title, &a.Description, &a.Published)
	return a, e
}

const photoColumns = `p.id,p.category_id,p.revision,p.sort_order,p.width,p.height,p.object_key,COALESCE(t.caption,''),COALESCE(t.alt,''),p.published`
const photoFrom = ` FROM web.gallery_photo p LEFT JOIN web.gallery_photo_translation t ON t.photo_id=p.id AND t.locale='ru'`

func scanPhoto(r pgx.Row) (Photo, error) {
	var p Photo
	e := r.Scan(&p.ID, &p.AlbumID, &p.Revision, &p.Sort, &p.Width, &p.Height, &p.Key, &p.Caption, &p.Alt, &p.Published)
	return p, e
}
func (s *Store) Albums(ctx context.Context) ([]Album, error) {
	rows, e := s.Pool.Query(ctx, `SELECT `+albumColumns+albumFrom+` ORDER BY c.sort_order,c.id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Album{}
	for rows.Next() {
		a, e := scanAlbum(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Store) Album(ctx context.Context, id int64) (Album, error) {
	a, e := scanAlbum(s.Pool.QueryRow(ctx, `SELECT `+albumColumns+albumFrom+` WHERE c.id=$1`, id))
	if e != nil {
		return a, e
	}
	e = s.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM web.gallery_photo WHERE category_id=$1),(SELECT count(*) FROM web.gallery_category WHERE parent_id=$1)`, id).Scan(&a.PhotoCount, &a.Children)
	if e != nil {
		return a, e
	}
	a.Translations, e = s.Translations(ctx, "album", id)
	return a, e
}
func (s *Store) Photos(ctx context.Context, id int64, offset int) ([]Photo, error) {
	rows, e := s.Pool.Query(ctx, `SELECT `+photoColumns+photoFrom+` WHERE p.category_id=$1 ORDER BY p.sort_order,p.id LIMIT 37 OFFSET $2`, id, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Photo{}
	for rows.Next() {
		p, e := scanPhoto(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (s *Store) Photo(ctx context.Context, id int64) (Photo, error) {
	p, e := scanPhoto(s.Pool.QueryRow(ctx, `SELECT `+photoColumns+photoFrom+` WHERE p.id=$1`, id))
	if e == nil {
		p.Translations, e = s.Translations(ctx, "photo", id)
	}
	return p, e
}
func (s *Store) Translations(ctx context.Context, kind string, id int64) ([]Translation, error) {
	rows, e := s.Pool.Query(ctx, `WITH texts AS (
 SELECT locale,title,description,''::text AS caption,''::text AS alt FROM web.gallery_category_translation WHERE $1='album' AND category_id=$2
 UNION ALL SELECT locale,''::text,''::text,COALESCE(caption,''),alt FROM web.gallery_photo_translation WHERE $1='photo' AND photo_id=$2)
 SELECT l.locale,COALESCE(j.status,CASE WHEN t.locale IS NULL THEN 'missing' ELSE 'ready' END),COALESCE(t.title,''),COALESCE(t.description,''),COALESCE(t.caption,''),COALESCE(t.alt,''),COALESCE(j.attempts,0)
 FROM (VALUES('en'),('fr')) l(locale) LEFT JOIN texts t ON t.locale=l.locale LEFT JOIN web.gallery_translation_job j ON j.kind=$1 AND j.entity_id=$2 AND j.locale=l.locale ORDER BY l.locale`, kind, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Translation{}
	for rows.Next() {
		var t Translation
		if e = rows.Scan(&t.Locale, &t.Status, &t.Title, &t.Description, &t.Caption, &t.Alt, &t.Attempts); e != nil {
			return nil, e
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func queue(ctx context.Context, tx pgx.Tx, kind string, id, albumID int64, text Text) error {
	_, e := tx.Exec(ctx, `INSERT INTO web.gallery_translation_job(kind,entity_id,category_id,photo_id,locale,source)
 SELECT $1,$2,$3,CASE WHEN $1='photo' THEN $2::integer ELSE NULL END,l.locale,$4 FROM (VALUES('en'),('fr')) l(locale)
 ON CONFLICT(kind,entity_id,locale) DO UPDATE SET source=EXCLUDED.source,status='pending',attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL,model='',usage='{}'`, kind, id, albumID, text.Source())
	return e
}
func (s *Store) SaveAlbum(ctx context.Context, a *Album) error {
	d := *a
	raw := d.Text()
	if e := d.Validate(); e != nil {
		return e
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	// Serialize parent moves and deletion to keep the tree acyclic even when
	// two editors simultaneously move albums into one another.
	if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431906)`); e != nil {
		return e
	}
	if d.ParentID > 0 {
		var exists, cycle bool
		e = tx.QueryRow(ctx, `WITH RECURSIVE parents AS (SELECT id,parent_id,ARRAY[id] AS visited FROM web.gallery_category WHERE id=$1 UNION ALL SELECT c.id,c.parent_id,p.visited||c.id FROM web.gallery_category c JOIN parents p ON c.id=p.parent_id WHERE NOT c.id=ANY(p.visited)) SELECT EXISTS(SELECT 1 FROM parents),EXISTS(SELECT 1 FROM parents WHERE id=$2 OR cardinality(visited)>25)`, d.ParentID, d.ID).Scan(&exists, &cycle)
		if e != nil {
			return e
		}
		if !exists || cycle {
			return ErrTree
		}
	}
	if d.CoverID > 0 {
		var valid bool
		e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM web.gallery_photo WHERE id=$1 AND category_id=$2)`, d.CoverID, d.ID).Scan(&valid)
		if e != nil {
			return e
		}
		if !valid {
			return errors.New("Выберите фотографию из этого альбома для обложки.")
		}
	}
	changed := true
	if d.ID == 0 {
		d.Code = "album-" + uuid.NewString()
		e = tx.QueryRow(ctx, `INSERT INTO web.gallery_category(parent_id,code,sort_order,published) VALUES(NULLIF($1::integer,0),$2,$3,$4) RETURNING id,revision`, d.ParentID, d.Code, d.Sort, d.Published).Scan(&d.ID, &d.Revision)
	} else {
		old, err := scanAlbum(tx.QueryRow(ctx, `SELECT `+albumColumns+albumFrom+` WHERE c.id=$1 AND c.revision=$2 FOR UPDATE OF c`, d.ID, d.Revision))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		if raw.Title == old.Title {
			d.Title = old.Title
		}
		if sameFormText(raw.Description, old.Description) {
			d.Description = old.Description
		}
		d.Code = old.Code
		changed = d.Text() != old.Text()
		e = tx.QueryRow(ctx, `UPDATE web.gallery_category SET parent_id=NULLIF($2::integer,0),sort_order=$3,published=$4,cover_photo_id=NULLIF($5::integer,0),revision=revision+1 WHERE id=$1 RETURNING revision`, d.ID, d.ParentID, d.Sort, d.Published, d.CoverID).Scan(&d.Revision)
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.gallery_category_translation(category_id,locale,title,description,slug) VALUES($1,'ru',$2,$3,$4) ON CONFLICT(category_id,locale) DO UPDATE SET title=EXCLUDED.title,description=EXCLUDED.description`, d.ID, d.Title, d.Description, d.Code)
	if e != nil {
		return e
	}
	if changed {
		if _, e = tx.Exec(ctx, `DELETE FROM web.gallery_category_translation WHERE category_id=$1 AND locale<>'ru'`, d.ID); e != nil {
			return e
		}
		if e = queue(ctx, tx, "album", d.ID, d.ID, d.Text()); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e == nil {
		*a = d
	}
	return e
}
func (s *Store) AddPhoto(ctx context.Context, albumID int64, asset Asset) (Photo, error) {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return Photo{}, e
	}
	defer tx.Rollback(ctx)
	var id int64
	if e = tx.QueryRow(ctx, `SELECT id FROM web.gallery_category WHERE id=$1 FOR UPDATE`, albumID).Scan(&id); e != nil {
		return Photo{}, e
	}
	p := Photo{AlbumID: albumID, Key: asset.Key, Width: asset.Width, Height: asset.Height, Published: true}
	e = tx.QueryRow(ctx, `INSERT INTO web.gallery_photo(category_id,object_key,width,height,sort_order) SELECT $1,$2,$3,$4,COALESCE(max(sort_order),0)+1 FROM web.gallery_photo WHERE category_id=$1 RETURNING id,revision,sort_order`, albumID, asset.Key, asset.Width, asset.Height).Scan(&p.ID, &p.Revision, &p.Sort)
	if e != nil {
		return p, e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES($1,'ru','',''),($1,'en','',''),($1,'fr','','')`, p.ID)
	if e != nil {
		return p, e
	}
	return p, tx.Commit(ctx)
}
func (s *Store) SavePhoto(ctx context.Context, p *Photo) error {
	d := *p
	raw := d.Text()
	if e := d.Validate(); e != nil {
		return e
	}
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	old, e := scanPhoto(tx.QueryRow(ctx, `SELECT `+photoColumns+photoFrom+` WHERE p.id=$1 AND p.revision=$2 FOR UPDATE OF p`, d.ID, d.Revision))
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	if sameFormText(raw.Caption, old.Caption) {
		d.Caption = old.Caption
	}
	if sameFormText(raw.Alt, old.Alt) {
		d.Alt = old.Alt
	}
	d.AlbumID = old.AlbumID
	d.Key = old.Key
	d.Width = old.Width
	d.Height = old.Height
	e = tx.QueryRow(ctx, `UPDATE web.gallery_photo SET sort_order=$2,published=$3,revision=revision+1 WHERE id=$1 RETURNING revision`, d.ID, d.Sort, d.Published).Scan(&d.Revision)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.gallery_photo_translation(photo_id,locale,caption,alt) VALUES($1,'ru',$2,$3) ON CONFLICT(photo_id,locale) DO UPDATE SET caption=EXCLUDED.caption,alt=EXCLUDED.alt`, d.ID, d.Caption, d.Alt)
	if e != nil {
		return e
	}
	if d.Text() != old.Text() {
		if _, e = tx.Exec(ctx, `DELETE FROM web.gallery_photo_translation WHERE photo_id=$1 AND locale<>'ru'`, d.ID); e != nil {
			return e
		}
		if e = queue(ctx, tx, "photo", d.ID, d.AlbumID, d.Text()); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e == nil {
		*p = d
	}
	return e
}
func (s *Store) DeleteAlbum(ctx context.Context, id, revision int64) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73431906)`); e != nil {
		return e
	}
	var found int64
	e = tx.QueryRow(ctx, `SELECT id FROM web.gallery_category WHERE id=$1 AND revision=$2 FOR UPDATE`, id, revision).Scan(&found)
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	var occupied bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM web.gallery_photo WHERE category_id=$1) OR EXISTS(SELECT 1 FROM web.gallery_category WHERE parent_id=$1)`, id).Scan(&occupied)
	if e != nil {
		return e
	}
	if occupied {
		return ErrNotEmpty
	}
	_, e = tx.Exec(ctx, `DELETE FROM web.gallery_category WHERE id=$1`, id)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Store) DeletePhoto(ctx context.Context, id, revision int64) error {
	tag, e := s.Pool.Exec(ctx, `DELETE FROM web.gallery_photo WHERE id=$1 AND revision=$2`, id, revision)
	if e == nil && tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return e
}
func (s *Store) Retry(ctx context.Context, kind string, id int64) error {
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var source Text
	var albumID int64
	if kind == "album" {
		a, err := scanAlbum(tx.QueryRow(ctx, `SELECT `+albumColumns+albumFrom+` WHERE c.id=$1 FOR UPDATE OF c`, id))
		if err != nil {
			return err
		}
		source = a.Text()
		albumID = a.ID
	} else if kind == "photo" {
		p, err := scanPhoto(tx.QueryRow(ctx, `SELECT `+photoColumns+photoFrom+` WHERE p.id=$1 FOR UPDATE OF p`, id))
		if err != nil {
			return err
		}
		source = p.Text()
		albumID = p.AlbumID
	} else {
		return errors.New("invalid translation kind")
	}
	_, e = tx.Exec(ctx, `INSERT INTO web.gallery_translation_job(kind,entity_id,category_id,photo_id,locale,source)
 SELECT $1,$2,$3,CASE WHEN $1='photo' THEN $2::integer ELSE NULL END,l.locale,$4 FROM (VALUES('en'),('fr')) l(locale)
 WHERE (NOT EXISTS(SELECT 1 FROM web.gallery_category_translation WHERE $1='album' AND category_id=$2 AND locale=l.locale) AND NOT EXISTS(SELECT 1 FROM web.gallery_photo_translation WHERE $1='photo' AND photo_id=$2 AND locale=l.locale))
 OR EXISTS(SELECT 1 FROM web.gallery_translation_job j WHERE j.kind=$1 AND j.entity_id=$2 AND j.locale=l.locale AND j.status='error')
 ON CONFLICT(kind,entity_id,locale) DO UPDATE SET source=EXCLUDED.source,status='pending',attempts=0,last_error='',retry_at=now(),lease=NULL,lease_until=NULL WHERE web.gallery_translation_job.status NOT IN ('pending','working')`, kind, id, albumID, source.Source())
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
