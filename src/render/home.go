package render

import (
	"html/template"
	"net/http"
)

type Event struct {
	Title       string
	Kind        string // e.g., "Moment:" or "Experience:"
	Description string
	Actions     []string
	Date        string
	Tags        []string
}

func Home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles(
		"./dist/template/global/head.gohtml",
		"./dist/template/global/scripts.gohtml",
		"./dist/template/home.gohtml",
	)
	if err != nil {
		panic(err)
	}

	events := []Event{
		{
			Title:       "Morning Coffee Reflection",
			Kind:        "Moment",
			Description: "Had a peaceful morning with my coffee, watching the sunrise through the kitchen window. The quiet moments before the day begins always feel so precious and grounding. I felt grateful for this simple ritual that centers me each day.",
			Actions:     []string{"Made my usual pour-over coffee", "Spent 10 minutes in quiet reflection", "Set intention for the day"},
			Date:        "Jan 14, 2024",
			Tags:        []string{"mindfulness", "morning ritual", "gratitude"},
		},
		{
			Title:       "Weekend Hiking Adventure",
			Kind:        "Experience",
			Description: "Started early at 6 AM to catch the sunrise from the mountain peak. Met interesting fellow hikers who shared stories about their travels. Discovered a hidden waterfall about 2 miles off the main trail.",
			Actions:     []string{"Started early at 6 AM", "Met fellow hikers", "Found a hidden waterfall"},
			Date:        "Feb 02, 2024",
			Tags:        []string{"adventure", "hiking", "outdoors"},
		},
	}

	err = t.ExecuteTemplate(w, "home", struct {
		Events []Event
	}{
		Events: events,
	})
	if err != nil {
		panic(err)
	}
}
