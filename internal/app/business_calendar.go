package app

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Working days for deadlines that can't be missed: a calendar's weekend days
// and public
// holidays, substitute and temporary holidays among them, kept by year in
// business_calendars.json, which the web's formulas read too
// (scripts/generate-business-calendar.mjs). South Korea's comes first, from
// the government's rules (관공서의 공휴일에 관한 규정) and its temporary
// holidays; a release adds the years and days announced since. A year the
// calendar doesn't hold counts its weekends alone, which the calendar says
// (covers).
//
// A formula or an agent that names no calendar counts on its workspace's:
// South Korea's where the workspace's owner keeps Seoul's time zone, else
// weekends alone (workspaceWorkdays). It is the owner's, never the viewer's,
// so a formula gives everyone the same date wherever it is worked out — the
// screen, the server, an agent or an export; a German or Brazilian owner's
// workspace skipped Korea's holidays unasked before.

//go:embed business_calendars.json
var businessCalendarsJSON []byte

// businessCalendarHomes are the calendars a workspace counts on unasked, by
// its owner's time zone.
var businessCalendarHomes = map[string]string{"Asia/Seoul": "KR"}

// businessCalendarWeekends is the count of a workspace with no calendar of
// its own: Saturdays and Sundays, no holidays.
var businessCalendarWeekends = &businessCalendar{Weekend: []int{6, 0}}

type businessCalendar struct {
	Name     map[string]string      `json:"name"`
	Source   string                 `json:"source"`
	Weekend  []int                  `json:"weekend"`
	Years    map[string][][2]string `json:"years"`
	holidays map[string]string
}

var loadBusinessCalendars = sync.OnceValues(func() (map[string]*businessCalendar, error) {
	calendars := map[string]*businessCalendar{}
	if err := json.Unmarshal(businessCalendarsJSON, &calendars); err != nil {
		return nil, err
	}
	for _, calendar := range calendars {
		calendar.holidays = map[string]string{}
		for _, days := range calendar.Years {
			for _, day := range days {
				calendar.holidays[day[0]] = day[1]
			}
		}
	}
	return calendars, nil
})

// businessCalendarNamed is the calendar a code names; for "" the
// workspace's, whose code is given ("" for weekends alone).
func businessCalendarNamed(code, workspaceCode string) (*businessCalendar, bool) {
	calendars, err := loadBusinessCalendars()
	if err != nil {
		return nil, false
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		code = workspaceCode
	}
	if code == "" {
		return businessCalendarWeekends, true
	}
	calendar, found := calendars[code]
	return calendar, found
}

// businessCalendarOfZone is the calendar's code a workspace whose owner keeps
// a time zone counts on unasked, "" for weekends alone.
func businessCalendarOfZone(zone string) string {
	return businessCalendarHomes[zone]
}

// workspaceWorkdays is a workspace's calendar, read once when a formula
// first counts working days without naming one.
type workspaceWorkdays struct {
	app         core.App
	workspaceID string
	once        sync.Once
	code        string
	err         error
}

func newWorkspaceWorkdays(app core.App, workspaceID string) *workspaceWorkdays {
	return &workspaceWorkdays{app: app, workspaceID: workspaceID}
}

// calendar is the workspace's calendar's code; with no workspace (a formula
// worked out alone), weekends alone.
func (workdays *workspaceWorkdays) calendar() (string, error) {
	if workdays == nil || workdays.app == nil || workdays.workspaceID == "" {
		return "", nil
	}
	workdays.once.Do(func() {
		workdays.code, workdays.err = workspaceWorkdayCalendar(workdays.app, workdays.workspaceID)
	})
	return workdays.code, workdays.err
}

// workspaceWorkdayCalendar is the calendar a workspace counts on unasked, by
// the time zone its owner keeps (account_display_preferences.go): the one
// chosen, or the device's while it follows the device. An owner who never
// set one counts weekends alone.
func workspaceWorkdayCalendar(app core.App, workspaceID string) (string, error) {
	zone := ""
	err := app.DB().NewQuery(`
		SELECT COALESCE((SELECT [[preferences]].[[time_zone]] FROM {{leafen_account_display_preferences}} [[preferences]]
			WHERE [[preferences]].[[owner_id]] = COALESCE(NULLIF([[workspace]].[[workspace_owner]], ''), [[workspace]].[[owner]])), '')
		FROM {{leafen_workspaces}} [[workspace]] WHERE [[workspace]].[[id]] = {:workspaceId}
	`).Bind(dbx.Params{"workspaceId": workspaceID}).Row(&zone)
	if err != nil {
		return "", err
	}
	return businessCalendarOfZone(zone), nil
}

// publicWorkdayCalendar is the calendar a published page's workspace counts
// on, for its visitor's screen to count as the server does.
func publicWorkdayCalendar(app core.App, page *core.Record) *string {
	code, err := workspaceWorkdayCalendar(app, page.GetString("workspace"))
	// dropped read: unread, the visitor's screen counts on the calendar it last read
	if err != nil {
		return nil
	}
	return &code
}

// workdayCalendar is the calendar a formula's workday function counts on:
// the one it names, else its workspace's. One Leafen hasn't fails the
// formula, as an unknown unit fails dateAdd.
func (environment *databaseFormulaEnvironment) workdayCalendar(code string) (*businessCalendar, error) {
	workspaceCode, err := environment.workdays.calendar()
	if err != nil {
		return nil, err
	}
	calendar, found := businessCalendarNamed(code, workspaceCode)
	if !found {
		return nil, errDatabaseFormulaInvalid
	}
	return calendar, nil
}

// holiday is the name of the public holiday a day is, "" for none.
func (calendar *businessCalendar) holiday(day time.Time) string {
	return calendar.holidays[day.Format(time.DateOnly)]
}

// workday says whether a day is a working day: no weekend day, no holiday.
func (calendar *businessCalendar) workday(day time.Time) bool {
	for _, weekday := range calendar.Weekend {
		if int(day.Weekday()) == weekday {
			return false
		}
	}
	return calendar.holiday(day) == ""
}

// covers says whether the calendar holds a year's holidays; weekends alone
// hold every year.
func (calendar *businessCalendar) covers(year int) bool {
	_, held := calendar.Years[strconv.Itoa(year)]
	return held || calendar == businessCalendarWeekends
}

// nextWorkday is the day itself when it is a working day, else the first
// working day after it.
func (calendar *businessCalendar) nextWorkday(day time.Time) time.Time {
	for steps := 0; steps < 366 && !calendar.workday(day); steps++ {
		day = day.AddDate(0, 0, 1)
	}
	return day
}

// addWorkdays is the day count working days after a day, or before it for
// a negative count; zero leaves the day as it is.
func (calendar *businessCalendar) addWorkdays(day time.Time, count int) time.Time {
	step := 1
	if count < 0 {
		step, count = -1, -count
	}
	for count > 0 {
		day = day.AddDate(0, 0, step)
		if calendar.workday(day) {
			count--
		}
	}
	return day
}
