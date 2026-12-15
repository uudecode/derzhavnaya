package handlers

import (
	"Derzhavnaya/internal/accounts"
	"Derzhavnaya/internal/prayers"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
)

type Handler interface {
	Register(r chi.Router)
}

var Module = fx.Options(
	fx.Provide(
		fx.Annotate(NewLibraryEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewInformationEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewMusicEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		prayers.NewStore,
		fx.Annotate(NewPrayerEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewGalleryEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		accounts.NewStore,
		fx.Annotate(NewAccountsHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewTalksEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewArchiveHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewMusicHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewNewsEditor, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewScheduleHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewInformationHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewPrayersHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewLibraryHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		NewNewsService,
		fx.Annotate(NewNewsHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewAuthHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewIndexHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewQuestionsHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewGalleryHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
		fx.Annotate(NewLanguageHandler, fx.As(new(Handler)), fx.ResultTags(`group:"handlers"`)),
	),
)
