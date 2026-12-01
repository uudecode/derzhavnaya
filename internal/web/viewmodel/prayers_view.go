package viewmodel

type PrayerName struct {
	Text, Lang, Original string
}

type PrayerGroup struct {
	Heading, Lang string
	Names         []PrayerName
}

type PrayerSection struct {
	Kind   string
	Groups []PrayerGroup
}

type PrayersView struct {
	Title      string
	Translated bool
	Sections   []PrayerSection
}
