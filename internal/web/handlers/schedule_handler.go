package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/schedule"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"net/http"
	"strconv"
	"time"
)

type scheduleStore interface {
	Get(context.Context, int64) (schedule.Document, error)
	List(context.Context, string, string, bool) ([]schedule.Document, error)
	Save(context.Context, *schedule.Document, string) error
	Delete(context.Context, int64, int64) error
	Retry(context.Context, int64) error
	CopyWeek(context.Context, string, string, string) error
}
type ScheduleHandler struct {
	BaseHandler
	Store scheduleStore
}

func NewScheduleHandler(q *db.Queries, c *config.Config, r *render.Engine, t *translator.Translator, s *schedule.Store) *ScheduleHandler {
	return &ScheduleHandler{BaseHandler: BaseHandler{DB: q, Cfg: c, Renderer: r, Translator: t}, Store: s}
}

type scheduleDay struct {
	schedule.Document
	Label string
}
type scheduleView struct {
	Title, Month, Previous, Next, Error string
	Admin, CanEdit, Saved               bool
	Intro                               schedule.Document
	Days                                []scheduleDay
}

func (v scheduleView) ActiveMenuURL() string {
	if v.Admin {
		return "/admin/schedule"
	}
	return "/schedule"
}

type scheduleEdit struct {
	Title, Error string
	Doc          schedule.Document
	Rows         []schedule.Service
	Copy         bool
}

func (v scheduleEdit) ActiveMenuURL() string { return "/admin/schedule" }

func requireScheduleAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := GetUserFromContext(r)
		if user.ID == "" {
			if r.Method == http.MethodGet {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			} else {
				http.Error(w, "Unauthorized", 401)
			}
			return
		}
		if user.Role != "admin" || user.MustChangePassword {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
func (h *ScheduleHandler) Register(r chi.Router) {
	r.Get("/schedule", h.Public)
	r.Get("/schedule/", h.Public)
	r.Get("/timetable.html", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/schedule", 301) })
	r.Route("/admin/schedule", func(r chi.Router) {
		r.Use(requireScheduleAdmin)
		r.Get("/", h.Admin)
		r.Get("/new", h.Edit)
		r.Get("/{id}", h.Edit)
		r.Post("/save", h.Save)
		r.Post("/{id}/delete", h.Delete)
		r.Post("/{id}/retry", h.Retry)
		r.Post("/copy-week", h.CopyWeek)
	})
}
func scheduleMonth(r *http.Request) (time.Time, error) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().In(schedule.Moscow).Format("2006-01")
	}
	m, e := time.ParseInLocation("2006-01", month, schedule.Moscow)
	if e == nil && (m.Year() < 2000 || m.Year() > 2100) {
		e = errors.New("month outside range")
	}
	return m, e
}
func dateLabel(date, lang string) string {
	d, _ := time.Parse("2006-01-02", date)
	names := map[string][]string{"ru": {"воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота"}, "en": {"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}, "fr": {"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}}
	n, ok := names[lang]
	if !ok {
		n = names["ru"]
	}
	return d.Format("02.01.2006") + " · " + n[d.Weekday()]
}
func (h *ScheduleHandler) Public(w http.ResponseWriter, r *http.Request) { h.list(w, r, false, "") }
func (h *ScheduleHandler) Admin(w http.ResponseWriter, r *http.Request)  { h.list(w, r, true, "") }
func (h *ScheduleHandler) list(w http.ResponseWriter, r *http.Request, admin bool, message string) {
	m, err := scheduleMonth(r)
	if err != nil {
		http.Error(w, "Invalid month", 400)
		return
	}
	docs, err := h.Store.List(r.Context(), m.Format("2006-01-02"), m.AddDate(0, 1, 0).Format("2006-01-02"), admin)
	if err != nil {
		h.failure(w, err)
		return
	}
	user, _ := GetUserFromContext(r)
	lang := GetLangFromCtx(r).String()
	v := scheduleView{Title: h.T(r, "schedule.title"), Month: m.Format("2006-01"), Previous: m.AddDate(0, -1, 0).Format("2006-01"), Next: m.AddDate(0, 1, 0).Format("2006-01"), Admin: admin, CanEdit: user.Role == "admin", Error: message, Saved: r.URL.Query().Get("saved") == "1"}
	for _, d := range docs {
		if !admin {
			d = d.Localized(lang)
		}
		if d.Kind == "intro" {
			v.Intro = d
		} else {
			v.Days = append(v.Days, scheduleDay{d, dateLabel(d.Date, lang)})
		}
	}
	h.RenderPage(w, r, "schedule.html", v)
}
func idParam(r *http.Request) (int64, error) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if e == nil && id < 1 {
		e = errors.New("invalid id")
	}
	return id, e
}
func (h *ScheduleHandler) Edit(w http.ResponseWriter, r *http.Request) {
	d := schedule.Document{Kind: "day", Date: time.Now().In(schedule.Moscow).Format("2006-01-02")}
	if chi.URLParam(r, "id") != "" {
		id, e := idParam(r)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		d, e = h.Store.Get(r.Context(), id)
		if errors.Is(e, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if e != nil {
			h.failure(w, e)
			return
		}
	}
	copied := r.URL.Query().Get("copy") == "1" && d.Kind == "day"
	if copied {
		d.ID = 0
		d.Revision = 0
		d.Published = false
		d.Translations = nil
		d.Date = ""
	}
	h.editForm(w, r, d, "", copied)
}
func (h *ScheduleHandler) editForm(w http.ResponseWriter, r *http.Request, d schedule.Document, message string, copied bool) {
	rows := append([]schedule.Service{}, d.Services...)
	if len(rows) == 0 {
		rows = append(rows, schedule.Service{})
	}
	h.RenderPage(w, r, "schedule_edit.html", scheduleEdit{Title: "Редактор расписания", Doc: d, Rows: rows, Error: message, Copy: copied})
}
func parseScheduleForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	return r.ParseForm()
}
func (h *ScheduleHandler) Save(w http.ResponseWriter, r *http.Request) {
	if parseScheduleForm(w, r) != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	id, e := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if e != nil || id < 0 {
		http.Error(w, "Invalid id", 400)
		return
	}
	rev, e := strconv.ParseInt(r.FormValue("revision"), 10, 64)
	if e != nil || rev < 0 {
		http.Error(w, "Invalid revision", 400)
		return
	}
	d := schedule.Document{ID: id, Revision: rev, Kind: "day", Date: r.FormValue("date"), Title: r.FormValue("title"), Notes: r.FormValue("notes"), Published: r.FormValue("published") == "on"}
	if id > 0 {
		old, err := h.Store.Get(r.Context(), id)
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			h.failure(w, err)
			return
		}
		d.Kind = old.Kind
		if d.Kind == "intro" {
			d.Date = ""
			d.Published = true
		}
	}
	times, names := r.PostForm["service_time"], r.PostForm["service_name"]
	if len(times) != len(names) || len(times) > 20 {
		http.Error(w, "Invalid service rows", 400)
		return
	}
	for i := range times {
		if times[i] == "" && names[i] == "" {
			continue
		}
		d.Services = append(d.Services, schedule.Service{Time: times[i], Name: names[i]})
	}
	if err := d.Validate(); err != nil {
		h.editForm(w, r, d, err.Error(), false)
		return
	}
	user, _ := GetUserFromContext(r)
	if err := h.Store.Save(r.Context(), &d, user.ID); err != nil {
		message := "Не удалось сохранить. Попробуйте ещё раз."
		if errors.Is(err, schedule.ErrConflict) {
			message = "Запись уже изменена в другом окне. Ваш текст сохранён в форме ниже; откройте актуальную запись в другой вкладке и сравните изменения."
		} else if schedule.IsDuplicate(err) {
			message = "На эту дату уже есть расписание. Откройте существующий день."
		} else {
			log.Error().Err(err).Msg("Schedule save failed")
		}
		h.editForm(w, r, d, message, false)
		return
	}
	month := ""
	if len(d.Date) >= 7 {
		month = d.Date[:7]
	}
	http.Redirect(w, r, "/admin/schedule?month="+month+"&saved=1", 303)
}
func (h *ScheduleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, e := idParam(r)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	if parseScheduleForm(w, r) != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	rev, e := strconv.ParseInt(r.FormValue("revision"), 10, 64)
	if e != nil || r.FormValue("confirm") != "yes" {
		http.Error(w, "Confirmation required", 400)
		return
	}
	if e = h.Store.Delete(r.Context(), id, rev); e != nil {
		if errors.Is(e, schedule.ErrConflict) {
			http.Error(w, "Запись уже изменена. Обновите страницу.", 409)
		} else {
			h.failure(w, e)
		}
		return
	}
	http.Redirect(w, r, "/admin/schedule?saved=1", 303)
}
func (h *ScheduleHandler) Retry(w http.ResponseWriter, r *http.Request) {
	id, e := idParam(r)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	if e = h.Store.Retry(r.Context(), id); e != nil {
		h.failure(w, e)
		return
	}
	http.Redirect(w, r, "/admin/schedule/"+strconv.FormatInt(id, 10), 303)
}
func (h *ScheduleHandler) CopyWeek(w http.ResponseWriter, r *http.Request) {
	if parseScheduleForm(w, r) != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	user, _ := GetUserFromContext(r)
	from, to := r.FormValue("from"), r.FormValue("to")
	if _, e := time.Parse("2006-01-02", from); e != nil {
		http.Error(w, "Invalid source date", 400)
		return
	}
	if _, e := time.Parse("2006-01-02", to); e != nil {
		http.Error(w, "Invalid target date", 400)
		return
	}
	if e := h.Store.CopyWeek(r.Context(), from, to, user.ID); e != nil {
		message := "Не удалось скопировать неделю. Проверьте исходные даты и попробуйте снова."
		if schedule.IsDuplicate(e) {
			message = "В выбранных датах уже есть записи. Ничего не скопировано."
		}
		h.list(w, r, true, message)
		return
	}
	http.Redirect(w, r, "/admin/schedule?month="+to[:7]+"&saved=1", 303)
}
func (h *ScheduleHandler) failure(w http.ResponseWriter, err error) {
	log.Error().Err(err).Msg("Schedule storage error")
	http.Error(w, "Internal Server Error", 500)
}
